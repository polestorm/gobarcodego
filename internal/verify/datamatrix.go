package verify

import (
	"errors"
	"fmt"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/dmtab"
	"github.com/polestorm/gobarcodego/internal/rs"
)

// Kodowania Data Matrix w DataMatrixResult.Modes.
const (
	DMASCII = iota
	DMC40
	DMText
	DMX12
	DMEdifact
	DMBase256
)

// DataMatrixResult to odczytana zawartość symbolu Data Matrix.
type DataMatrixResult struct {
	Rows, Cols int
	// Data to dane w postaci, w jakiej przyjmuje je koder: w GS1 separator FNC1 jest znakiem GS (0x1D).
	Data []byte
	GS1  bool
	// Modes to kolejne kodowania użyte w symbolu (bez powtórzeń sąsiednich); pierwsze jest zawsze DMASCII.
	Modes []int
	// Codewords to słowa danych razem z wypełnieniem.
	Codewords []byte
}

// dmOrder zwraca indeksy modułów macierzy danych w kolejności bitów kolejnych słów oraz informację, czy prawy
// dolny róg niesie stały wzorzec. To własny zapis rozmieszczenia, tablicowy: każde słowo ma osiem przesunięć
// względem punktu zaczepienia, a ujemne współrzędne narożników liczą się od końca.
func dmOrder(nrow, ncol int) (order []int, fixed bool) {
	taken := make([]bool, nrow*ncol)
	put := func(r, c int) {
		if r < 0 {
			r, c = r+nrow, c+4-(nrow+4)%8
		}
		if c < 0 {
			r, c = r+4-(ncol+4)%8, c+ncol
		}
		taken[r*ncol+c] = true
		order = append(order, r*ncol+c)
	}
	// Narożniki: {wiersz, kolumna}; wiersz ≥ 100 liczy się od dołu (100 = ostatni), kolumna ≥ 100 od prawej.
	const e = 100
	corners := [4][8][2]int{
		{{e, 0}, {e, 1}, {e, 2}, {0, e + 1}, {0, e}, {1, e}, {2, e}, {3, e}},
		{{e + 2, 0}, {e + 1, 0}, {e, 0}, {0, e + 3}, {0, e + 2}, {0, e + 1}, {0, e}, {1, e}},
		{{e + 2, 0}, {e + 1, 0}, {e, 0}, {0, e + 1}, {0, e}, {1, e}, {2, e}, {3, e}},
		{{e, 0}, {e, e}, {0, e + 2}, {0, e + 1}, {0, e}, {1, e + 2}, {1, e + 1}, {1, e}},
	}
	corner := func(k int) {
		for _, p := range corners[k] {
			r, c := p[0], p[1]
			if r >= e {
				r = nrow - 1 - (r - e)
			}
			if c >= e {
				c = ncol - 1 - (c - e)
			}
			put(r, c)
		}
	}
	word := func(r, c int) {
		for _, d := range [8][2]int{{2, 2}, {2, 1}, {1, 2}, {1, 1}, {1, 0}, {0, 2}, {0, 1}, {0, 0}} {
			put(r-d[0], c-d[1])
		}
	}
	free := func(r, c int) bool { return r >= 0 && r < nrow && c >= 0 && c < ncol && !taken[r*ncol+c] }
	r, c := 4, 0
	for r < nrow || c < ncol {
		if c == 0 {
			switch {
			case r == nrow:
				corner(0)
			case r == nrow-2 && ncol%4 != 0:
				corner(1)
			case r == nrow-2 && ncol%8 == 4:
				corner(2)
			}
		}
		if r == nrow+4 && c == 2 && ncol%8 == 0 {
			corner(3)
		}
		for ; r >= 0 && c < ncol; r, c = r-2, c+2 {
			if free(r, c) {
				word(r, c)
			}
		}
		r, c = r+1, c+3
		for ; r < nrow && c >= 0; r, c = r+2, c-2 {
			if free(r, c) {
				word(r, c)
			}
		}
		r, c = r+3, c+1
	}
	return order, !taken[nrow*ncol-1]
}

