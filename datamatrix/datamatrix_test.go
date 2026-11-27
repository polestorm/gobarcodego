package datamatrix

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/dmtab"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/internal/verify"
	"github.com/polestorm/gobarcodego/render"
)

// roundTrip koduje dane i sprawdza własnym dekoderem, że symbol niesie te same dane.
func roundTrip(t *testing.T, data []byte, opt Options) *result {
	t.Helper()
	r, err := encode(data, opt)
	if err != nil {
		t.Fatalf("encode(%q, %+v): %v", clip(data), opt, err)
	}
	got, err := verify.DataMatrix(r.symbol)
	if err != nil {
		t.Fatalf("verify(%q, %+v): %v (codewords %v)", clip(data), opt, err, clip(r.codewords))
	}
	if !bytes.Equal(got.Data, data) || got.GS1 != opt.GS1 {
		t.Fatalf("%+v: decoded %q (GS1 %v), want %q; codewords %v", opt, clip(got.Data), got.GS1, clip(data), clip(r.codewords))
	}
	if got.Rows != r.size.Rows || got.Cols != r.size.Cols || !bytes.Equal(got.Codewords, r.codewords) {
		t.Fatalf("decoder and encoder disagree on the size or the codewords")
	}
	return r
}

func clip(b []byte) []byte {
	if len(b) > 60 {
		return b[:60]
	}
	return b
}

func isTooLarge(err error) bool { return errors.Is(err, &barcode.Error{Code: barcode.TooLarge}) }

// REQ: DM-001
func TestSizes(t *testing.T) {
	squares, rects := 0, 0
	for i, s := range dmtab.Sizes {
		if s.Rows == s.Cols {
			squares++
		} else {
			rects++
		}
		if (s.Rows == s.Cols) != (i < dmtab.Squares) {
			t.Errorf("%d × %d is on the wrong side of dmtab.Squares", s.Rows, s.Cols)
		}
		if s.Rows%s.RegionRows != 0 || s.Cols%s.RegionCols != 0 {
			t.Errorf("%d × %d does not split into equal regions", s.Rows, s.Cols)
		}
		if got := s.MapRows() * s.MapCols() / 8; got != s.Data+s.EC {
			t.Errorf("%d × %d: %d data + %d check codewords, the data area holds %d", s.Rows, s.Cols, s.Data, s.EC, got)
		}
		if s.EC%s.Blocks != 0 || (s.Data+s.EC+s.Blocks-1)/s.Blocks > 255 {
			t.Errorf("%d × %d: blocks do not fit Reed–Solomon over GF(256)", s.Rows, s.Cols)
		}
		if i > 0 && i != dmtab.Squares && s.Data <= dmtab.Sizes[i-1].Data {
			t.Errorf("%d × %d: capacity does not grow", s.Rows, s.Cols)
		}
		r := roundTrip(t, nil, Options{Rows: s.Rows, Columns: s.Cols})
		sym := r.symbol
		if sym.Width != s.Cols || sym.Height != s.Rows || len(sym.Modules) != s.Rows*s.Cols {
			t.Errorf("%d × %d: symbol is %d × %d", s.Rows, s.Cols, sym.Height, sym.Width)
		}
		if sym.QuietLeft != 1 || sym.QuietRight != 1 || sym.QuietTop != 1 || sym.QuietBottom != 1 {
			t.Errorf("%d × %d: quiet zone is not 1 module", s.Rows, s.Cols)
		}
	}
	if squares != 24 || rects != 6 {
		t.Errorf("%d squares and %d rectangles, want 24 and 6", squares, rects)
	}
	first, last := dmtab.Sizes[0], dmtab.Sizes[dmtab.Squares-1]
	if first.Rows != 10 || last.Rows != 144 || last.Data != 1558 || dmtab.Sizes[24].Cols != 18 || dmtab.Sizes[29].Cols != 48 {
		t.Errorf("unexpected ends of the size table")
	}
}

// REQ: DM-002
func TestFinderPattern(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	for _, s := range dmtab.Sizes {
		data := make([]byte, r.IntN(s.Data))
		for i := range data {
			data[i] = byte('a' + r.IntN(26))
		}
		sym := roundTrip(t, data, Options{Rows: s.Rows, Columns: s.Cols}).symbol
		rh, rw := s.Rows/s.RegionRows, s.Cols/s.RegionCols
		for y := 0; y < s.Rows; y++ {
			for x := 0; x < s.Cols; x++ {
				ry, rx := y%rh, x%rw
				var want bool
				switch {
				case rx == 0, ry == rh-1: // lewa kolumna i dolny wiersz regionu
					want = true
				case ry == 0: // górny wiersz: ciemne co drugi, od lewej
					want = rx%2 == 0
				case rx == rw-1: // prawa kolumna: ciemne co drugi, od dołu
					want = (rh-1-ry)%2 == 0
				default:
					continue
				}
				if sym.Dark(x, y) != want {
					t.Fatalf("%d × %d: finder module at row %d, column %d is %v", s.Rows, s.Cols, y, x, !want)
				}
			}
		}
		if sym.Dark(s.Cols-1, 0) || !sym.Dark(0, 0) || !sym.Dark(s.Cols-1, s.Rows-1) {
			t.Errorf("%d × %d: corner modules are wrong", s.Rows, s.Cols)
		}
	}
}

