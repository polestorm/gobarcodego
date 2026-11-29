package pdf417

import (
	"fmt"
	"sync"
	"unicode/utf8"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/pdf417tab"
)

// Level is the error correction level of a PDF417 symbol. Level n adds 2^(n+1) error correction codewords.
type Level int

const (
	// LevelAuto selects the level from the amount of data: level 2 for up to 40 data codewords, 3 for up to
	// 160, 4 for up to 320 and 5 above that, lowered when the data would not fit otherwise.
	LevelAuto Level = iota
	Level0
	Level1
	Level2
	Level3
	Level4
	Level5
	Level6
	Level7
	Level8
)

// ECI selects the Extended Channel Interpretation header, which tells the reader the character set of the data.
// A positive value is an ECI assignment number, for example 26 for UTF-8 or 4 for ISO 8859-2.
type ECI int

const (
	// ECIAuto writes the UTF-8 header when the data is valid UTF-8 with characters outside ASCII, and no
	// header otherwise.
	ECIAuto ECI = 0
	// ECINone writes no header; readers then guess the character set, usually ISO 8859-1 or UTF-8.
	ECINone ECI = -1
	// ECIUTF8 is the assignment number of UTF-8.
	ECIUTF8 ECI = 26
)

// Options control how Encode builds a symbol. The zero value gives an automatic error correction level, rows
// three modules high and a symbol about three times as wide as it is high.
type Options struct {
	// Level is the error correction level; the zero value is LevelAuto.
	Level Level
	// Columns forces the number of data columns, from 1 to 30; 0 selects it automatically.
	Columns int
	// Rows forces the number of rows, from 3 to 90; 0 selects the smallest number that holds the data.
	Rows int
	// RowHeight is the height of a row in modules, from 1 to 100; 0 means 3.
	RowHeight int
	// ECI selects the character set header; see the ECI constants.
	ECI ECI
}

const (
	// maxInput to górna granica długości danych: 925 słów danych w trybie liczbowym niesie mniej niż 2720 cyfr.
	maxInput = 2720
	// maxECI to największy numer ECI, jaki da się zapisać w PDF417.
	maxECI = 811799
	// quietZone to strefa ciszy z każdej strony, w modułach.
	quietZone = 2
	// targetAspect to stosunek szerokości do wysokości, do którego dąży automatyczny wybór kolumn.
	targetAspect = 3
)

func failf(code barcode.Code, format string, args ...any) error {
	return &barcode.Error{Code: code, Message: "pdf417: " + fmt.Sprintf(format, args...)}
}

// Encode returns the PDF417 symbol for data, using the mix of text, byte and numeric compaction that needs the
// fewest codewords. It fails with code barcode.TooLarge when the data does not fit (in any symbol, or in the
// forced number of rows and columns), with barcode.InvalidData for empty data and with barcode.InvalidOption
// for options out of range.
func Encode(data []byte, opt Options) (*barcode.Symbol, error) {
	r, err := encode(data, opt)
	if err != nil {
		return nil, err
	}
	return r.symbol, nil
}

// result to symbol razem z tym, co wybrał koder; testy sprawdzają na nim wybory.
type result struct {
	symbol     *barcode.Symbol
	rows, cols int
	level      int
	codewords  []int // długość, dane, wypełnienie i korekcja
}