// DataMatrix odczytuje symbol Data Matrix ECC 200. Zwraca błąd, gdy cokolwiek odbiega od poprawnego symbolu:
// zły rozmiar, obramowanie regionu, stały wzorzec narożny, słowa korekcji, nieznane słowo, złe wypełnienie.
func DataMatrix(sym *barcode.Symbol) (*DataMatrixResult, error) {
	var size dmtab.Size
	for _, s := range dmtab.Sizes {
		if s.Rows == sym.Height && s.Cols == sym.Width {
			size = s
		}
	}
	if size.Rows == 0 || len(sym.Modules) != sym.Width*sym.Height {
		return nil, fmt.Errorf("verify: %d × %d is not a Data Matrix size", sym.Height, sym.Width)
	}
	if sym.QuietLeft < 1 || sym.QuietRight < 1 || sym.QuietTop < 1 || sym.QuietBottom < 1 {
		return nil, errors.New("verify: quiet zone narrower than 1 module")
	}
	rh, rw := size.Rows/size.RegionRows, size.Cols/size.RegionCols
	nrow, ncol := size.MapRows(), size.MapCols()
	grid := make([]bool, 0, nrow*ncol)
	for y := 0; y < size.Rows; y++ {
		for x := 0; x < size.Cols; x++ {
			dark := sym.Modules[y*size.Cols+x]
			ry, rx := y%rh, x%rw
			var want bool
			switch {
			case rx == 0 || ry == rh-1:
				want = true
			case ry == 0:
				want = rx%2 == 0
			case rx == rw-1:
				want = ry%2 == 1
			default:
				grid = append(grid, dark)
				continue
			}
			if dark != want {
				return nil, fmt.Errorf("verify: finder pattern module at row %d, column %d is wrong", y, x)
			}
		}
	}
	order, fixed := dmOrder(nrow, ncol)
	if len(order) != 8*(size.Data+size.EC) {
		return nil, fmt.Errorf("verify: placement gives %d modules, want %d", len(order), 8*(size.Data+size.EC))
	}
	if fixed {
		last := nrow*ncol - 1
		if !grid[last] || grid[last-1] || grid[last-ncol] || !grid[last-ncol-1] {
			return nil, errors.New("verify: fixed pattern in the lower right corner is wrong")
		}
	}
	words := make([]byte, size.Data+size.EC)
	for k, m := range order {
		if grid[m] {
			words[k/8] |= 0x80 >> (k % 8)
		}
	}
	// Bloki: słowo danych i należy do bloku i mod liczba bloków, słowo korekcji j do bloku j mod liczba bloków.
	enc := rs.NewEncoder(rs.DataMatrix, size.EC/size.Blocks, 1)
	for b := 0; b < size.Blocks; b++ {
		var data, check []byte
		for i := b; i < size.Data; i += size.Blocks {
			data = append(data, words[i])
		}
		for i := size.Data + b; i < len(words); i += size.Blocks {
			check = append(check, words[i])
		}
		if string(enc.Check(data)) != string(check) {
			return nil, fmt.Errorf("verify: error correction codewords of block %d do not match", b)
		}
	}
	res := &DataMatrixResult{Rows: size.Rows, Cols: size.Cols, Codewords: words[:size.Data]}
	if err := res.decode(); err != nil {
		return nil, err
	}
	return res, nil
}

// DataMatrixCodewords odczytuje same słowa danych symbolu (razem z wypełnieniem), bez macierzy. Liczba słów
// musi być pojemnością symbolu, bo od niej zależą reguły końca symbolu.
func DataMatrixCodewords(codewords []byte) (*DataMatrixResult, error) {
	res := &DataMatrixResult{Codewords: codewords}
	if err := res.decode(); err != nil {
		return nil, err
	}
	return res, nil
}

func (res *DataMatrixResult) enter(mode int) {
	if len(res.Modes) == 0 || res.Modes[len(res.Modes)-1] != mode {
		res.Modes = append(res.Modes, mode)
	}
}