// REQ: DM-003
func TestPlacement(t *testing.T) {
	for i, s := range dmtab.Sizes {
		lay, _ := layoutOf(i)
		nrow, ncol := s.MapRows(), s.MapCols()
		if len(lay.bits) != 8*(s.Data+s.EC) {
			t.Fatalf("%d × %d: %d modules placed, want %d", s.Rows, s.Cols, len(lay.bits), 8*(s.Data+s.EC))
		}
		seen := make([]int, nrow*ncol)
		for _, m := range lay.bits {
			seen[m]++
		}
		free := 0
		for m, n := range seen {
			if n > 1 {
				t.Fatalf("%d × %d: module %d belongs to %d bits", s.Rows, s.Cols, m, n)
			}
			if n == 0 {
				free++
			}
		}
		wantFixed := nrow*ncol%8 == 4
		if lay.fixed != wantFixed || free != nrow*ncol%8 {
			t.Fatalf("%d × %d: fixed corner %v with %d free modules", s.Rows, s.Cols, lay.fixed, free)
		}
		if wantFixed {
			for _, m := range []int{nrow*ncol - 1, nrow*ncol - 2, (nrow-1)*ncol - 1, (nrow-1)*ncol - 2} {
				if seen[m] != 0 {
					t.Fatalf("%d × %d: the fixed corner is used by a codeword", s.Rows, s.Cols)
				}
			}
			sym := roundTrip(t, nil, Options{Rows: s.Rows, Columns: s.Cols}).symbol
			x, y := s.Cols-2, s.Rows-2 // prawy dolny moduł macierzy danych
			if !sym.Dark(x, y) || sym.Dark(x-1, y) || sym.Dark(x, y-1) || !sym.Dark(x-1, y-1) {
				t.Errorf("%d × %d: fixed corner pattern is wrong", s.Rows, s.Cols)
			}
		}
		// Pierwsze słowo zaczyna się w lewym górnym rogu macierzy danych; jego kształt zawija się na dolną
		// i prawą krawędź, a najmłodszy bit leży w wierszu 4, kolumnie 0.
		// (w macierzach o 6 wierszach pierwszy jest układ narożny).
		if nrow != 6 && lay.bits[7] != int32(4*ncol) {
			t.Errorf("%d × %d: the first codeword ends at module %d", s.Rows, s.Cols, lay.bits[7])
		}
	}
}

// REQ: DM-004 DM-008
func TestASCIIVectors(t *testing.T) {
	// https://en.wikipedia.org/wiki/Data_Matrix: „123456” w 10×10 i „Wikipedia” w 16×16 ze słowami korekcji.
	r := roundTrip(t, []byte("123456"), Options{})
	if want := []byte{142, 164, 186}; !bytes.Equal(r.codewords, want) || r.size.Rows != 10 {
		t.Errorf("123456: %v in %d × %d, want %v in 10 × 10", r.codewords, r.size.Rows, r.size.Cols, want)
	}
	// Przykład z Wikipedii jest w samym ASCII; koder mieści te dane w mniejszym symbolu (Text), więc tu
	// kodowanie jest wymuszone.
	in, runs := whole(modeASCII, "Wikipedia")
	want := []byte{88, 106, 108, 106, 113, 102, 101, 106, 98, 129, 251, 147, 104, 216, 88, 39, 233, 202, 71, 217, 26, 92, 25, 232}
	_, enc := layoutOf(3)
	if got := interleave(dmtab.Sizes[3], enc, emitRuns(t, in, runs, 12)); !bytes.Equal(got, want) {
		t.Errorf("Wikipedia: %v, want %v", got, want)
	}
	if r := roundTrip(t, []byte("Wikipedia"), Options{}); r.size.Rows != 14 {
		t.Errorf("Wikipedia: %d × %d, want 14 × 14", r.size.Rows, r.size.Cols)
	}
	// Nieparzysta liczba cyfr, znak ≥ 128 (235 i znak − 127), pusty symbol z samym wypełnieniem.
	for _, tc := range []struct {
		data string
		want []byte
	}{
		{"12345", []byte{142, 164, '5' + 1}},
		{"a1b", []byte{'a' + 1, '1' + 1, 'b' + 1}},
		{"\xe9", []byte{235, 0xE9 - 127, 129}},
		{"\x00\x7f", []byte{1, 128, 129}},
		{"", []byte{129, 175, 70}},
	} {
		if r := roundTrip(t, []byte(tc.data), Options{}); !bytes.Equal(r.codewords, tc.want) {
			t.Errorf("%q: %v, want %v", tc.data, r.codewords, tc.want)
		}
	}
}

