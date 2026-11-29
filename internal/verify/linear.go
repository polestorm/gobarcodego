package verify

import (
	"errors"
	"fmt"

	"github.com/polestorm/gobarcodego/barcode"
)

// LinearResult to odczytana zawartość symbolu 1D.
type LinearResult struct {
	// Data to dane w postaci, w jakiej przyjmuje je koder: cyfry z cyfrą kontrolną (EAN, UPC, ITF-14) albo
	// bajty Code 128; w GS1-128 separator FNC1 jest znakiem GS (0x1D).
	Data []byte
	GS1  bool
	// Values to wartości znaków Code 128 od startu do znaku kontrolnego włącznie.
	Values []int
	// Bearer to grubość poziomych kresek ramki (ITF-14) w modułach.
	Bearer int
}

// runs zwraca szerokości kolejnych elementów wiersza kresek, zaczynając od kreski. Sprawdza, że wszystkie
// wiersze symbolu są jednakowe poza pełnymi ciemnymi wierszami ramki nad i pod kreskami oraz że strefa ciszy
// ma wymaganą szerokość.
func runs(sym *barcode.Symbol, quietLeft, quietRight int) (widths []int, bearer int, err error) {
	w, h := sym.Width, sym.Height
	if w < 1 || h < 1 || len(sym.Modules) != w*sym.Rows() || h != sym.Rows()*max(sym.RowHeight, 1) {
		return nil, 0, errors.New("verify: symbol has no modules")
	}
	if sym.QuietLeft < quietLeft || sym.QuietRight < quietRight {
		return nil, 0, fmt.Errorf("verify: quiet zone %d and %d, want at least %d and %d", sym.QuietLeft, sym.QuietRight, quietLeft, quietRight)
	}
	full := func(y int) bool {
		for x := 0; x < w; x++ {
			if !sym.Dark(x, y) {
				return false
			}
		}
		return true
	}
	for bearer < h/2 && full(bearer) && full(h-1-bearer) {
		bearer++
	}
	row := make([]bool, w)
	for x := range row {
		row[x] = sym.Dark(x, bearer)
	}
	for y := bearer; y < h-bearer; y++ {
		for x := 0; x < w; x++ {
			if sym.Dark(x, y) != row[x] {
				return nil, 0, fmt.Errorf("verify: row %d differs from the first row of bars", y)
			}
		}
	}
	if !row[0] || !row[w-1] {
		return nil, 0, errors.New("verify: the symbol does not start and end with a bar")
	}
	n := 0
	for x := 0; x < w; x++ {
		n++
		if x == w-1 || row[x+1] != row[x] {
			widths = append(widths, n)
			n = 0
		}
	}
	return widths, bearer, nil
}

// code128Patterns to tabela wzorów Code 128 zapisana niezależnie od kodera: szerokości sześciu elementów jako
// cyfry liczby dziesiętnej (Wikipedia, „Code 128”).
var code128Patterns = [106]int{
	212222, 222122, 222221, 121223, 121322, 131222, 122213, 122312, 132212, 221213, 221312, 231212, 112232, 122132,
	122231, 113222, 123122, 123221, 223211, 221132, 221231, 213212, 223112, 312131, 311222, 321122, 321221, 312212,
	322112, 322211, 212123, 212321, 232121, 111323, 131123, 131321, 112313, 132113, 132311, 211313, 231113, 231311,
	112133, 112331, 132131, 113123, 113321, 133121, 313121, 211331, 231131, 213113, 213311, 213131, 311123, 311321,
	331121, 312113, 312311, 332111, 314111, 221411, 431111, 111224, 111422, 121124, 121421, 141122, 141221, 112214,
	112412, 122114, 122411, 142112, 142211, 241211, 221114, 413111, 241112, 134111, 111242, 121142, 121241, 114212,
	124112, 124211, 411212, 421112, 421211, 212141, 214121, 412121, 111143, 111341, 131141, 114113, 114311, 411113,
	411311, 113141, 114131, 311141, 411131, 211412, 211214, 211232,
}

