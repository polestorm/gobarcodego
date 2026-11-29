package linear

import (
	"fmt"

	"github.com/polestorm/gobarcodego/barcode"
)

// Options control the shape of a linear symbol. The zero value gives the nominal bar height of the symbology.
type Options struct {
	// Height is the height of the bars in modules. Zero selects a default derived from the nominal GS1
	// dimensions: 69 for EAN-13 and UPC-A, 55 for EAN-8, 64 for Code 128 and GS1-128, 32 for ITF-14.
	Height int
	// NoBearer leaves out the horizontal bearer bars of an ITF-14 symbol. Other symbologies ignore it.
	NoBearer bool
}

// maxHeight ogranicza wysokość, żeby rozmiar symbolu nie zależał bez granic od opcji.
const maxHeight = 1000

func failf(code barcode.Code, format string, args ...any) error {
	return &barcode.Error{Code: code, Message: "linear: " + fmt.Sprintf(format, args...)}
}

func (o Options) height(def int) (int, error) {
	switch {
	case o.Height == 0:
		return def, nil
	case o.Height < 1 || o.Height > maxHeight:
		return 0, failf(barcode.InvalidOption, "height %d is outside 1–%d modules", o.Height, maxHeight)
	}
	return o.Height, nil
}

// bars buduje wiersz modułów z szerokości elementów: na przemian kreska i przerwa, zaczynając od kreski.
type bars []bool

func (b bars) add(dark bool, widths ...int) bars {
	for _, w := range widths {
		for ; w > 0; w-- {
			b = append(b, dark)
		}
		dark = !dark
	}
	return b
}