// emitRuns zapisuje dane wymuszonymi ciągami w najmniejszym kwadracie, w którym się mieszczą, i sprawdza
// dekoderem słów, że wynik niesie te same dane.
func emitRuns(t *testing.T, in input, runs []run, minCapacity int) []byte {
	t.Helper()
	for _, s := range dmtab.Sizes[:dmtab.Squares] {
		if s.Data < minCapacity {
			continue
		}
		cw, ok := emit(in, runs, s.Data)
		if !ok {
			continue
		}
		got, err := verify.DataMatrixCodewords(cw)
		if err != nil || !bytes.Equal(got.Data, in.data) || got.GS1 != in.gs1 {
			t.Fatalf("runs %v of %q: codewords %v decode to %q, %v", runs, clip(in.data), clip(cw), clip(got.Data), err)
		}
		return cw
	}
	t.Fatalf("runs %v of %q do not fit any square", runs, clip(in.data))
	return nil
}

func whole(mode int, data string) (input, []run) {
	return input{data: []byte(data)}, []run{{mode, 0, len(data)}}
}

// REQ: DM-005
func TestC40TextX12(t *testing.T) {
	// A = 14, I = 22, M = 26: 1600·14 + 40·22 + 26 + 1 = 23307 = 91·256 + 11.
	for _, tc := range []struct {
		mode     int
		data     string
		capacity int
		want     []byte
	}{
		{modeC40, "AIMAIMAIM", 12, []byte{230, 91, 11, 91, 11, 91, 11, 254, 129, 101, 251, 147}},
		{modeText, "aimaimaim", 12, []byte{239, 91, 11, 91, 11, 91, 11, 254, 129, 101, 251, 147}},
		{modeX12, "AIMAIMAIM", 12, []byte{238, 91, 11, 91, 11, 91, 11, 254, 129, 101, 251, 147}},
		// Wartości skrajne: spacja 3, cyfry 4–13, Z = 39; X12: CR 0, * 1, > 2.
		{modeC40, " 09", 5, []byte{230, byte((1600*3 + 40*4 + 13 + 1) >> 8), byte((1600*3 + 40*4 + 13 + 1) & 255), 254, 129}},
		{modeX12, "\r*>ZZZ", 8, []byte{238, 0, 43, 250, 0, 254, 129, 56}},
		// Przesunięcia: 1 (znak sterujący), 2 (interpunkcja), 3 (małe litery w C40, wielkie w Text).
		{modeC40, "\x01!a", 5, []byte{230, byte((0*1600 + 1*40 + 1 + 1) >> 8), 42, byte((0*1600 + 2*40 + 1 + 1) >> 8), 82}},
		{modeText, "A_`", 5, []byte{239, byte((2*1600 + 1*40 + 1 + 1) >> 8), byte((2*1600 + 1*40 + 1 + 1) & 255), byte((26*1600 + 2*40 + 0 + 1) >> 8), byte((26*1600 + 2*40 + 0 + 1) & 255)}},
	} {
		in, runs := whole(tc.mode, tc.data)
		if got := emitRuns(t, in, runs, tc.capacity); !bytes.Equal(got, tc.want) {
			t.Errorf("mode %d, %q: %v, want %v", tc.mode, tc.data, got, tc.want)
		}
	}
	// Każdy bajt w C40 i w Text, także ≥ 128 (przesunięcie górne), wraca z dekodera bez zmian.
	all := make([]byte, 0, 3*256)
	for c := 0; c < 256; c++ {
		all = append(all, byte(c))
	}
	for c := 255; c >= 0; c-- {
		all = append(all, byte(c), 'x', 'X')
	}
	for _, mode := range []int{modeC40, modeText} {
		for cut := 0; cut < 6; cut++ {
			in := input{data: all[cut:]}
			runs := []run{{mode, 0, len(in.data)}}
			if _, ok := emit(in, runs, 1558); !ok {
				continue // liczba wartości nie zamyka trójki
			}
			emitRuns(t, in, runs, 0)
		}
	}
	if _, ok := emit(input{data: []byte("a")}, []run{{modeX12, 0, 1}}, 12); ok {
		t.Errorf("X12 accepted a lower case letter")
	}
}

