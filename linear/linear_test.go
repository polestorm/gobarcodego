package linear

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/internal/verify"
	"github.com/polestorm/gobarcodego/render"
)

func hasCode(err error, code barcode.Code) bool { return errors.Is(err, &barcode.Error{Code: code}) }

// rowString zwraca pierwszy wiersz kresek jako napis zer i jedynek.
func rowString(sym *barcode.Symbol, y int) string {
	b := make([]byte, sym.Width)
	for x := range b {
		b[x] = '0'
		if sym.Dark(x, y) {
			b[x] = '1'
		}
	}
	return string(b)
}

// REQ: LIN-001
func TestCode128Table(t *testing.T) {
	seen := map[string]bool{}
	for v, p := range code128 {
		want, elements := 11, 6
		if v == c128Stop {
			want, elements = 13, 7
		}
		sum, barSum := 0, 0
		for i, w := range p {
			if w < '1' || w > '4' {
				t.Errorf("value %d: element width %c", v, w)
			}
			sum += int(w - '0')
			if i%2 == 0 {
				barSum += int(w - '0')
			}
		}
		if len(p) != elements || sum != want || v != c128Stop && barSum%2 != 0 {
			t.Errorf("value %d: pattern %s has %d elements, %d modules, %d bar modules", v, p, len(p), sum, barSum)
		}
		if seen[p] {
			t.Errorf("value %d: pattern %s repeats", v, p)
		}
		seen[p] = true
	}
}