func encode(data []byte, opt Options) (*result, error) {
	switch {
	case opt.Level < LevelAuto || opt.Level > Level8:
		return nil, failf(barcode.InvalidOption, "level %d is not LevelAuto or Level0 to Level8", opt.Level)
	case opt.Columns < 0 || opt.Columns > pdf417tab.MaxColumns:
		return nil, failf(barcode.InvalidOption, "%d columns; a symbol has 1 to %d", opt.Columns, pdf417tab.MaxColumns)
	case opt.Rows != 0 && (opt.Rows < pdf417tab.MinRows || opt.Rows > pdf417tab.MaxRows):
		return nil, failf(barcode.InvalidOption, "%d rows; a symbol has %d to %d", opt.Rows, pdf417tab.MinRows, pdf417tab.MaxRows)
	case opt.RowHeight < 0 || opt.RowHeight > 100:
		return nil, failf(barcode.InvalidOption, "row height %d is outside 1–100 modules", opt.RowHeight)
	case opt.ECI < ECINone || opt.ECI > maxECI:
		return nil, failf(barcode.InvalidOption, "ECI %d is outside 1–%d", opt.ECI, maxECI)
	case opt.Rows*opt.Columns > pdf417tab.MaxCodewords:
		return nil, failf(barcode.InvalidOption, "%d rows × %d columns; a symbol has at most %d codewords", opt.Rows, opt.Columns, pdf417tab.MaxCodewords)
	case len(data) == 0:
		return nil, failf(barcode.InvalidData, "no data")
	case len(data) > maxInput:
		return nil, failf(barcode.TooLarge, "%d bytes of data; no PDF417 symbol holds more than %d characters", len(data), maxInput)
	}
	eci := int(opt.ECI)
	if opt.ECI == ECIAuto {
		eci = -1
		if !isASCII(data) && utf8.Valid(data) {
			eci = int(ECIUTF8)
		}
	}
	words := []int{0} // miejsce na długość
	switch {
	case eci < 0:
	case eci < 900:
		words = append(words, 927, eci)
	case eci < 810900:
		words = append(words, 926, eci/900-1, eci%900)
	default:
		words = append(words, 925, eci-810900)
	}
	words = append(words, plan(data)...)

	level, err := chooseLevel(opt, len(words))
	if err != nil {
		return nil, err
	}
	check := 2 << level
	rows, cols, err := chooseSize(opt, len(words)+check)
	if err != nil {
		return nil, err
	}
	n := rows*cols - check
	for len(words) < n {
		words = append(words, padCodeword)
	}
	words[0] = n
	words = appendCheck(words, level)

	height := opt.RowHeight
	if height == 0 {
		height = 3
	}
	return &result{symbol: build(words, rows, cols, level, height), rows: rows, cols: cols, level: level, codewords: words}, nil
}

func isASCII(data []byte) bool {
	for _, b := range data {
		if b >= 0x80 {
			return false
		}
	}
	return true
}

// chooseLevel zwraca poziom korekcji dla m słów danych (z długością). Poziom automatyczny to najmniejszy
// zalecany dla tej liczby słów, obniżany, gdy dane inaczej się nie mieszczą.
func chooseLevel(opt Options, m int) (int, error) {
	room := pdf417tab.MaxCodewords
	if opt.Rows != 0 && opt.Columns != 0 {
		room = opt.Rows * opt.Columns
	}
	if opt.Level != LevelAuto {
		level := int(opt.Level - Level0)
		if m+2<<level > room {
			return 0, tooLarge(opt, m, level)
		}
		return level, nil
	}
	level := 5
	switch {
	case m <= 40:
		level = 2
	case m <= 160:
		level = 3
	case m <= 320:
		level = 4
	}
	for ; level >= 0; level-- {
		if m+2<<level <= room {
			return level, nil
		}
	}
	return 0, tooLarge(opt, m, 0)
}

func tooLarge(opt Options, m, level int) error {
	if opt.Rows != 0 && opt.Columns != 0 {
		return failf(barcode.TooLarge, "the data needs %d codewords and level %d adds %d; %d rows × %d columns hold %d",
			m, level, 2<<level, opt.Rows, opt.Columns, opt.Rows*opt.Columns)
	}
	return failf(barcode.TooLarge, "the data needs %d codewords and level %d adds %d; a symbol holds at most %d",
		m, level, 2<<level, pdf417tab.MaxCodewords)
}

// chooseSize zwraca liczbę wierszy i kolumn dla total słów (dane i korekcja).
func chooseSize(opt Options, total int) (rows, cols int, err error) {
	rowsFor := func(cols int) int { return max(pdf417tab.MinRows, (total+cols-1)/cols) }
	fits := func(rows, cols int) bool {
		return rows <= pdf417tab.MaxRows && rows*cols <= pdf417tab.MaxCodewords && rows*cols >= total
	}
	switch {
	case opt.Rows != 0 && opt.Columns != 0:
		rows, cols = opt.Rows, opt.Columns
	case opt.Columns != 0:
		rows, cols = rowsFor(opt.Columns), opt.Columns
	case opt.Rows != 0:
		rows, cols = opt.Rows, (total+opt.Rows-1)/opt.Rows
	default:
		// Kolumny wybieramy tak, żeby stosunek szerokości do wysokości był najbliższy targetAspect; przy
		// remisie mniej kolumn.
		height := opt.RowHeight
		if height == 0 {
			height = 3
		}
		var bestNum, bestDen int
		for c := 1; c <= pdf417tab.MaxColumns; c++ {
			r := rowsFor(c)
			if !fits(r, c) {
				continue
			}
			w, h := 17*c+69, targetAspect*r*height
			num, den := max(w, h), min(w, h)
			if cols == 0 || num*bestDen < bestNum*den {
				rows, cols, bestNum, bestDen = r, c, num, den
			}
		}
	}
	if cols == 0 || cols > pdf417tab.MaxColumns || !fits(rows, cols) {
		return 0, 0, failf(barcode.TooLarge, "%d codewords of data and error correction do not fit in the requested rows and columns", total)
	}
	return rows, cols, nil
}