// REQ: DM-006
func TestEdifact(t *testing.T) {
	// D = 4, A = 1, T = 20: 000100 000001 010100 000001 → 16, 21, 1; wartość kończąca 31 w nowym słowie: 124.
	for _, tc := range []struct {
		data     string
		capacity int
		want     []byte
	}{
		{"DATA", 8, []byte{240, 16, 21, 1, 124, 129, 161, 56}},
		{"D", 5, []byte{240, 4<<2 | 31>>4, 31 << 4 & 255, 129, 115}},
		{"DA", 5, []byte{240, 16, 1<<4 | 31>>2, 31 << 6 & 255, 129}},
		{"DAT", 5, []byte{240, 16, 21, 20<<6&255 | 31, 129}},
		{" ?@^", 8, []byte{240, 32<<2 | 63>>4, 63<<4&255 | 0, 30, 124, 129, 161, 56}},
	} {
		in, runs := whole(modeEdifact, tc.data)
		if got := emitRuns(t, in, runs, tc.capacity); !bytes.Equal(got, tc.want) {
			t.Errorf("%q: %v, want %v", tc.data, got, tc.want)
		}
	}
	for _, bad := range []string{"a", "_", "\x1f"} {
		if _, ok := emit(input{data: []byte(bad)}, []run{{modeEdifact, 0, 1}}, 12); ok {
			t.Errorf("EDIFACT accepted %q", bad)
		}
	}
}

// REQ: DM-007
func TestBase256(t *testing.T) {
	// Maska (149·n) mod 255 + 1: pozycja 2 → 44, pozycja 3 → 193. Długość 1 → 45; 0xE9 = 233 → 426 − 256 = 170.
	in, runs := whole(modeBase256, "\xe9")
	if got, want := emitRuns(t, in, runs, 3), []byte{231, 45, 170}; !bytes.Equal(got, want) {
		t.Errorf("one byte: %v, want %v", got, want)
	}
	r := rand.New(rand.NewPCG(7, 8))
	high := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(128 + r.IntN(128))
		}
		return b
	}
	unmask := func(cw []byte, pos int) int { return (int(cw[pos-1]) - (149*pos%255 + 1) + 256) % 256 }
	// Długość w jednym słowie do 249, w dwóch od 250: ⌊n/250⌋ + 249 i n mod 250.
	for _, n := range []int{5, 6, 249, 251, 499, 500, 1000} {
		res := roundTrip(t, high(n), Options{})
		cw := res.codewords
		if cw[0] != 231 {
			t.Fatalf("%d bytes: first codeword %d", n, cw[0])
		}
		switch l := unmask(cw, 2); {
		case n < 250 && l != n:
			t.Errorf("%d bytes: length field %d", n, l)
		case n >= 250 && (l != n/250+249 || unmask(cw, 3) != n%250):
			t.Errorf("%d bytes: length field %d, %d", n, l, unmask(cw, 3))
		}
	}
	// Do końca symbolu: długość 0. 144×144 mieści 1556 bajtów (231, długość, dane), nie 1557.
	res := roundTrip(t, high(1556), Options{})
	if res.size.Rows != 144 || unmask(res.codewords, 2) != 0 {
		t.Errorf("1556 bytes: %d × %d, length field %d", res.size.Rows, res.size.Cols, unmask(res.codewords, 2))
	}
	if _, err := encode(high(1557), Options{}); !isTooLarge(err) {
		t.Errorf("1557 bytes: %v, want too-large", err)
	}
	// 366 bajtów wypełnia 72×72 (368 słów) do końca: długość 0; 364 bajty nie: długość w dwóch słowach.
	res = roundTrip(t, high(366), Options{})
	if res.size.Rows != 72 || unmask(res.codewords, 2) != 0 {
		t.Errorf("366 bytes: %d × %d, length field %d", res.size.Rows, res.size.Cols, unmask(res.codewords, 2))
	}
	res = roundTrip(t, high(364), Options{})
	if res.size.Rows != 72 || unmask(res.codewords, 2) != 250 || unmask(res.codewords, 3) != 114 || res.codewords[367] != 129 {
		t.Errorf("364 bytes: %d × %d, length field %d", res.size.Rows, res.size.Cols, unmask(res.codewords, 2))
	}
}

