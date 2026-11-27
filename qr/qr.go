package qr

import (
	"fmt"
	"github.com/polestorm/gobarcodego/internal/qrtab"
	"unicode/utf8"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/rs"
)

// Mask selects the mask pattern of a QR symbol. The zero value lets the encoder choose the pattern with the
// lowest penalty score.
type Mask int

// Mask patterns 0 to 7, numbered as in the QR Code specification.
const (
	MaskAuto Mask = iota
	Mask0
	Mask1
	Mask2
	Mask3
	Mask4
	Mask5
	Mask6
	Mask7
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

// Options control how Encode builds a symbol. The zero value gives level M, the smallest version that holds
// the data and the mask with the lowest penalty.
type Options struct {
	// Level is the error correction level; the zero value is M.
	Level Level
	// Version forces a version from 1 to 40; 0 selects the smallest version that holds the data.
	Version int
	// Mask forces a mask pattern; MaskAuto selects the one with the lowest penalty score.
	Mask Mask
	// ECI selects the character set header; see the ECI constants.
	ECI ECI
	// GS1 marks the symbol as GS1 QR Code (FNC1 in first position). The data is the element string as
	// produced by package gs1: no parentheses, with the separator character GS (0x1D) after
	// variable-length elements.
	GS1 bool
	// ShiftJIS declares that the data is text in Shift JIS; double-byte characters are then written in
	// kanji mode where that is shorter. Without it the kanji mode is not used.
	ShiftJIS bool
}

// maxInput to największa liczba znaków mieszcząca się w QR (cyfry, wersja 40, poziom L). Dłuższe dane odrzucamy
// od razu, żeby koszt odmowy nie zależał od długości wejścia.
const maxInput = 7089

func failf(code barcode.Code, format string, args ...any) error {
	return &barcode.Error{Code: code, Message: "qr: " + fmt.Sprintf(format, args...)}
}

// Encode returns the QR Code symbol for data. It fails with code barcode.TooLarge when the data does not fit
// (in version 40, or in the forced version) and with barcode.InvalidOption for options out of range.
func Encode(data []byte, opt Options) (*barcode.Symbol, error) {
	r, err := encode(data, opt)
	if err != nil {
		return nil, err
	}
	return r.symbol, nil
}

// result to symbol razem z tym, co wybrał koder; testy i narzędzia sprawdzają na nim wybory.
type result struct {
	symbol    *barcode.Symbol
	version   int
	level     Level
	mask      int
	eci       int // −1: bez nagłówka
	segments  []segment
	codewords []byte // słowa danych przed podziałem na bloki
}

func encode(data []byte, opt Options) (*result, error) {
	if opt.Level < 0 || opt.Level > H {
		return nil, failf(barcode.InvalidOption, "level %d is not one of L, M, Q, H", opt.Level)
	}
	if opt.Version < 0 || opt.Version > 40 {
		return nil, failf(barcode.InvalidOption, "version %d is outside 1–40", opt.Version)
	}
	if opt.Mask < MaskAuto || opt.Mask > Mask7 {
		return nil, failf(barcode.InvalidOption, "mask %d is not MaskAuto or Mask0–Mask7", opt.Mask)
	}
	if opt.ECI < ECINone || opt.ECI > 999999 {
		return nil, failf(barcode.InvalidOption, "ECI %d is outside 1–999999", opt.ECI)
	}
	if opt.ShiftJIS && (opt.GS1 || opt.ECI > 0) {
		return nil, failf(barcode.InvalidOption, "ShiftJIS cannot be combined with GS1 or an ECI header")
	}
	if len(data) > maxInput {
		return nil, failf(barcode.TooLarge, "%d bytes of data; no QR symbol holds more than %d characters", len(data), maxInput)
	}
	level := Level(opt.Level.index() + 1)
	eci := int(opt.ECI)
	if opt.ECI == ECIAuto {
		eci = -1
		if !opt.ShiftJIS && !isASCII(data) && utf8.Valid(data) {
			eci = int(ECIUTF8)
		}
	}
	var prefix bitBuffer
	if eci >= 0 {
		prefix.put(indicatorECI, 4)
		switch {
		case eci < 1<<7:
			prefix.put(uint(eci), 8)
		case eci < 1<<14:
			prefix.put(0b10<<14|uint(eci), 16)
		default:
			prefix.put(0b110<<21|uint(eci), 24)
		}
	}
	if opt.GS1 {
		prefix.put(indicatorFNC1, 4)
	}

	tokens := tokenize(data, opt.GS1, opt.ShiftJIS)
	r := &result{level: level, eci: eci}
	group := -1
	needed := 0
	for g := range qrtab.GroupRange {
		lo, hi := qrtab.GroupRange[g][0], qrtab.GroupRange[g][1]
		if opt.Version != 0 {
			if opt.Version < lo || opt.Version > hi {
				continue
			}
			lo, hi = opt.Version, opt.Version
		}
		segments, bits := split(tokens, g)
		needed = prefix.n + bits
		for v := lo; v <= hi; v++ {
			if needed <= 8*blocksOf(v, level).data {
				r.version, r.segments, group = v, segments, g
				break
			}
		}
		if group >= 0 {
			break
		}
	}
	if group < 0 {
		if opt.Version != 0 {
			return nil, failf(barcode.TooLarge, "the data needs %d bits; version %d at this level holds %d",
				needed, opt.Version, 8*blocksOf(opt.Version, level).data)
		}
		return nil, failf(barcode.TooLarge, "the data needs %d bits; version 40 at this level holds %d",
			needed, 8*blocksOf(40, level).data)
	}

	bl := blocksOf(r.version, level)
	buf := prefix
	for _, s := range r.segments {
		s.write(&buf, data, tokens, group)
	}
	// Terminator (do czterech zer), dopełnienie do pełnego słowa i słowa wypełniające 236, 17 na przemian.
	buf.put(0, min(4, 8*bl.data-buf.n))
	buf.put(0, (8-buf.n%8)%8)
	for pad := uint(0xEC); len(buf.bytes) < bl.data; pad ^= 0xEC ^ 0x11 {
		buf.put(pad, 8)
	}
	r.codewords = buf.bytes

	t := templateOf(r.version)
	modules := make([]bool, len(t.dark))
	copy(modules, t.dark)
	place(modules, t, interleave(r.codewords, bl))

	if opt.Mask != MaskAuto {
		r.mask = int(opt.Mask) - 1
		applyMask(modules, t, r.mask)
	} else {
		best := -1
		trial := make([]bool, len(modules))
		for m := 0; m < 8; m++ {
			copy(trial, modules)
			applyMask(trial, t, m)
			writeFormat(trial, t.size, level, m)
			if p := penalty(trial, t.size); best < 0 || p < best {
				best, r.mask = p, m
			}
		}
		applyMask(modules, t, r.mask)
	}
	writeFormat(modules, t.size, level, r.mask)
	r.symbol = &barcode.Symbol{
		Width: t.size, Height: t.size, Modules: modules,
		QuietLeft: 4, QuietRight: 4, QuietTop: 4, QuietBottom: 4,
	}
	return r, nil
}

func isASCII(data []byte) bool {
	for _, b := range data {
		if b >= 0x80 {
			return false
		}
	}
	return true
}

// interleave dzieli słowa danych na bloki, dolicza każdemu słowa korekcji i zwraca słowa w kolejności zapisu:
// pierwsze słowa wszystkich bloków, potem drugie i tak dalej, najpierw dane, potem korekcja.
func interleave(data []byte, bl blocks) []byte {
	enc := rs.NewEncoder(rs.QR, bl.ec, 0)
	dataBlocks := make([][]byte, bl.count)
	ecBlocks := make([][]byte, bl.count)
	pos := 0
	for i := range dataBlocks {
		n := bl.shortData
		if i >= bl.shortCount {
			n++
		}
		dataBlocks[i] = data[pos : pos+n]
		ecBlocks[i] = enc.Check(dataBlocks[i])
		pos += n
	}
	out := make([]byte, 0, len(data)+bl.count*bl.ec)
	for i := 0; i <= bl.shortData; i++ {
		for _, b := range dataBlocks {
			if i < len(b) {
				out = append(out, b[i])
			}
		}
	}
	for i := 0; i < bl.ec; i++ {
		for _, b := range ecBlocks {
			out = append(out, b[i])
		}
	}
	return out
}

// place rozmieszcza bity słów w wolnych modułach: parami kolumn od prawej, na przemian w górę i w dół, w parze
// najpierw prawa kolumna; kolumna 6 (taktowanie) jest pomijana w całości. Moduły, na które nie starcza bitów
// (reszta po podziale na słowa), zostają jasne.
func place(modules []bool, t *template, codewords []byte) {
	size := t.size
	bit, total := 0, 8*len(codewords)
	up := true
	for right := size - 1; right > 0; right -= 2 {
		if right == 6 {
			right--
		}
		for k := 0; k < size; k++ {
			y := k
			if up {
				y = size - 1 - k
			}
			for dx := 0; dx < 2; dx++ {
				i := y*size + right - dx
				if t.function[i] {
					continue
				}
				if bit < total {
					modules[i] = codewords[bit/8]&(0x80>>(bit%8)) != 0
				}
				bit++
			}
		}
		up = !up
	}
}

// maskBit mówi, czy maska odwraca moduł w wierszu y i kolumnie x.
func maskBit(mask, x, y int) bool {
	switch mask {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (y/2+x/3)%2 == 0
	case 5:
		return x*y%2+x*y%3 == 0
	case 6:
		return (x*y%2+x*y%3)%2 == 0
	default:
		return ((x+y)%2+x*y%3)%2 == 0
	}
}

func applyMask(modules []bool, t *template, mask int) {
	for y := 0; y < t.size; y++ {
		for x := 0; x < t.size; x++ {
			if i := y*t.size + x; !t.function[i] && maskBit(mask, x, y) {
				modules[i] = !modules[i]
			}
		}
	}
}

// writeFormat zapisuje obie kopie 15 bitów informacji o formacie. Pierwsza otacza lewy górny wzorzec wyszukiwania:
// bity 14…8 w wierszu 8 od lewej (z pominięciem kolumny taktowania), bity 7…0 w kolumnie 8 w górę (z pominięciem
// wiersza taktowania). Druga: bity 14…8 w kolumnie 8 od dołu, bity 7…0 w wierszu 8 do prawej krawędzi.
func writeFormat(modules []bool, size int, level Level, mask int) {
	bits := rs.FormatBits(formatLevelBits[level.index()]<<3 | uint(mask))
	for i := 0; i < 15; i++ {
		dark := bits>>(14-i)&1 != 0
		// i to numer bitu licząc od najstarszego.
		var x, y int
		switch {
		case i < 6:
			x, y = i, 8
		case i < 8:
			x, y = i+1, 8
		case i == 8:
			x, y = 8, 7
		default:
			x, y = 8, 14-i
		}
		modules[y*size+x] = dark
		if i < 7 {
			x, y = 8, size-1-i
		} else {
			x, y = size-15+i, 8
		}
		modules[y*size+x] = dark
	}
}

// penalty liczy ocenę karną zamaskowanego symbolu: serie jednego koloru, bloki 2×2, układy podobne do wzorca
// wyszukiwania i odchylenie udziału ciemnych modułów od połowy.
func penalty(modules []bool, size int) int {
	p := 0
	line := make([]bool, size)
	for i := 0; i < size; i++ {
		copy(line, modules[i*size:(i+1)*size])
		p += linePenalty(line)
		for y := 0; y < size; y++ {
			line[y] = modules[y*size+i]
		}
		p += linePenalty(line)
	}
	dark := 0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			c := modules[y*size+x]
			if c {
				dark++
			}
			if x+1 < size && y+1 < size && c == modules[y*size+x+1] && c == modules[(y+1)*size+x] && c == modules[(y+1)*size+x+1] {
				p += 3
			}
		}
	}
	total := size * size
	return p + 10*(abs(100*dark-50*total)/(5*total))
}