// decode czyta słowa danych. Reguły końca symbolu: requirements/datamatrix.md, DM-009.
func (res *DataMatrixResult) decode() error {
	cw := res.Codewords
	i := 0
	upper := false
	out := func(c int) {
		if upper {
			c += 128
			upper = false
		}
		res.Data = append(res.Data, byte(c))
	}
	fnc1 := func() error {
		if i == 1 && len(res.Data) == 0 && !res.GS1 { // i wskazuje już za słowo FNC1
			res.GS1 = true
			return nil
		}
		if !res.GS1 {
			return errors.New("verify: FNC1 outside the first position in a symbol that is not GS1")
		}
		res.Data = append(res.Data, 0x1D)
		return nil
	}
	for i < len(cw) {
		res.enter(DMASCII)
		c := int(cw[i])
		i++
		switch {
		case c == 0 || c > 240:
			return fmt.Errorf("verify: codeword %d at position %d is not valid in ASCII encodation", c, i)
		case c <= 128:
			out(c - 1)
			continue
		case upper:
			return errors.New("verify: upper shift is not followed by a character")
		case c == 129:
			for ; i < len(cw); i++ {
				want := 129 + 149*(i+1)%253 + 1
				if want > 254 {
					want -= 254
				}
				if int(cw[i]) != want {
					return fmt.Errorf("verify: pad codeword %d at position %d, want %d", cw[i], i+1, want)
				}
			}
		case c <= 229:
			res.Data = append(res.Data, byte('0'+(c-130)/10), byte('0'+(c-130)%10))
		case c == 230 || c == 239 || c == 238:
			mode := map[int]int{230: DMC40, 239: DMText, 238: DMX12}[c]
			res.enter(mode)
			shift := 0
		triples:
			for {
				switch rest := len(cw) - i; {
				case rest == 0:
					break triples
				case rest == 1:
					// Ostatnie słowo symbolu jest w ASCII; kodery piszą tu także słowo powrotu.
					if cw[i] == 254 {
						i++
					}
					break triples
				case cw[i] == 254:
					i++
					break triples
				}
				v := int(cw[i])<<8 | int(cw[i+1])
				i += 2
				if v == 0 || v > 64000 {
					return fmt.Errorf("verify: value %d is not a triple of C40 values", v)
				}
				v--
				for _, x := range [3]int{v / 1600, v / 40 % 40, v % 40} {
					switch {
					case mode == DMX12:
						out(int("\r*> 0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"[x]))
					case shift == 0 && x < 3:
						shift = x + 1
						continue
					case shift == 0 && x == 3:
						out(' ')
					case shift == 0 && x < 14:
						out('0' + x - 4)
					case shift == 0 && mode == DMC40:
						out('A' + x - 14)
					case shift == 0:
						out('a' + x - 14)
					case shift == 1 && x < 32:
						out(x)
					case shift == 2 && x < 15:
						out(33 + x)
					case shift == 2 && x < 22:
						out(58 + x - 15)
					case shift == 2 && x < 27:
						out(91 + x - 22)
					case shift == 2 && x == 27:
						if upper {
							return errors.New("verify: upper shift before FNC1")
						}
						if !res.GS1 {
							return errors.New("verify: FNC1 in a symbol that is not GS1")
						}
						res.Data = append(res.Data, 0x1D)
					case shift == 2 && x == 30:
						if upper {
							return errors.New("verify: double upper shift")
						}
						upper = true
					case shift == 3 && x < 32 && mode == DMText && x >= 1 && x <= 26:
						out('A' + x - 1)
					case shift == 3 && x < 32:
						out(96 + x)
					default:
						return fmt.Errorf("verify: value %d is not valid after shift %d", x, shift)
					}
					shift = 0
				}
			}
			if upper {
				return errors.New("verify: upper shift is not followed by a character")
			}
		case c == 231:
			res.enter(DMBase256)
			unmask := func() (int, error) {
				if i >= len(cw) {
					return 0, errors.New("verify: Base 256 runs past the end of the symbol")
				}
				v := (int(cw[i]) - (149*(i+1)%255 + 1) + 256) % 256
				i++
				return v, nil
			}
			n, err := unmask()
			if err != nil {
				return err
			}
			switch {
			case n == 0:
				n = len(cw) - i
			case n >= 250:
				lo, err := unmask()
				if err != nil {
					return err
				}
				if n = (n-249)*250 + lo; lo >= 250 {
					return errors.New("verify: Base 256 length field is not canonical")
				}
			}
			for ; n > 0; n-- {
				v, err := unmask()
				if err != nil {
					return err
				}
				res.Data = append(res.Data, byte(v))
			}
		case c == 232:
			if err := fnc1(); err != nil {
				return err
			}
		case c == 235:
			upper = true
		case c == 240:
			res.enter(DMEdifact)
		quads:
			for {
				// Na granicy czwórki, gdy zostały najwyżej dwa słowa, reszta symbolu jest w ASCII.
				if len(cw)-i <= 2 {
					break
				}
				bits := uint32(cw[i])<<16 | uint32(cw[i+1])<<8 | uint32(cw[i+2])
				for k := 0; k < 4; k++ {
					v := int(bits >> (18 - 6*k) & 0x3F)
					if v == 31 {
						// ASCII zaczyna się od następnego pełnego słowa; reszta bitów musi być zerowa.
						used := (6*(k+1) + 7) / 8
						if bits<<(8+6*(k+1))>>(8+6*(k+1))>>(24-8*used) != 0 {
							return errors.New("verify: nonzero bits after the EDIFACT unlatch")
						}
						i += used
						break quads
					}
					if v < 32 {
						v += 64
					}
					out(v)
				}
				i += 3
			}
		default:
			return fmt.Errorf("verify: codeword %d at position %d is not supported", c, i)
		}
		if upper && c != 235 {
			return errors.New("verify: upper shift is not followed by a character")
		}
	}
	if upper {
		return errors.New("verify: upper shift at the end of the data")
	}
	return nil
}