// Code128 odczytuje symbol Code 128 albo GS1-128. Zwraca błąd, gdy cokolwiek odbiega od poprawnego symbolu:
// nieznany wzór, zły znak kontrolny, zły stop, strefa ciszy węższa niż 10 modułów.
func Code128(sym *barcode.Symbol) (*LinearResult, error) {
	widths, bearer, err := runs(sym, 10, 10)
	if err != nil {
		return nil, err
	}
	if bearer != 0 || len(widths) < 6*3+7 || (len(widths)-7)%6 != 0 {
		return nil, fmt.Errorf("verify: %d elements do not make a Code 128 symbol", len(widths))
	}
	stop := widths[len(widths)-7:]
	for i, want := range [7]int{2, 3, 3, 1, 1, 1, 2} {
		if stop[i] != want {
			return nil, errors.New("verify: the stop character is wrong")
		}
	}
	res := &LinearResult{}
	for i := 0; i < len(widths)-7; i += 6 {
		key := 0
		for _, w := range widths[i : i+6] {
			key = key*10 + w
		}
		v := -1
		for k, p := range code128Patterns {
			if p == key {
				v = k
			}
		}
		if v < 0 {
			return nil, fmt.Errorf("verify: pattern %d is not a Code 128 character", key)
		}
		res.Values = append(res.Values, v)
	}
	vals := res.Values
	sum := vals[0]
	for i, v := range vals[1 : len(vals)-1] {
		sum += (i + 1) * v
	}
	if sum%103 != vals[len(vals)-1] {
		return nil, fmt.Errorf("verify: check character %d, want %d", vals[len(vals)-1], sum%103)
	}
	if vals[0] < 103 || vals[0] > 105 {
		return nil, fmt.Errorf("verify: %d is not a start character", vals[0])
	}
	set := vals[0] - 103 // 0: A, 1: B, 2: C
	shift := false
	for i, v := range vals[1 : len(vals)-1] {
		use := set
		if shift {
			use, shift = 1-set, false
		}
		switch {
		case v == 102:
			if i == 0 {
				res.GS1 = true
			} else if res.GS1 {
				res.Data = append(res.Data, 0x1D)
			} else {
				return nil, errors.New("verify: FNC1 inside a symbol that is not GS1")
			}
		case use == 2 && v < 100:
			res.Data = append(res.Data, byte('0'+v/10), byte('0'+v%10))
		case use == 2 && v == 100, use == 0 && v == 100:
			set = 1
		case use == 2 && v == 101, use == 1 && v == 101:
			set = 0
		case use != 2 && v == 99:
			set = 2
		case use != 2 && v == 98:
			shift = true
		case use == 0 && v < 64:
			res.Data = append(res.Data, byte(v+32))
		case use == 0 && v < 96:
			res.Data = append(res.Data, byte(v-64))
		case use == 1 && v < 96:
			res.Data = append(res.Data, byte(v+32))
		default:
			return nil, fmt.Errorf("verify: value %d is not supported in code set %c", v, 'A'+use)
		}
	}
	if shift {
		return nil, errors.New("verify: Shift is not followed by a character")
	}
	return res, nil
}

// eanDigit zwraca cyfrę i zestaw (0: L albo R, 1: G) dla czterech szerokości elementów w kolejności od lewej.
// Wzory L zapisane jako liczby: przerwa, kreska, przerwa, kreska; R ma te same szerokości, G odwrócone.
func eanDigit(w []int) (digit, set int, ok bool) {
	key := w[0]*1000 + w[1]*100 + w[2]*10 + w[3]
	rev := w[3]*1000 + w[2]*100 + w[1]*10 + w[0]
	for d, p := range [10]int{3211, 2221, 2122, 1411, 1132, 1231, 1114, 1312, 1213, 3112} {
		if p == key {
			return d, 0, true
		}
		if p == rev {
			return d, 1, true
		}
	}
	return 0, 0, false
}