// finderLike to układ ciemny, jasny, trzy ciemne, jasny, ciemny (1:1:3:1:1), taki jak przekrój wzorca
// wyszukiwania.
var finderLike = [7]bool{true, false, true, true, true, false, true}

func linePenalty(line []bool) int {
	p, run := 0, 1
	for i := 1; i <= len(line); i++ {
		if i < len(line) && line[i] == line[i-1] {
			run++
			continue
		}
		if run >= 5 {
			p += run - 2
		}
		run = 1
	}
	// Reguła 3: układ 1:1:3:1:1 z czterema jasnymi modułami przed nim albo za nim kosztuje 40, raz na
	// wystąpienie. Poza krawędzią symbolu jest strefa ciszy, więc brakujące moduły liczą się jako jasne. Ten
	// odczyt reguły odtwarza wybór maski kodera odniesienia zxing-cpp (ADR 0002, pkt 10).
	light := func(from, to int) bool {
		for k := max(from, 0); k < min(to, len(line)); k++ {
			if line[k] {
				return false
			}
		}
		return true
	}
	for i := 0; i+7 <= len(line); i++ {
		match := true
		for k := 0; k < 7 && match; k++ {
			match = line[i+k] == finderLike[k]
		}
		if match && (light(i-4, i) || light(i+7, i+11)) {
			p += 40
		}
	}
	return p
}
