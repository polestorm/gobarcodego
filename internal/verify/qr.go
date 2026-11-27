// Package verify odczytuje idealną macierz symbolu (bez przetwarzania obrazu i bez naprawiania błędów) z powrotem
// do danych. To wyrocznia testów i fuzzingu (kryterium K5): działa bez programów zewnętrznych. Dzieli z koderem
// tabele z internal/qrtab i arytmetykę z internal/rs; niezależny osąd dają dekodery zewnętrzne w K1.
package verify

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/qrtab"
	"github.com/polestorm/gobarcodego/internal/rs"
)

// QRResult to odczytana zawartość symbolu QR.
type QRResult struct {
	Version int
	Level   int // 0…3: L, M, Q, H
	Mask    int
	// Data to dane w postaci, w jakiej przyjmuje je koder: w GS1 separator FNC1 jest znakiem GS (0x1D).
	Data []byte
	GS1  bool
	ECI  []int // numery z nagłówków ECI w kolejności wystąpienia
	// Modes to tryby kolejnych segmentów: 0 numeryczny, 1 alfanumeryczny, 2 bajtowy, 3 kanji.
	Modes []int
	// Codewords to słowa danych po złożeniu bloków.
	Codewords []byte
}

// levelOfBits odwraca przypisanie bitów poziomu w informacji o formacie (L = 01, M = 00, Q = 11, H = 10).
var levelOfBits = [4]int{1, 0, 3, 2}

// QR odczytuje symbol QR. Zwraca błąd, gdy cokolwiek odbiega od poprawnego symbolu: zła informacja o formacie
// lub wersji w którejkolwiek kopii, niezerowy syndrom bloku, nieznany tryb, złe wypełnienie.
func QR(sym *barcode.Symbol) (*QRResult, error) {
	size := sym.Width
	if sym.Height != size || size < 21 || size > 177 || (size-17)%4 != 0 || len(sym.Modules) != size*size {
		return nil, fmt.Errorf("verify: %d × %d is not a QR symbol size", sym.Width, sym.Height)
	}
	if sym.QuietLeft < 4 || sym.QuietRight < 4 || sym.QuietTop < 4 || sym.QuietBottom < 4 {
		return nil, errors.New("verify: quiet zone narrower than 4 modules")
	}
	res := &QRResult{Version: (size - 17) / 4}
	at := func(x, y int) uint32 {
		if sym.Modules[y*size+x] {
			return 1
		}
		return 0
	}

	// Informacja o formacie: dwie kopie, każda musi być dokładnym słowem kodu.
	var f1, f2 uint32
	for _, p := range [15][2]int{{0, 8}, {1, 8}, {2, 8}, {3, 8}, {4, 8}, {5, 8}, {7, 8}, {8, 8}, {8, 7}, {8, 5}, {8, 4}, {8, 3}, {8, 2}, {8, 1}, {8, 0}} {
		f1 = f1<<1 | at(p[0], p[1])
	}
	for y := size - 1; y >= size-7; y-- {
		f2 = f2<<1 | at(8, y)
	}
	for x := size - 8; x < size; x++ {
		f2 = f2<<1 | at(x, 8)
	}
	if f1 != f2 {
		return nil, fmt.Errorf("verify: format copies differ: %015b and %015b", f1, f2)
	}
	format := -1
	for d := uint(0); d < 32; d++ {
		if uint32(rs.FormatBits(d)) == f1 {
			format = int(d)
		}
	}
	if format < 0 {
		return nil, fmt.Errorf("verify: %015b is not a format codeword", f1)
	}
	res.Level, res.Mask = levelOfBits[format>>3], format&7
	if at(8, size-8) != 1 {
		return nil, errors.New("verify: the dark module is light")
	}

	function := qrFunctionMap(res.Version)
	if res.Version >= 7 {
		var v1, v2 uint32
		for i := 17; i >= 0; i-- {
			v1 = v1<<1 | at(i/3, size-11+i%3)
			v2 = v2<<1 | at(size-11+i%3, i/3)
		}
		if want := rs.VersionBits(res.Version); v1 != want || v2 != want {
			return nil, fmt.Errorf("verify: version information %018b, %018b; want %018b", v1, v2, want)
		}
	}
	if err := checkPatterns(sym, res.Version); err != nil {
		return nil, err
	}

	// Bity danych w kolejności rozmieszczenia, po zdjęciu maski.
	var stream []byte
	n := 0
	for col := size - 1; col > 0; col -= 2 {
		if col == 6 {
			col = 5
		}
		upward := ((size-1-col)/2)%2 == 0
		if col < 6 {
			upward = ((size-2-col)/2)%2 == 0
		}
		for k := 0; k < size; k++ {
			y := k
			if upward {
				y = size - 1 - k
			}
			for _, x := range [2]int{col, col - 1} {
				if function[y*size+x] {
					continue
				}
				bit := at(x, y)
				if qrMask(res.Mask, x, y) {
					bit ^= 1
				}
				if n%8 == 0 {
					stream = append(stream, 0)
				}
				stream[n/8] |= byte(bit) << (7 - n%8)
				n++
			}
		}
	}
	total := n / 8
	if n%8 != 0 {
		if stream[total] != 0 {
			return nil, errors.New("verify: remainder bits are not zero")
		}
		stream = stream[:total]
	}

	// Rozplot bloków i kontrola Reeda–Solomona.
	count := int(qrtab.BlockCount[res.Level][res.Version])
	ec := int(qrtab.ECPerBlock[res.Level][res.Version])
	short := total/count - ec
	long := total % count
	blocks := make([][]byte, count)
	pos := 0
	for i := 0; i <= short; i++ {
		for b := 0; b < count; b++ {
			if i < short || b >= count-long {
				blocks[b] = append(blocks[b], stream[pos])
				pos++
			}
		}
	}
	checks := make([][]byte, count)
	for i := 0; i < ec; i++ {
		for b := 0; b < count; b++ {
			checks[b] = append(checks[b], stream[pos])
			pos++
		}
	}
	enc := rs.NewEncoder(rs.QR, ec, 0)
	for b := range blocks {
		if !bytes.Equal(enc.Check(blocks[b]), checks[b]) {
			return nil, fmt.Errorf("verify: block %d fails the Reed–Solomon check", b)
		}
		res.Codewords = append(res.Codewords, blocks[b]...)
	}
	return res, res.parse()
}

