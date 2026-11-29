package verify

import (
	"fmt"
	"math/big"
	"sync"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/pdf417tab"
)

// PDF417Result to odczytana zawartość symbolu PDF417.
type PDF417Result struct {
	Rows, Cols int
	Level      int // poziom korekcji 0–8
	RowHeight  int // wysokość wiersza w modułach
	Data       []byte
	ECI        int // numer ECI z nagłówka albo −1
	// Codewords to wszystkie słowa symbolu: długość, dane, wypełnienie i korekcja.
	Codewords []int
	// DataCodewords to liczba słów przed wypełnieniem (z długością).
	DataCodewords int
}

var (
	pdf417Reverse     [3]map[uint32]int
	pdf417ReverseOnce sync.Once
)

// PDF417 czyta symbol PDF417 z idealnej macierzy: sprawdza strefę ciszy, wzorce startu i stopu, klaster każdego
// słowa, wskaźniki wierszy, długość i korekcję błędów (wszystkie syndromy zerowe), a potem zamienia słowa na
// dane. To zapis niezależny od kodera: wspólna jest tylko tablica wzorców.
func PDF417(sym *barcode.Symbol) (*PDF417Result, error) {
	pdf417ReverseOnce.Do(func() {
		for k := range pdf417Reverse {
			pdf417Reverse[k] = make(map[uint32]int, pdf417tab.Modulus)
			for v, p := range pdf417tab.Patterns[k] {
				pdf417Reverse[k][p] = v
			}
		}
	})
	if sym.QuietLeft < 2 || sym.QuietRight < 2 || sym.QuietTop < 2 || sym.QuietBottom < 2 {
		return nil, fmt.Errorf("pdf417: quiet zone %d/%d/%d/%d, want at least 2 modules on every side", sym.QuietLeft, sym.QuietRight, sym.QuietTop, sym.QuietBottom)
	}
	cols := (sym.Width - 69) / 17
	if cols < 1 || cols > pdf417tab.MaxColumns || sym.Width != 17*cols+69 || len(sym.Modules) != sym.Width*sym.Rows() ||
		sym.Height != sym.Rows()*max(sym.RowHeight, 1) {
		return nil, fmt.Errorf("pdf417: width %d is not a symbol of 1–30 columns", sym.Width)
	}
	// Wiersze symbolu: kolejne jednakowe wiersze modułów. Sąsiednie wiersze symbolu są z różnych klastrów,
	// więc nigdy nie są jednakowe.
	var starts []int
	for y := 0; y < sym.Height; y++ {
		if y == 0 || !sameRow(sym, y, y-1) {
			starts = append(starts, y)
		}
	}
	rows := len(starts)
	if rows < pdf417tab.MinRows || rows > pdf417tab.MaxRows || sym.Height%rows != 0 {
		return nil, fmt.Errorf("pdf417: %d rows in %d modules of height", rows, sym.Height)
	}
	height := sym.Height / rows
	for r, y := range starts {
		if y != r*height {
			return nil, fmt.Errorf("pdf417: row %d starts at module %d, want %d", r, y, r*height)
		}
	}
	res := &PDF417Result{Rows: rows, Cols: cols, RowHeight: height, ECI: -1, Level: -1}
	for r := 0; r < rows; r++ {
		field := func(x, n int) uint32 {
			var v uint32
			for i := 0; i < n; i++ {
				v <<= 1
				if sym.Dark(x+i, r*height) {
					v |= 1
				}
			}
			return v
		}
		if field(0, 17) != pdf417tab.Start || field(sym.Width-18, 18) != pdf417tab.Stop {
			return nil, fmt.Errorf("pdf417: row %d: bad start or stop pattern", r)
		}
		var words []int
		for i := 0; i < cols+2; i++ {
			v, ok := pdf417Reverse[r%3][field(17+17*i, 17)]
			if !ok {
				return nil, fmt.Errorf("pdf417: row %d, codeword %d: not a pattern of cluster %d", r, i, 3*(r%3))
			}
			words = append(words, v)
		}
		left, right := words[0], words[cols+1]
		if left/30 != r/3 || right/30 != r/3 {
			return nil, fmt.Errorf("pdf417: row %d: row indicators %d and %d carry row group %d and %d", r, left, right, left/30, right/30)
		}
		// Składniki wskaźników: (wiersze − 1) div 3; 3 · poziom + (wiersze − 1) mod 3; kolumny − 1.
		a, c := (rows-1)/3, cols-1
		var b [2]int
		ok := true
		switch r % 3 {
		case 0:
			ok = left%30 == a && right%30 == c
		case 1:
			b, ok = [2]int{left % 30, left % 30}, right%30 == a
		case 2:
			b, ok = [2]int{right % 30, right % 30}, left%30 == c
		}
		if r%3 != 0 {
			level := b[0] / 3
			if b[0]%3 != (rows-1)%3 || level > pdf417tab.MaxLevel || (res.Level >= 0 && res.Level != level) {
				ok = false
			}
			res.Level = level
		}
		if !ok {
			return nil, fmt.Errorf("pdf417: row %d: row indicators %d and %d do not match %d rows and %d columns", r, left, right, rows, cols)
		}
		res.Codewords = append(res.Codewords, words[1:cols+1]...)
	}
	k := 2 << res.Level
	n := rows*cols - k
	if n < 1 || res.Codewords[0] != n {
		return nil, fmt.Errorf("pdf417: length codeword %d, want %d (%d × %d codewords, level %d)", res.Codewords[0], n, rows, cols, res.Level)
	}
	// Syndromy: wielomian słów ma pierwiastki 3, 3², …, 3^k.
	root := 1
	for j := 1; j <= k; j++ {
		root = root * 3 % pdf417tab.Modulus
		s := 0
		for _, w := range res.Codewords {
			s = (s*root + w) % pdf417tab.Modulus
		}
		if s != 0 {
			return nil, fmt.Errorf("pdf417: syndrome %d is %d, want 0", j, s)
		}
	}
	data := res.Codewords[1:n]
	res.DataCodewords = n
	for res.DataCodewords > 1 && res.Codewords[res.DataCodewords-1] == 900 {
		res.DataCodewords--
	}
	var err error
	res.Data, res.ECI, err = pdf417Decode(data)
	return res, err
}