// REQ: DM-009
func TestEndOfSymbol(t *testing.T) {
	aim := []byte{91, 11}
	cat := func(parts ...[]byte) []byte { return bytes.Join(parts, nil) }
	ai0 := 1600*14 + 40*22 + 0 + 1
	for _, tc := range []struct {
		name     string
		data     string
		runs     []run
		capacity int
		want     []byte
	}{
		// 12×12 ma 5 słów danych, 14×14 ma 8, 16×16 ma 12.
		{"C40 ends with the symbol: no unlatch", "AIMAIM", []run{{modeC40, 0, 6}}, 5, cat([]byte{230}, aim, aim)},
		{"C40, one codeword left, no data: unlatch", "AIMAIMAIM", []run{{modeC40, 0, 9}}, 8, cat([]byte{230}, aim, aim, aim, []byte{254})},
		{"C40, more codewords left: unlatch", "AIMAIM", []run{{modeC40, 0, 6}}, 8, cat([]byte{230}, aim, aim, []byte{254, 129, 56})},
		{"C40, one codeword left, one character: ASCII without unlatch", "AIMAIMAIMA", []run{{modeC40, 0, 9}, {modeASCII, 9, 10}}, 8,
			cat([]byte{230}, aim, aim, aim, []byte{'A' + 1})},
		{"C40, two codewords left, one character: unlatch and ASCII", "AIMAIMA", []run{{modeC40, 0, 6}, {modeASCII, 6, 7}}, 5,
			nil}, // nie mieści się w 5: 230, dwie trójki, 254, znak to 7 słów
		{"C40, two codewords left, one character: unlatch and ASCII", "AIMAIMA", []run{{modeC40, 0, 6}, {modeASCII, 6, 7}}, 8,
			cat([]byte{230}, aim, aim, []byte{254, 'A' + 1, 129})},
		{"C40, two values left, two codewords: shift 0 as the third value", "AIMAI", []run{{modeC40, 0, 5}}, 5,
			cat([]byte{230}, aim, []byte{byte(ai0 >> 8), byte(ai0)})},
		{"Text, two values left, two codewords", "aimai", []run{{modeText, 0, 5}}, 5,
			cat([]byte{239}, aim, []byte{byte(ai0 >> 8), byte(ai0)})},
		{"C40, one codeword left, a pair of digits: ASCII without unlatch", "AIMAIMAIM38", []run{{modeC40, 0, 9}, {modeASCII, 9, 11}}, 8,
			cat([]byte{230}, aim, aim, aim, []byte{168})},
		{"X12, one codeword left, one character", "AIMAIMAIMA", []run{{modeX12, 0, 9}, {modeASCII, 9, 10}}, 8,
			cat([]byte{238}, aim, aim, aim, []byte{'A' + 1})},
		{"EDIFACT ends with the symbol: no unlatch", "@@@@", []run{{modeEdifact, 0, 4}}, 0, nil},
		{"EDIFACT, one codeword left after a quad: pad without unlatch", "@@@@", []run{{modeEdifact, 0, 4}}, 5, []byte{240, 0, 0, 0, 129}},
		{"EDIFACT, two codewords left after a quad: ASCII without unlatch", "@@@@@@@@@@@@_^", []run{{modeEdifact, 0, 12}, {modeASCII, 12, 14}}, 12,
			[]byte{240, 0, 0, 0, 0, 0, 0, 0, 0, 0, '_' + 1, '^' + 1}},
		{"EDIFACT, one codeword left after a quad, two characters", "@@@@@@@@_^", []run{{modeEdifact, 0, 8}, {modeASCII, 8, 10}}, 8, nil},
		{"EDIFACT, three codewords left after a quad: unlatch", "@@@@", []run{{modeEdifact, 0, 4}}, 8, []byte{240, 0, 0, 0, 124, 129, 161, 56}},
		{"EDIFACT fills the symbol", "@@@@@@@@@@@@", []run{{modeASCII, 0, 1}, {modeEdifact, 1, 9}, {modeASCII, 9, 12}}, 0, nil},
	} {
		in := input{data: []byte(tc.data)}
		if tc.want == nil {
			if tc.capacity != 0 {
				if cw, ok := emit(in, tc.runs, tc.capacity); ok {
					t.Errorf("%s: %q fits %d codewords as %v", tc.name, tc.data, tc.capacity, cw)
				}
			} else {
				emitRuns(t, in, tc.runs, 0)
			}
			continue
		}
		if cw, ok := emit(in, tc.runs, tc.capacity); !ok || !bytes.Equal(cw, tc.want) {
			t.Errorf("%s: %q gives %v (%v), want %v", tc.name, tc.data, cw, ok, tc.want)
		} else if got, err := verify.DataMatrixCodewords(cw); err != nil || !bytes.Equal(got.Data, in.data) {
			t.Errorf("%s: decoded %q, %v", tc.name, got.Data, err)
		}
	}
	// Niedozwolone zakończenia: jedna wartość C40 bez pary, dwie wartości przy innej liczbie wolnych słów,
	// niepełna czwórka EDIFACT, gdy do końca symbolu zostały mniej niż trzy słowa.
	for _, tc := range []struct {
		data     string
		runs     []run
		capacity int
	}{
		{"AIMA", []run{{modeC40, 0, 4}}, 5},
		{"AIMAI", []run{{modeC40, 0, 5}}, 8},
		{"AIMAI", []run{{modeX12, 0, 5}}, 5},
		{"@@@@@", []run{{modeEdifact, 0, 5}}, 5},
		{"12@", []run{{modeASCII, 0, 2}, {modeEdifact, 2, 3}}, 3},
	} {
		if cw, ok := emit(input{data: []byte(tc.data)}, tc.runs, tc.capacity); ok {
			t.Errorf("%q as %v fits %d codewords: %v", tc.data, tc.runs, tc.capacity, cw)
		}
	}
	// Koder korzysta z tych reguł: dane, które bez nich wymagałyby większego symbolu.
	for _, tc := range []struct {
		data string
		rows int
	}{
		{"AIMAIM", 12}, {"AIMAI", 12}, {"AIMAIMAIMAIMAIMAIMAIMAIM", 18}, {"@@@@@@@@@@@@_^", 16}, {"Wikipedia", 14}, {"HXNQCGS6QK33WFX38", 16},
	} {
		if r := roundTrip(t, []byte(tc.data), Options{}); r.size.Rows != tc.rows {
			t.Errorf("%q: %d × %d (runs %v), want %d × %d", tc.data, r.size.Rows, r.size.Cols, r.runs, tc.rows, tc.rows)
		}
	}
}