func code128Decoded(t *testing.T, data []byte, gs1 bool) *verify.LinearResult {
	t.Helper()
	encode := Code128
	if gs1 {
		encode = GS1128
	}
	sym, err := encode(data, Options{})
	if err != nil {
		t.Fatalf("%q: %v", data, err)
	}
	got, err := verify.Code128(sym)
	if err != nil {
		t.Fatalf("%q: %v", data, err)
	}
	if !bytes.Equal(got.Data, data) || got.GS1 != gs1 {
		t.Fatalf("decoded %q (GS1 %v), want %q; values %v", got.Data, got.GS1, data, got.Values)
	}
	if sym.Width != 11*len(got.Values)+13 || sym.QuietLeft != 10 || sym.QuietRight != 10 {
		t.Fatalf("%q: width %d for %d characters, quiet zone %d and %d", data, sym.Width, len(got.Values), sym.QuietLeft, sym.QuietRight)
	}
	return got
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// REQ: LIN-002
func TestCode128Vector(t *testing.T) {
	// https://en.wikipedia.org/wiki/Code_128: „PJJ123C” w zestawie A, znak kontrolny 54.
	got := code128Decoded(t, []byte("PJJ123C"), false)
	if want := []int{103, 48, 42, 42, 17, 18, 19, 35, 54}; !equalInts(got.Values, want) {
		t.Errorf("PJJ123C: %v, want %v", got.Values, want)
	}
	sym, _ := Code128([]byte("PJJ123C"), Options{Height: 1})
	// Start A 211412, P (48) 313121, …, stop 2331112.
	if row := rowString(sym, 0); !strings.HasPrefix(row, "11010000100"+"11101110110") || !strings.HasSuffix(row, "1100011101011") {
		t.Errorf("PJJ123C: modules %s", row)
	}
}

// bruteForce128 zwraca najmniejszą liczbę znaków po starcie potrzebną do zapisania data[i:] w zestawie set.
func bruteForce128(data []byte, gs1 bool, i, set int) int {
	if i == len(data) {
		return 0
	}
	best := 1 << 20
	try := func(n int) {
		if n < best {
			best = n
		}
	}
	c := data[i]
	isDigit := func(k int) bool { return k < len(data) && data[k] >= '0' && data[k] <= '9' }
	switch {
	case gs1 && c == gs:
		try(1 + bruteForce128(data, gs1, i+1, set))
	case set == setC:
		if isDigit(i) && isDigit(i+1) {
			try(1 + bruteForce128(data, gs1, i+2, set))
		}
	case set == setA && c < 96, set == setB && c >= 32:
		try(1 + bruteForce128(data, gs1, i+1, set))
	default:
		try(2 + bruteForce128(data, gs1, i+1, set))
	}
	for other := setA; other <= setC; other++ {
		// Zmiana zestawu ma sens tylko przed znakiem zapisanym w nowym zestawie.
		if other == set {
			continue
		}
		switch {
		case gs1 && c == gs:
		case other == setC && isDigit(i) && isDigit(i+1):
			try(2 + bruteForce128(data, gs1, i+2, other))
		case other == setA && c < 96, other == setB && c >= 32:
			try(2 + bruteForce128(data, gs1, i+1, other))
		}
	}
	return best
}

// REQ: LIN-003
func TestCode128Sets(t *testing.T) {
	for _, tc := range []struct {
		data string
		want []int // wartości od startu, bez znaku kontrolnego
	}{
		{"1234", []int{105, 12, 34}},
		{"123", []int{103, 17, 18, 19}},
		{"12345", []int{105, 12, 34, 101, 21}},
		{"A1234", []int{103, 33, 99, 12, 34}},
		{"ab", []int{104, 65, 66}},
		{"A\x01", []int{103, 33, 65}},
		{"a\x01b", []int{104, 65, 98, 65, 66}},
		{"\x01a\x02", []int{103, 65, 98, 65, 66}},
		{"\x7f", []int{104, 95}},
		{"_`", []int{104, 63, 64}},
		{"123456ab", []int{105, 12, 34, 56, 100, 65, 66}},
	} {
		got := code128Decoded(t, []byte(tc.data), false)
		if !equalInts(got.Values[:len(got.Values)-1], tc.want) {
			t.Errorf("%q: %v, want %v", tc.data, got.Values[:len(got.Values)-1], tc.want)
		}
	}
	r := rand.New(rand.NewPCG(13, 14))
	sets := []string{"0123456789", "0123456789", "AB", "ab", "\x01\x1d"}
	for k := 0; k < 3000; k++ {
		data := make([]byte, 1+r.IntN(9))
		for i := range data {
			set := sets[r.IntN(len(sets))]
			data[i] = set[r.IntN(len(set))]
		}
		gs1 := k%4 == 0
		got := code128Decoded(t, data, gs1)
		want := 1 << 20
		for s := setA; s <= setC; s++ {
			want = min(want, bruteForce128(data, gs1, 0, s))
		}
		if gs1 {
			want++ // FNC1 po starcie
		}
		if n := len(got.Values) - 2; n != want {
			t.Fatalf("%q (GS1 %v): %d characters %v, exhaustive search finds %d", data, gs1, n, got.Values, want)
		}
	}
	for _, bad := range []string{"\x80", "a\xffb"} {
		if _, err := Code128([]byte(bad), Options{}); !hasCode(err, barcode.InvalidData) {
			t.Errorf("%q: %v, want invalid-data", bad, err)
		}
	}
}

// REQ: LIN-004
func TestGS1128(t *testing.T) {
	// (01)09506000134352(10)AB(21)12: Start C, FNC1, pary cyfr; separator po partii jako FNC1.
	got := code128Decoded(t, []byte("010950600013435210AB\x1d2112"), true)
	want := []int{105, 102, 1, 9, 50, 60, 0, 13, 43, 52, 10, 101, 33, 34, 99, 102, 21, 12}
	if !equalInts(got.Values[:len(got.Values)-1], want) {
		t.Errorf("GS1-128: %v, want %v", got.Values[:len(got.Values)-1], want)
	}
	// Bez GS1 znak GS jest znakiem sterującym zestawu A.
	got = code128Decoded(t, []byte("A\x1dB"), false)
	if want := []int{103, 33, 93, 34}; !equalInts(got.Values[:len(got.Values)-1], want) {
		t.Errorf("GS without GS1: %v, want %v", got.Values, want)
	}
	sym, _ := GS1128([]byte("010950600013435210AB\x1d2112"), Options{})
	if sym.Text != "(01)09506000134352(10)AB(21)12" {
		t.Errorf("GS1-128 text %q", sym.Text)
	}
	if sym, err := GS1128([]byte("99\x1d"), Options{}); err != nil || sym.Text != "" {
		t.Errorf("invalid element string: text %q, error %v", sym.Text, err)
	}
}

// REQ: LIN-005 LIN-006 LIN-007
func TestEAN(t *testing.T) {
	// Wzory z Wikipedii („International Article Number”): 5901234123457 ma lewą połowę LGGLLG.
	sym, err := EAN13([]byte("5901234123457"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := "101" + "0001011" + "0100111" + "0110011" + "0010011" + "0111101" + "0011101" + "01010" +
		"1100110" + "1101100" + "1000010" + "1011100" + "1001110" + "1000100" + "101"
	if got := rowString(sym, 0); got != want {
		t.Errorf("EAN-13 5901234123457:\n got %s\nwant %s", got, want)
	}
	if sym.Width != 95 || sym.Height != 69 || sym.QuietLeft != 11 || sym.QuietRight != 7 || sym.Text != "5901234123457" {
		t.Errorf("EAN-13: %d × %d, quiet %d and %d, text %q", sym.Width, sym.Height, sym.QuietLeft, sym.QuietRight, sym.Text)
	}
	sym, err = EAN8([]byte("96385074"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	want = "101" + "0001011" + "0101111" + "0111101" + "0110111" + "01010" + "1001110" + "1110010" + "1000100" + "1011100" + "101"
	if got := rowString(sym, 0); got != want {
		t.Errorf("EAN-8 96385074:\n got %s\nwant %s", got, want)
	}
	if sym.Width != 67 || sym.Height != 55 || sym.QuietLeft != 7 || sym.QuietRight != 7 {
		t.Errorf("EAN-8: %d × %d, quiet %d and %d", sym.Width, sym.Height, sym.QuietLeft, sym.QuietRight)
	}
	// UPC-A to EAN-13 z zerem na początku: te same moduły.
	upc, err := UPCA([]byte("036000291452"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	ean, _ := EAN13([]byte("0036000291452"), Options{})
	if rowString(upc, 0) != rowString(ean, 0) || upc.Width != 95 || upc.QuietLeft != 9 || upc.QuietRight != 9 || upc.Text != "036000291452" {
		t.Errorf("UPC-A differs from EAN-13 with a leading zero, or has wrong quiet zones")
	}
	// Każda pierwsza cyfra (każdy układ parzystości) wraca z dekodera.
	for first := 0; first < 10; first++ {
		data := []byte{byte('0' + first), '1', '2', '3', '4', '5', '6', '7', '8', '9', '0', '1'}
		sym, err := EAN13(data, Options{})
		if err != nil {
			t.Fatal(err)
		}
		got, err := verify.EAN(sym, 11, 7)
		if err != nil || !bytes.Equal(got.Data[:12], data) {
			t.Errorf("first digit %d: decoded %+v, %v", first, got, err)
		}
	}
}

// REQ: LIN-008
func TestCheckDigits(t *testing.T) {
	for _, tc := range []struct {
		encode func([]byte, Options) (*barcode.Symbol, error)
		body   string
		check  byte
	}{
		// Przykłady cyfr kontrolnych z Wikipedii i GS1 General Specifications.
		{EAN13, "590123412345", '7'}, {EAN13, "400638133393", '1'}, {EAN8, "7351353", '7'}, {EAN8, "9638507", '4'},
		{UPCA, "03600029145", '2'}, {ITF14, "1540014128876", '3'}, {ITF14, "0950600013435", '2'},
	} {
		sym, err := tc.encode([]byte(tc.body), Options{})
		if err != nil || sym.Text != tc.body+string(tc.check) {
			t.Errorf("%s: text %v, error %v, want check digit %c", tc.body, sym, err, tc.check)
			continue
		}
		with, err := tc.encode([]byte(sym.Text), Options{})
		if err != nil || rowString(with, with.Height/2) != rowString(sym, sym.Height/2) {
			t.Errorf("%s: with the check digit: %v", sym.Text, err)
		}
		wrong := []byte(sym.Text)
		wrong[len(wrong)-1] = '0' + (wrong[len(wrong)-1]-'0'+1)%10
		for _, bad := range [][]byte{wrong, []byte(tc.body[1:]), []byte(sym.Text + "0"), []byte("x" + tc.body[1:]), nil} {
			if s, err := tc.encode(bad, Options{}); !hasCode(err, barcode.InvalidData) || s != nil {
				t.Errorf("%q: %v, want invalid-data", bad, err)
			}
		}
	}
}

// REQ: LIN-009
func TestITF14(t *testing.T) {
	sym, err := ITF14([]byte("15400141288763"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	// Start 1010; para „15”: 1 = szeroki, wąski, wąski, wąski, szeroki (kreski), 5 = szeroki, wąski, szeroki,
	// wąski, wąski (przerwy); stop: szeroka kreska, przerwa, kreska.
	row := rowString(sym, itfBearer)
	if want := "1010" + "111000" + "10" + "1000" + "10" + "1110"; !strings.HasPrefix(row, want) || !strings.HasSuffix(row, "11101") {
		t.Errorf("ITF-14 modules %s", row)
	}
	// 4 + 7 par po (2·3 + 3·1)·2 + 5 modułów.
	if sym.Width != 4+7*18+5 || sym.Height != 32+2*itfBearer || sym.QuietLeft != 10 || sym.QuietRight != 10 {
		t.Errorf("ITF-14: %d × %d, quiet %d and %d", sym.Width, sym.Height, sym.QuietLeft, sym.QuietRight)
	}
	for y := 0; y < sym.Height; y++ {
		bearer := y < itfBearer || y >= sym.Height-itfBearer
		if full := !strings.Contains(rowString(sym, y), "0"); full != bearer {
			t.Errorf("row %d: full row %v, bearer %v", y, full, bearer)
		}
	}
	got, err := verify.ITF14(sym)
	if err != nil || string(got.Data) != "15400141288763" || got.Bearer != itfBearer {
		t.Errorf("decoded %+v, %v", got, err)
	}
	plain, err := ITF14([]byte("15400141288763"), Options{NoBearer: true, Height: 10})
	if err != nil || plain.Height != 10 || rowString(plain, 0) != row {
		t.Errorf("without bearer bars: height %d, %v", plain.Height, err)
	}
	for d := 0; d < 10; d++ {
		body := bytes.Repeat([]byte{byte('0' + d)}, 13)
		sym, err := ITF14(body, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if got, err := verify.ITF14(sym); err != nil || !bytes.Equal(got.Data[:13], body) {
			t.Errorf("digit %d: decoded %+v, %v", d, got, err)
		}
	}
}

type encodeFunc func([]byte, Options) (*barcode.Symbol, error)

var encoders = map[gen.Symbology]encodeFunc{
	gen.Code128: Code128, gen.GS1128: GS1128, gen.EAN13: EAN13, gen.EAN8: EAN8, gen.UPCA: UPCA, gen.ITF14: ITF14,
}

// decode czyta symbol własnym dekoderem i zwraca dane w postaci podanej koderowi.
func decode(sym gen.Symbology, s *barcode.Symbol) ([]byte, error) {
	var res *verify.LinearResult
	var err error
	switch sym {
	case gen.Code128, gen.GS1128:
		res, err = verify.Code128(s)
		if err == nil && res.GS1 != (sym == gen.GS1128) {
			return nil, errors.New("GS1 flag differs")
		}
	case gen.EAN13:
		res, err = verify.EAN(s, 11, 7)
	case gen.EAN8:
		res, err = verify.EAN(s, 7, 7)
	case gen.UPCA:
		res, err = verify.EAN(s, 9, 9)
		if err == nil {
			if res.Data[0] != '0' {
				return nil, errors.New("UPC-A does not start with 0 as EAN-13")
			}
			res.Data = res.Data[1:]
		}
	case gen.ITF14:
		res, err = verify.ITF14(s)
	}
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

// TestBearerRows: ramka ITF-14 i kreski to całe wiersze zapisu o wysokości równej największemu wspólnemu
// dzielnikowi grubości ramki i wysokości kresek.
//
// REQ: LIN-010
func TestBearerRows(t *testing.T) {
	data := []byte("1540014128876")
	for _, c := range []struct{ height, rowHeight, rows int }{{0, 2, 18}, {32, 2, 18}, {33, 1, 37}, {1, 1, 5}, {2, 2, 3}} {
		sym, err := ITF14(data, Options{Height: c.height})
		if err != nil {
			t.Fatal(err)
		}
		bars := max(c.height, 0)
		if bars == 0 {
			bars = 32
		}
		if sym.Height != bars+2*itfBearer || sym.RowHeight != c.rowHeight || sym.Rows() != c.rows || len(sym.Modules) != sym.Width*c.rows {
			t.Errorf("height %d: %d modules high, %d row(s) of height %d", c.height, sym.Height, sym.Rows(), sym.RowHeight)
		}
		for y := 0; y < sym.Height; y++ {
			frame := y < itfBearer || y >= sym.Height-itfBearer
			if got := strings.Count(rowString(sym, y), "1") == sym.Width; got != frame {
				t.Errorf("height %d: row %d is a full dark row: %v, want %v", c.height, y, got, frame)
			}
		}
	}
}

// REQ: LIN-010
func TestHeightAndText(t *testing.T) {
	defaults := map[gen.Symbology]int{gen.Code128: 64, gen.GS1128: 64, gen.EAN13: 69, gen.EAN8: 55, gen.UPCA: 69, gen.ITF14: 32 + 2*itfBearer}
	for sym, encode := range encoders {
		s := gen.One(sym, 7, 0)
		def, err := encode(s.Data, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if def.Height != defaults[sym] || def.QuietTop != 0 || def.QuietBottom != 0 {
			t.Errorf("%s: default height %d, want %d", sym, def.Height, defaults[sym])
		}
		low, err := encode(s.Data, Options{Height: 7, NoBearer: true})
		if err != nil || low.Height != 7 || low.Width != def.Width {
			t.Fatalf("%s: height 7 gives %v, %v", sym, low, err)
		}
		for y := 1; y < low.Height; y++ {
			if rowString(low, y) != rowString(low, 0) {
				t.Errorf("%s: row %d differs", sym, y)
			}
		}
		// Kreski są zapisane raz, a ich wysokość niesie RowHeight (ADR 0008).
		if low.RowHeight != 7 || low.Rows() != 1 || len(low.Modules) != low.Width {
			t.Errorf("%s: height 7 is stored as %d row(s) of height %d in %d modules", sym, low.Rows(), low.RowHeight, len(low.Modules))
		}
		if sym != gen.ITF14 && (def.Rows() != 1 || def.RowHeight != def.Height || len(def.Modules) != def.Width) {
			t.Errorf("%s: default symbol is stored as %d row(s) of height %d", sym, def.Rows(), def.RowHeight)
		}
		switch sym {
		case gen.GS1128:
			if def.Text != s.Elements {
				t.Errorf("%s: text %q, want %q", sym, def.Text, s.Elements)
			}
		default:
			if def.Text != string(s.Data) {
				t.Errorf("%s: text %q, want %q", sym, def.Text, s.Data)
			}
		}
	}
	sym, _ := Code128([]byte("A\x01B\x7f"), Options{})
	if sym.Text != "A B " {
		t.Errorf("control characters in text: %q", sym.Text)
	}
}

// REQ: LIN-011
func TestErrors(t *testing.T) {
	for sym, encode := range encoders {
		s := gen.One(sym, 7, 1)
		for _, h := range []int{-1, 1001} {
			if got, err := encode(s.Data, Options{Height: h}); !hasCode(err, barcode.InvalidOption) || got != nil {
				t.Errorf("%s, height %d: %v, want invalid-option", sym, h, err)
			}
		}
		if got, err := encode(nil, Options{}); !hasCode(err, barcode.InvalidData) || got != nil {
			t.Errorf("%s, no data: %v, want invalid-data", sym, err)
		}
	}
	long := bytes.Repeat([]byte("12"), 129)
	for _, encode := range []encodeFunc{Code128, GS1128} {
		if _, err := encode(long, Options{}); !hasCode(err, barcode.TooLarge) {
			t.Errorf("258 digits: %v, want too-large", err)
		}
		if _, err := encode(long[:256], Options{}); err != nil {
			t.Errorf("256 digits: %v", err)
		}
	}
}

// REQ: LIN-012
func TestRoundTripSamples(t *testing.T) {
	for sym, encode := range encoders {
		for i := 0; i < 500; i++ {
			s := gen.One(sym, 9, i)
			out, err := encode(s.Data, Options{Height: 1 + i%5})
			if err != nil {
				t.Fatalf("%s sample %d: %v", sym, i, err)
			}
			got, err := decode(sym, out)
			if err != nil || !bytes.Equal(got, s.Data) {
				t.Fatalf("%s sample %d: decoded %q, %v; want %q", sym, i, got, err, s.Data)
			}
		}
	}
}

// REQ: DET-001
func TestDeterministic(t *testing.T) {
	for sym, encode := range encoders {
		s := gen.One(sym, 11, 3)
		a, _ := encode(s.Data, Options{})
		b, _ := encode(s.Data, Options{})
		if !bytes.Equal(render.SVG(a, render.Options{}), render.SVG(b, render.Options{})) {
			t.Errorf("%s: two encodings differ", sym)
		}
	}
}

func BenchmarkCode128(b *testing.B) {
	data := []byte("010950600013435217261231" + "10AB-12345\x1d" + "21SN0000123456")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sym, err := GS1128(data, Options{})
		if err != nil {
			b.Fatal(err)
		}
		render.SVG(sym, render.Options{})
	}
}