func sameRow(sym *barcode.Symbol, a, b int) bool {
	for x := 0; x < sym.Width; x++ {
		if sym.Dark(x, a) != sym.Dark(x, b) {
			return false
		}
	}
	return true
}

// Znaki podtrybów tekstowych; '\x00' oznacza wartość sterującą.
const (
	pdf417Alpha = "ABCDEFGHIJKLMNOPQRSTUVWXYZ \x00\x00\x00"
	pdf417Lower = "abcdefghijklmnopqrstuvwxyz \x00\x00\x00"
	pdf417Mixed = "0123456789&\r\t,:#-.$/+%*=^\x00 \x00\x00\x00"
	pdf417Punct = ";<>@[\\]_`~!\r\t,:\n-.$/\"|*()?{}'\x00"
)

// pdf417Decode zamienia słowa danych (bez długości) na bajty.
func pdf417Decode(words []int) (data []byte, eci int, err error) {
	eci = -1
	const (
		text = iota
		bytes6
		bytesAny
		numeric
	)
	mode := text
	sub, shift := 0, -1 // podtryb tekstowy; podtryb na jeden znak albo −1
	tables := [4]string{pdf417Alpha, pdf417Lower, pdf417Mixed, pdf417Punct}
	value := func(v int) {
		cur := sub
		if shift >= 0 {
			cur, shift = shift, -1
		}
		if c := tables[cur][v]; c != 0 {
			data = append(data, c)
			return
		}
		switch {
		case cur == 0 && v == 27, cur == 2 && v == 27:
			sub = 1
		case cur == 1 && v == 27:
			shift = 0
		case (cur == 0 || cur == 1) && v == 28:
			sub = 2
		case cur == 2 && v == 28, cur == 3 && v == 29:
			sub = 0
		case cur == 2 && v == 25:
			sub = 3
		case v == 29:
			shift = 3
		}
	}
	for i := 0; i < len(words); {
		w := words[i]
		if w < 900 {
			switch mode {
			case text:
				value(w / 30)
				value(w % 30)
				i++
			case bytes6, bytesAny:
				j := i
				for j < len(words) && words[j] < 900 {
					j++
				}
				run := words[i:j]
				// Pełne piątki słów to szóstki bajtów; po 901 ostatnie słowa (także równo pięć) to
				// pojedyncze bajty.
				for len(run) >= 5 && (mode == bytes6 || len(run) > 5) {
					var v uint64
					for _, c := range run[:5] {
						v = v*900 + uint64(c)
					}
					if v >= 1<<48 {
						return nil, 0, fmt.Errorf("pdf417: byte group %v is not six bytes", run[:5])
					}
					for s := 40; s >= 0; s -= 8 {
						data = append(data, byte(v>>s))
					}
					run = run[5:]
				}
				for _, c := range run {
					if c > 255 {
						return nil, 0, fmt.Errorf("pdf417: codeword %d is not a byte", c)
					}
					data = append(data, byte(c))
				}
				i = j
			case numeric:
				j := i
				for j < len(words) && words[j] < 900 {
					j++
				}
				for run := words[i:j]; len(run) > 0; {
					g := run[:min(15, len(run))]
					run = run[len(g):]
					v := new(big.Int)
					for _, c := range g {
						v.Mul(v, big.NewInt(900)).Add(v, big.NewInt(int64(c)))
					}
					s := v.String()
					if s[0] != '1' {
						return nil, 0, fmt.Errorf("pdf417: numeric group %v does not start with 1", g)
					}
					data = append(data, s[1:]...)
				}
				i = j
			}
			continue
		}
		i++
		shift = -1
		arg := func() (int, error) {
			if i >= len(words) || words[i] >= 900 {
				return 0, fmt.Errorf("pdf417: codeword %d without its argument", w)
			}
			i++
			return words[i-1], nil
		}
		switch w {
		case 900:
			mode, sub = text, 0
		case 901:
			mode = bytesAny
		case 924:
			mode = bytes6
		case 902:
			mode = numeric
		case 913:
			if mode != text {
				return nil, 0, fmt.Errorf("pdf417: byte shift outside text compaction")
			}
			b, err := arg()
			if err != nil || b > 255 {
				return nil, 0, fmt.Errorf("pdf417: byte shift without a byte")
			}
			data = append(data, byte(b))
		case 927:
			if eci, err = arg(); err != nil {
				return nil, 0, err
			}
		case 926:
			hi, err := arg()
			if err != nil {
				return nil, 0, err
			}
			lo, err := arg()
			if err != nil {
				return nil, 0, err
			}
			eci = (hi+1)*900 + lo
		case 925:
			if eci, err = arg(); err != nil {
				return nil, 0, err
			}
			eci += 810900
		default:
			return nil, 0, fmt.Errorf("pdf417: unsupported codeword %d", w)
		}
	}
	return data, eci, nil
}