// EAN odczytuje symbol EAN-13, UPC-A (jako 13 cyfr z zerem na początku) albo EAN-8 i sprawdza cyfrę kontrolną.
// quietLeft i quietRight to strefa ciszy wymagana przez symbolikę, którą zamierzał wywołujący.
func EAN(sym *barcode.Symbol, quietLeft, quietRight int) (*LinearResult, error) {
	widths, bearer, err := runs(sym, quietLeft, quietRight)
	if err != nil {
		return nil, err
	}
	half := 0
	switch {
	case bearer != 0:
		return nil, errors.New("verify: EAN symbols have no bearer bars")
	case sym.Width == 95 && len(widths) == 3+24+5+24+3:
		half = 6
	case sym.Width == 67 && len(widths) == 3+16+5+16+3:
		half = 4
	default:
		return nil, fmt.Errorf("verify: %d modules in %d elements are not an EAN or UPC symbol", sym.Width, len(widths))
	}
	for _, i := range []int{0, 1, 2, 3 + 4*half, 4 + 4*half, 5 + 4*half, 6 + 4*half, 7 + 4*half, len(widths) - 3, len(widths) - 2, len(widths) - 1} {
		if widths[i] != 1 {
			return nil, errors.New("verify: a guard pattern is wrong")
		}
	}
	res := &LinearResult{}
	parity := 0
	for side := 0; side < 2; side++ {
		for k := 0; k < half; k++ {
			at := 3 + 4*k + side*(4*half+5)
			d, set, ok := eanDigit(widths[at : at+4])
			if !ok || side == 1 && set != 0 {
				return nil, fmt.Errorf("verify: element group %d is not a digit", side*half+k+1)
			}
			parity = parity<<1 | set
			res.Data = append(res.Data, byte('0'+d))
		}
	}
	if half == 6 {
		first := -1
		for d, p := range [10]int{0b000000, 0b001011, 0b001101, 0b001110, 0b010011, 0b011001, 0b011100, 0b010101, 0b010110, 0b011010} {
			if p == parity>>6 {
				first = d
			}
		}
		if first < 0 {
			return nil, errors.New("verify: the parity of the left half does not encode a digit")
		}
		res.Data = append([]byte{byte('0' + first)}, res.Data...)
	} else if parity != 0 {
		return nil, errors.New("verify: EAN-8 uses set G")
	}
	return res, checkDigit(res.Data)
}

// checkDigit sprawdza cyfrę kontrolną GS1 liczoną od prawej: suma cyfr z wagami 1, 3, 1, 3, … (cyfra kontrolna
// ma wagę 1) dzieli się przez 10.
func checkDigit(d []byte) error {
	sum := 0
	for i := range d {
		v := int(d[len(d)-1-i] - '0')
		if i%2 == 1 {
			v *= 3
		}
		sum += v
	}
	if sum%10 != 0 {
		return errors.New("verify: wrong check digit")
	}
	return nil
}

// ITF14 odczytuje symbol ITF-14: 14 cyfr, elementy szerokie trzy razy szersze od wąskich, cyfra kontrolna.
func ITF14(sym *barcode.Symbol) (*LinearResult, error) {
	widths, bearer, err := runs(sym, 10, 10)
	if err != nil {
		return nil, err
	}
	if len(widths) != 4+70+3 {
		return nil, fmt.Errorf("verify: %d elements are not an ITF-14 symbol", len(widths))
	}
	for i, want := range [4]int{1, 1, 1, 1} {
		if widths[i] != want {
			return nil, errors.New("verify: the start pattern is wrong")
		}
	}
	if stop := widths[74:]; stop[0] != 3 || stop[1] != 1 || stop[2] != 1 {
		return nil, errors.New("verify: the stop pattern is wrong")
	}
	res := &LinearResult{Bearer: bearer}
	for pair := 0; pair < 7; pair++ {
		for k := 0; k < 2; k++ {
			key := 0
			for e := 0; e < 5; e++ {
				switch widths[4+10*pair+2*e+k] {
				case 1:
					key = key * 2
				case 3:
					key = key*2 + 1
				default:
					return nil, errors.New("verify: an element is neither narrow nor wide")
				}
			}
			d := -1
			for digit, p := range [10]int{0b00110, 0b10001, 0b01001, 0b11000, 0b00101, 0b10100, 0b01100, 0b00011, 0b10010, 0b01010} {
				if p == key {
					d = digit
				}
			}
			if d < 0 {
				return nil, errors.New("verify: an element group is not a digit")
			}
			res.Data = append(res.Data, byte('0'+d))
		}
	}
	return res, checkDigit(res.Data)
}