// bruteForce zwraca indeks najmniejszego rozmiaru z list, w którym dane da się zapisać przy którymkolwiek
// przypisaniu kodowań do znaków (sąsiednie znaki w tym samym kodowaniu tworzą jeden ciąg); −1, gdy w żadnym.
func bruteForce(t *testing.T, in input, list []int) int {
	n := len(in.data)
	best := -1
	modes := make([]int, n)
	var try func(i int)
	try = func(i int) {
		if i < n {
			for m := modeASCII; m <= modeBase256; m++ {
				modes[i] = m
				try(i + 1)
			}
			return
		}
		var runs []run
		for k := 0; k < n; k++ {
			if k > 0 && modes[k] == modes[k-1] {
				runs[len(runs)-1].end = k + 1
			} else {
				runs = append(runs, run{modes[k], k, k + 1})
			}
		}
		for at, idx := range list {
			if best >= 0 && at >= best {
				return
			}
			cw, ok := emit(in, runs, dmtab.Sizes[idx].Data)
			if !ok {
				continue
			}
			got, err := verify.DataMatrixCodewords(cw)
			if err != nil || !bytes.Equal(got.Data, in.data) {
				t.Fatalf("runs %v of %q: codewords %v decode to %q, %v", runs, in.data, cw, got.Data, err)
			}
			best = at
			return
		}
	}
	try(0)
	return best
}