// symbol składa symbol z jednego wiersza kresek: wiersz jest zapisany raz, a wysokość kresek niesie RowHeight
// (ADR 0008). bearer > 0 dodaje nad i pod kreskami pełne ciemne wiersze; wtedy wiersz zapisu ma wysokość
// największego wspólnego dzielnika grubości ramki i wysokości kresek, więc ramka i kreski to całe wiersze.
func symbol(row bars, height, bearer, quietLeft, quietRight int, text string) *barcode.Symbol {
	w := len(row)
	sym := &barcode.Symbol{
		Width: w, Height: height + 2*bearer, RowHeight: height, Modules: row,
		QuietLeft: quietLeft, QuietRight: quietRight, Text: text,
	}
	if bearer == 0 {
		return sym
	}
	unit := gcd(bearer, height)
	sym.RowHeight = unit
	top, mid := bearer/unit, height/unit
	sym.Modules = make([]bool, w*(mid+2*top))
	for y := 0; y < mid+2*top; y++ {
		line := sym.Modules[y*w : (y+1)*w]
		if y < top || y >= top+mid {
			for x := range line {
				line[x] = true
			}
		} else {
			copy(line, row)
		}
	}
	return sym
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// digits sprawdza cyfry i cyfrę kontrolną: data ma n − 1 cyfr (koder dopisuje kontrolną) albo n cyfr (koder
// sprawdza kontrolną). Zwraca n cyfr jako wartości 0–9.
func digits(name string, data []byte, n int) ([]byte, error) {
	if len(data) != n && len(data) != n-1 {
		return nil, failf(barcode.InvalidData, "%s takes %d digits, or %d without the check digit; got %d characters", name, n, n-1, len(data))
	}
	out := make([]byte, n)
	for i, c := range data {
		if c < '0' || c > '9' {
			return nil, failf(barcode.InvalidData, "%s takes digits only; character %d is %q", name, i+1, c)
		}
		out[i] = c - '0'
	}
	// Cyfra kontrolna GS1: wagi 3 i 1 na przemian od prawej (GS1 General Specifications, „Check digit
	// calculations”).
	sum := 0
	for i := 0; i < n-1; i++ {
		if (n-1-i)%2 == 1 {
			sum += 3 * int(out[i])
		} else {
			sum += int(out[i])
		}
	}
	check := byte((10 - sum%10) % 10)
	if len(data) == n && out[n-1] != check {
		return nil, failf(barcode.InvalidData, "%s: check digit is %d, want %d", name, out[n-1], check)
	}
	out[n-1] = check
	return out, nil
}

func text(d []byte) string {
	b := make([]byte, len(d))
	for i, v := range d {
		b[i] = '0' + v
	}
	return string(b)
}

// eanL to szerokości elementów cyfry w zestawie L: przerwa, kreska, przerwa, kreska (razem 7 modułów). Zestaw R
// ma te same szerokości, ale zaczyna od kreski; zestaw G to L czytane od końca (Wikipedia, „International
// Article Number”).
var eanL = [10][4]int{
	{3, 2, 1, 1}, {2, 2, 2, 1}, {2, 1, 2, 2}, {1, 4, 1, 1}, {1, 1, 3, 2},
	{1, 2, 3, 1}, {1, 1, 1, 4}, {1, 3, 1, 2}, {1, 2, 1, 3}, {3, 1, 1, 2},
}

// eanParity: bit i (od najstarszego z sześciu) mówi, czy cyfra i lewej połowy EAN-13 jest w zestawie G; indeks
// to pierwsza cyfra numeru.
var eanParity = [10]uint8{0b000000, 0b001011, 0b001101, 0b001110, 0b010011, 0b011001, 0b011100, 0b010101, 0b010110, 0b011010}

func eanRow(left, right []byte, parity uint8) bars {
	row := make(bars, 0, 11+7*(len(left)+len(right))).add(true, 1, 1, 1)
	for i, d := range left {
		w := eanL[d]
		if parity>>(len(left)-1-i)&1 != 0 {
			w = [4]int{w[3], w[2], w[1], w[0]}
		}
		row = row.add(false, w[:]...)
	}
	row = row.add(false, 1, 1, 1, 1, 1)
	for _, d := range right {
		row = row.add(true, eanL[d][:]...)
	}
	return row.add(true, 1, 1, 1)
}

// EAN13 returns the EAN-13 symbol for 13 digits, or for 12 digits to which it appends the check digit. The
// quiet zone is 11 modules on the left and 7 on the right.
func EAN13(data []byte, opt Options) (*barcode.Symbol, error) {
	h, err := opt.height(69)
	if err != nil {
		return nil, err
	}
	d, err := digits("EAN-13", data, 13)
	if err != nil {
		return nil, err
	}
	return symbol(eanRow(d[1:7], d[7:], eanParity[d[0]]), h, 0, 11, 7, text(d)), nil
}

// UPCA returns the UPC-A symbol for 12 digits, or for 11 digits to which it appends the check digit. The quiet
// zone is 9 modules on each side.
func UPCA(data []byte, opt Options) (*barcode.Symbol, error) {
	h, err := opt.height(69)
	if err != nil {
		return nil, err
	}
	d, err := digits("UPC-A", data, 12)
	if err != nil {
		return nil, err
	}
	return symbol(eanRow(d[:6], d[6:], 0), h, 0, 9, 9, text(d)), nil
}

// EAN8 returns the EAN-8 symbol for 8 digits, or for 7 digits to which it appends the check digit. The quiet
// zone is 7 modules on each side.
func EAN8(data []byte, opt Options) (*barcode.Symbol, error) {
	h, err := opt.height(55)
	if err != nil {
		return nil, err
	}
	d, err := digits("EAN-8", data, 8)
	if err != nil {
		return nil, err
	}
	return symbol(eanRow(d[:4], d[4:], 0), h, 0, 7, 7, text(d)), nil
}

// itfWide: bit i (od najstarszego z pięciu) mówi, czy element i cyfry jest szeroki (Wikipedia, „Interleaved
// 2 of 5”). Każda cyfra ma dwa elementy szerokie.
var itfWide = [10]uint8{0b00110, 0b10001, 0b01001, 0b11000, 0b00101, 0b10100, 0b01100, 0b00011, 0b10010, 0b01010}

// Szerokość elementu wąskiego i szerokiego ITF w modułach: stosunek 3:1 mieści się w zakresie GS1 (2,25–3).
const (
	itfNarrow = 1
	itfWideW  = 3
	// itfBearer to grubość poziomej kreski ramki: dwa elementy wąskie, najmniejsza dopuszczona przez GS1 dla
	// druku bez form drukowych.
	itfBearer = 2
)

// ITF14 returns the ITF-14 symbol for 14 digits, or for 13 digits to which it appends the check digit. Wide
// elements are three modules. The quiet zone is 10 modules on each side. Horizontal bearer bars two modules
// thick are added above and below the bars unless Options.NoBearer is set; they add four rows to the symbol.
func ITF14(data []byte, opt Options) (*barcode.Symbol, error) {
	h, err := opt.height(32)
	if err != nil {
		return nil, err
	}
	d, err := digits("ITF-14", data, 14)
	if err != nil {
		return nil, err
	}
	// 4 moduły startu, 7 par po 18 modułów, 5 modułów stopu.
	row := make(bars, 0, 4+7*18+5).add(true, 1, 1, 1, 1)
	for i := 0; i < 14; i += 2 {
		for e := 4; e >= 0; e-- {
			for k, digit := range d[i : i+2] {
				w := itfNarrow
				if itfWide[digit]>>e&1 != 0 {
					w = itfWideW
				}
				row = row.add(k == 0, w)
			}
		}
	}
	row = row.add(true, itfWideW, itfNarrow, itfNarrow)
	bearer := itfBearer
	if opt.NoBearer {
		bearer = 0
	}
	return symbol(row, h, bearer, 10, 10, text(d)), nil
}