var (
	generators    [pdf417tab.MaxLevel + 1][]int
	generatorOnce [pdf417tab.MaxLevel + 1]sync.Once
)

// generator zwraca współczynniki wielomianu g(x) = (x − 3)(x − 3²)…(x − 3^k), k = 2^(level+1), od najwyższej
// potęgi, bez wiodącej jedynki.
func generator(level int) []int {
	generatorOnce[level].Do(func() {
		g := []int{1}
		root := 1
		for i := 0; i < 2<<level; i++ {
			root = root * 3 % pdf417tab.Modulus
			next := make([]int, len(g)+1)
			for j, c := range g {
				next[j] = (next[j] + c) % pdf417tab.Modulus
				next[j+1] = (next[j+1] + pdf417tab.Modulus - c*root%pdf417tab.Modulus) % pdf417tab.Modulus
			}
			g = next
		}
		generators[level] = g[1:]
	})
	return generators[level]
}

// appendCheck dopisuje słowa korekcji Reed–Solomona nad GF(929): przeciwne współczynniki reszty z dzielenia
// d(x)·x^k przez g(x), od najwyższej potęgi (Wikipedia, „PDF417”; zgodność z koderem odniesienia potwierdza
// pomiar tablicy wzorców, ADR 0006).
func appendCheck(words []int, level int) []int {
	g := generator(level)
	k := len(g)
	rem := make([]int, k)
	for _, d := range words {
		t := (d + rem[0]) % pdf417tab.Modulus
		copy(rem, rem[1:])
		rem[k-1] = 0
		if t == 0 {
			continue
		}
		for j, c := range g {
			rem[j] = (rem[j] + pdf417tab.Modulus - t*c%pdf417tab.Modulus) % pdf417tab.Modulus
		}
	}
	for _, c := range rem {
		words = append(words, (pdf417tab.Modulus-c)%pdf417tab.Modulus)
	}
	return words
}

// indicators zwraca słowa wskaźników wiersza row: lewe i prawe. Niosą numer wiersza oraz, zależnie od klastra,
// liczbę wierszy, poziom korekcji albo liczbę kolumn.
func indicators(row, rows, cols, level int) (left, right int) {
	a, b, c := (rows-1)/3, 3*level+(rows-1)%3, cols-1
	base := 30 * (row / 3)
	switch row % 3 {
	case 0:
		return base + a, base + c
	case 1:
		return base + b, base + a
	}
	return base + c, base + b
}

// build rysuje symbol: w każdym wierszu start, lewy wskaźnik, słowa danych, prawy wskaźnik i stop; wiersz
// r używa klastra 3 · (r mod 3).
func build(words []int, rows, cols, level, height int) *barcode.Symbol {
	width := 17*cols + 69
	// Każdy wiersz jest zapisany raz; jego wysokość niesie RowHeight (ADR 0008).
	sym := barcode.New(width, rows, quietZone)
	sym.Height, sym.RowHeight = rows*height, height
	for r := 0; r < rows; r++ {
		x, line := 0, sym.Modules[r*width:(r+1)*width]
		put := func(pattern uint32, n int) {
			for i := n - 1; i >= 0; i-- {
				line[x] = pattern>>i&1 != 0
				x++
			}
		}
		table := &pdf417tab.Patterns[r%3]
		left, right := indicators(r, rows, cols, level)
		put(pdf417tab.Start, 17)
		put(table[left], 17)
		for _, w := range words[r*cols : (r+1)*cols] {
			put(table[w], 17)
		}
		put(table[right], 17)
		put(pdf417tab.Stop, 18)
	}
	return sym
}