// REQ: DM-010
func TestEncodationIsMinimal(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 10))
	alphabets := []string{"0123456789", "ABZ", "abz", " ", "*>\r", "!_", "\x1d", "\x80\xe9\xff", "^@", "{"}
	n := 400
	if testing.Short() {
		n = 60
	}
	for k := 0; k < n; k++ {
		data := make([]byte, 1+r.IntN(6))
		// Dane z jednego albo dwóch alfabetów, żeby kodowania inne niż ASCII miały szansę się opłacić.
		a, b := alphabets[r.IntN(len(alphabets))], alphabets[r.IntN(len(alphabets))]
		for i := range data {
			set := a
			if r.IntN(3) == 0 {
				set = b
			}
			data[i] = set[r.IntN(len(set))]
		}
		opt := Options{Shape: Shape(k % 3), GS1: k%5 == 0}
		list, _ := candidates(opt)
		want := bruteForce(t, input{data, opt.GS1}, list)
		res, err := encode(data, opt)
		if want < 0 {
			if !isTooLarge(err) {
				t.Fatalf("%q %+v: exhaustive search finds no symbol, encoder returns %v", data, opt, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%q %+v: %v", data, opt, err)
		}
		if ws := dmtab.Sizes[list[want]]; res.size != ws {
			t.Errorf("%q %+v: encoder uses %d × %d (runs %v), exhaustive search finds %d × %d",
				data, opt, res.size.Rows, res.size.Cols, res.runs, ws.Rows, ws.Cols)
		}
	}
}

// REQ: DM-011
func TestSmallestSize(t *testing.T) {
	digits := func(n int) []byte { return bytes.Repeat([]byte("7"), n) }
	for _, tc := range []struct {
		data       []byte
		opt        Options
		rows, cols int
	}{
		{digits(6), Options{}, 10, 10},
		{digits(7), Options{}, 12, 12},
		{digits(10), Options{}, 12, 12},
		{digits(10), Options{Shape: ShapeRectangle}, 8, 18},
		{digits(10), Options{Shape: ShapeAny}, 12, 12},
		{digits(11), Options{Shape: ShapeAny}, 14, 14},
		{digits(20), Options{Shape: ShapeAny}, 16, 16},
		{digits(32), Options{Shape: ShapeAny}, 12, 26},
		{digits(20), Options{Shape: ShapeRectangle}, 8, 32},
		{digits(20), Options{}, 16, 16},
		{digits(98), Options{Shape: ShapeRectangle}, 16, 48},
		{digits(3116), Options{}, 144, 144},
		{digits(2), Options{Rows: 16, Columns: 36}, 16, 36},
		{digits(2), Options{Rows: 88, Columns: 88, Shape: ShapeRectangle}, 88, 88},
	} {
		r := roundTrip(t, tc.data, tc.opt)
		if r.size.Rows != tc.rows || r.size.Cols != tc.cols {
			t.Errorf("%d digits, %+v: %d × %d, want %d × %d", len(tc.data), tc.opt, r.size.Rows, r.size.Cols, tc.rows, tc.cols)
		}
	}
	for _, tc := range []struct {
		data []byte
		opt  Options
	}{
		{digits(3117), Options{}},
		{digits(3118), Options{}},
		{digits(99), Options{Shape: ShapeRectangle}},
		{digits(7), Options{Rows: 10, Columns: 10}},
		{make([]byte, 5000), Options{Shape: ShapeAny}},
	} {
		sym, err := Encode(tc.data, tc.opt)
		if !isTooLarge(err) || sym != nil {
			t.Errorf("%d bytes, %+v: error %v, want too-large", len(tc.data), tc.opt, err)
		}
	}
}

// REQ: DM-012
func TestEverySize(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 12))
	for _, s := range dmtab.Sizes {
		// Dane wypełniające symbol do końca i dane krótsze: mieszanka wszystkich kodowań.
		for _, fill := range []int{s.Data, s.Data - 1, s.Data / 2} {
			data := make([]byte, 0, fill)
			for len(data) < fill-2 {
				data = append(data, byte(r.IntN(256)))
				if r.IntN(4) > 0 {
					data[len(data)-1] = "0123456789ABCDEFxyz *>"[r.IntN(22)]
				}
			}
			res := roundTrip(t, data, Options{Rows: s.Rows, Columns: s.Cols})
			if len(res.codewords) != s.Data {
				t.Fatalf("%d × %d: %d data codewords", s.Rows, s.Cols, len(res.codewords))
			}
		}
	}
	// Podział na bloki w 144×144: 1558 słów danych na 10 bloków, osiem po 156 i dwa po 155; słowo korekcji j
	// należy do bloku j mod 10.
	s := dmtab.Sizes[dmtab.Squares-1]
	_, enc := layoutOf(dmtab.Squares - 1)
	data := make([]byte, s.Data)
	for i := range data {
		data[i] = byte(r.IntN(256))
	}
	words := interleave(s, enc, data)
	for b := 0; b < s.Blocks; b++ {
		var block, check []byte
		for i := b; i < s.Data; i += s.Blocks {
			block = append(block, words[i])
		}
		for i := s.Data + b; i < len(words); i += s.Blocks {
			check = append(check, words[i])
		}
		wantLen := 156
		if b >= 8 {
			wantLen = 155
		}
		if len(block) != wantLen || len(check) != 62 || !bytes.Equal(enc.Check(block), check) {
			t.Errorf("144 × 144 block %d: %d data and %d check codewords, check matches: %v", b, len(block), len(check), bytes.Equal(enc.Check(block), check))
		}
	}
}