// qrFunctionMap zaznacza moduły, które nie niosą danych. Liczy je z obszarów, nie z rysunku wzorców.
func qrFunctionMap(version int) []bool {
	size := qrtab.Size(version)
	m := make([]bool, size*size)
	fill := func(x0, y0, x1, y1 int) { // prostokąt domknięty
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				m[y*size+x] = true
			}
		}
	}
	fill(0, 0, 8, 8)           // lewy górny wzorzec, separator, format
	fill(size-8, 0, size-1, 8) // prawy górny
	fill(0, size-8, 8, size-1) // lewy dolny (z ciemnym modułem)
	fill(6, 0, 6, size-1)      // taktowanie
	fill(0, 6, size-1, 6)
	centers := qrtab.AlignmentCenters(version)
	for i, cy := range centers {
		for j, cx := range centers {
			last := len(centers) - 1
			if (i == 0 && (j == 0 || j == last)) || (i == last && j == 0) {
				continue
			}
			fill(cx-2, cy-2, cx+2, cy+2)
		}
	}
	if version >= 7 {
		fill(0, size-11, 5, size-9)
		fill(size-11, 0, size-9, 5)
	}
	return m
}

// checkPatterns sprawdza wzorce wyszukiwania z separatorami, taktowanie i wzorce wyrównania.
func checkPatterns(sym *barcode.Symbol, version int) error {
	size := sym.Width
	want := func(x, y int, dark bool, what string) error {
		if x < 0 || y < 0 || x >= size || y >= size || sym.Modules[y*size+x] == dark {
			return nil
		}
		return fmt.Errorf("verify: %s: wrong module at column %d, row %d", what, x, y)
	}
	ring := func(d int) int {
		if d < 0 {
			return -d
		}
		return d
	}
	for _, c := range [3][2]int{{3, 3}, {size - 4, 3}, {3, size - 4}} {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				d := max(ring(dx), ring(dy))
				if err := want(c[0]+dx, c[1]+dy, d <= 1 || d == 3, "finder pattern"); err != nil {
					return err
				}
			}
		}
	}
	for i := 8; i < size-8; i++ {
		if err := want(i, 6, i%2 == 0, "timing pattern"); err != nil {
			return err
		}
		if err := want(6, i, i%2 == 0, "timing pattern"); err != nil {
			return err
		}
	}
	centers := qrtab.AlignmentCenters(version)
	for i, cy := range centers {
		for j, cx := range centers {
			last := len(centers) - 1
			if (i == 0 && (j == 0 || j == last)) || (i == last && j == 0) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					if err := want(cx+dx, cy+dy, max(ring(dx), ring(dy)) != 1, "alignment pattern"); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func qrMask(mask, x, y int) bool {
	switch mask {
	case 0:
		return (y+x)&1 == 0
	case 1:
		return y&1 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (y+x)%3 == 0
	case 4:
		return (y/2+x/3)&1 == 0
	case 5:
		return (y*x)%2+(y*x)%3 == 0
	case 6:
		return ((y*x)%2+(y*x)%3)&1 == 0
	}
	return ((y+x)%2+(y*x)%3)&1 == 0
}

const qrAlnum = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:"

type bitReader struct {
	data []byte
	pos  int
}

func (r *bitReader) left() int { return 8*len(r.data) - r.pos }

func (r *bitReader) take(n int) (int, error) {
	if r.left() < n {
		return 0, errors.New("verify: bit stream ends inside a segment")
	}
	v := 0
	for i := 0; i < n; i++ {
		v = v<<1 | int(r.data[r.pos/8]>>(7-r.pos%8)&1)
		r.pos++
	}
	return v, nil
}

// parse czyta segmenty ze słów danych i sprawdza zakończenie: terminator, zera do granicy słowa, słowa 236 i 17.
func (res *QRResult) parse() error {
	group := 0
	if res.Version >= 27 {
		group = 2
	} else if res.Version >= 10 {
		group = 1
	}
	r := &bitReader{data: res.Codewords}
	var take func(n int) int
	var failed error
	take = func(n int) int {
		v, err := r.take(n)
		if err != nil && failed == nil {
			failed = err
		}
		return v
	}
	for failed == nil && r.left() >= 4 {
		mode := take(4)
		if mode == 0 {
			break
		}
		switch mode {
		case 0b0111:
			switch b := take(8); {
			case b&0x80 == 0:
				res.ECI = append(res.ECI, b)
			case b&0xC0 == 0x80:
				res.ECI = append(res.ECI, (b&0x3F)<<8|take(8))
			case b&0xE0 == 0xC0:
				res.ECI = append(res.ECI, (b&0x1F)<<16|take(16))
			default:
				return errors.New("verify: malformed ECI designator")
			}
		case 0b0101:
			if res.GS1 || len(res.Modes) > 0 {
				return errors.New("verify: FNC1 indicator is not before the first segment")
			}
			res.GS1 = true
		case 0b0001:
			res.Modes = append(res.Modes, 0)
			n := take(qrtab.CountBits[group][0])
			for ; n >= 3 && failed == nil; n -= 3 {
				v := take(10)
				if v > 999 {
					return errors.New("verify: numeric group above 999")
				}
				res.Data = append(res.Data, byte('0'+v/100), byte('0'+v/10%10), byte('0'+v%10))
			}
			switch n {
			case 2:
				v := take(7)
				if v > 99 {
					return errors.New("verify: numeric pair above 99")
				}
				res.Data = append(res.Data, byte('0'+v/10), byte('0'+v%10))
			case 1:
				v := take(4)
				if v > 9 {
					return errors.New("verify: numeric digit above 9")
				}
				res.Data = append(res.Data, byte('0'+v))
			}
		case 0b0010:
			res.Modes = append(res.Modes, 1)
			n := take(qrtab.CountBits[group][1])
			var chars []byte
			for ; n >= 2 && failed == nil; n -= 2 {
				v := take(11)
				if v >= 45*45 {
					return errors.New("verify: alphanumeric pair out of range")
				}
				chars = append(chars, qrAlnum[v/45], qrAlnum[v%45])
			}
			if n == 1 {
				v := take(6)
				if v >= 45 {
					return errors.New("verify: alphanumeric character out of range")
				}
				chars = append(chars, qrAlnum[v])
			}
			if !res.GS1 {
				res.Data = append(res.Data, chars...)
				break
			}
			// GS1: „%%” to znak %, pojedynczy „%” to FNC1 w roli separatora.
			for i := 0; i < len(chars); i++ {
				switch {
				case chars[i] != '%':
					res.Data = append(res.Data, chars[i])
				case i+1 < len(chars) && chars[i+1] == '%':
					res.Data = append(res.Data, '%')
					i++
				default:
					res.Data = append(res.Data, 0x1D)
				}
			}
		case 0b0100:
			res.Modes = append(res.Modes, 2)
			for n := take(qrtab.CountBits[group][2]); n > 0 && failed == nil; n-- {
				res.Data = append(res.Data, byte(take(8)))
			}
		case 0b1000:
			res.Modes = append(res.Modes, 3)
			for n := take(qrtab.CountBits[group][3]); n > 0 && failed == nil; n-- {
				v := take(13)
				v = v/0xC0<<8 | v%0xC0
				if v < 0x1F00 {
					v += 0x8140
				} else {
					v += 0xC140
				}
				res.Data = append(res.Data, byte(v>>8), byte(v))
			}
		default:
			return fmt.Errorf("verify: unknown mode indicator %04b", mode)
		}
	}
	if failed != nil {
		return failed
	}
	// Po terminatorze: zera do granicy słowa, potem słowa wypełniające.
	for r.pos%8 != 0 {
		if take(1) != 0 {
			return errors.New("verify: non-zero bits after the terminator")
		}
	}
	for i, b := range res.Codewords[r.pos/8:] {
		if want := [2]byte{0xEC, 0x11}[i%2]; b != want {
			return fmt.Errorf("verify: pad codeword %d is %d, want %d", i, b, want)
		}
	}
	return nil
}