// REQ: DM-013
func TestGS1(t *testing.T) {
	// (01)09506000134352(17)261231(10)AB-12 z GS1 General Specifications: same cyfry parami po FNC1.
	data := []byte("010950600013435217261231" + "10AB-12")
	r := roundTrip(t, data, Options{GS1: true})
	want := []byte{232, 131, 139, 180, 190, 130, 143, 173, 182, 147, 156, 142, 161, 140, 'A' + 1, 'B' + 1, '-' + 1, 142}
	if !bytes.HasPrefix(r.codewords, want) {
		t.Errorf("GS1: %v, want prefix %v", r.codewords, want)
	}
	// Separator GS po elemencie zmiennej długości: FNC1 (232) w ASCII.
	r = roundTrip(t, []byte("10A\x1d21B"), Options{GS1: true})
	if want := []byte{232, 140, 'A' + 1, 232, 151, 'B' + 1}; !bytes.HasPrefix(r.codewords, want) {
		t.Errorf("GS1 separator: %v, want prefix %v", r.codewords, want)
	}
	// W C40 separator to przesunięcie 2 i wartość 27.
	in := input{data: []byte("AB\x1dCDEF"), gs1: true}
	cw := emitRuns(t, in, []run{{modeC40, 0, 7}}, 0)
	if cw[0] != 232 || cw[1] != 230 {
		t.Errorf("GS1 in C40: %v", cw)
	}
	got, err := verify.DataMatrixCodewords(cw)
	if err != nil || !got.GS1 || !bytes.Equal(got.Data, in.data) {
		t.Errorf("GS1 in C40: decoded %q, %v", got.Data, err)
	}
	// Bez GS1 znak GS jest zwykłym znakiem sterującym.
	r = roundTrip(t, []byte("A\x1dB"), Options{})
	if want := []byte{'A' + 1, 0x1D + 1, 'B' + 1}; !bytes.Equal(r.codewords, want) {
		t.Errorf("GS without GS1: %v, want %v", r.codewords, want)
	}
	// Dane binarne z separatorem: Base 256 nie może objąć FNC1.
	roundTrip(t, []byte("\xff\xfe\xfd\xfc\xfb\x1d\xff\xfe\xfd\xfc\xfb"), Options{GS1: true})
	roundTrip(t, nil, Options{GS1: true})
}

// REQ: DM-014
func TestOptionErrors(t *testing.T) {
	for _, opt := range []Options{
		{Shape: -1}, {Shape: 3}, {Rows: 10}, {Columns: 10}, {Rows: 11, Columns: 11}, {Rows: 18, Columns: 8},
		{Rows: 26, Columns: 40}, {Rows: -10, Columns: -10},
	} {
		sym, err := Encode([]byte("1"), opt)
		var e *barcode.Error
		if !errors.As(err, &e) || e.Code != barcode.InvalidOption || sym != nil {
			t.Errorf("%+v: error %v, want invalid-option", opt, err)
		}
	}
}

// REQ: DM-015
func TestRoundTripSamples(t *testing.T) {
	n := 1800
	if testing.Short() {
		n = 180
	}
	sizes := map[dmtab.Size]bool{}
	modes := map[int]bool{}
	for i := 0; i < n; i++ {
		s := gen.One(gen.DataMatrix, 3, i)
		opt := Options{GS1: s.GS1}
		if s.Rect {
			opt.Shape = ShapeRectangle
		} else if i%2 == 1 {
			opt.Shape = ShapeAny
		}
		if _, err := encode(s.Data, opt); isTooLarge(err) {
			continue
		}
		r := roundTrip(t, s.Data, opt)
		sizes[r.size] = true
		for _, run := range r.runs {
			modes[run.mode] = true
		}
	}
	if !testing.Short() && (len(sizes) != len(dmtab.Sizes) || len(modes) != 6) {
		t.Errorf("samples cover %d sizes and %d encodations, want %d and 6", len(sizes), len(modes), len(dmtab.Sizes))
	}
}

// REQ: DET-001
func TestDeterministic(t *testing.T) {
	for i := 0; i < 40; i++ {
		s := gen.One(gen.DataMatrix, 5, i)
		a, errA := Encode(s.Data, Options{GS1: s.GS1})
		b, errB := Encode(s.Data, Options{GS1: s.GS1})
		if errA != nil || errB != nil {
			if !isTooLarge(errA) || !isTooLarge(errB) {
				t.Fatalf("sample %d: %v, %v", i, errA, errB)
			}
			continue
		}
		if !bytes.Equal(render.SVG(a, render.Options{}), render.SVG(b, render.Options{})) {
			t.Fatalf("sample %d: two encodings differ", i)
		}
	}
}

// BenchmarkEncode mierzy K7: etykieta GS1 (GTIN, data ważności, partia, numer seryjny) zakodowana i zapisana
// jako SVG.
func BenchmarkEncode(b *testing.B) {
	data := []byte("010950600013435217261231" + "10AB-12345\x1d" + "21SN0000123456")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sym, err := Encode(data, Options{GS1: true})
		if err != nil {
			b.Fatal(err)
		}
		render.SVG(sym, render.Options{})
	}
}
