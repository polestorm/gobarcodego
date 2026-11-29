package pdf417

import (
	"bytes"
	"errors"
	"math/big"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/pdf417tab"
	"github.com/polestorm/gobarcodego/internal/verify"
)

func mustEncode(t *testing.T, data string, opt Options) *result {
	t.Helper()
	r, err := encode([]byte(data), opt)
	if err != nil {
		t.Fatalf("%q %+v: %v", data, opt, err)
	}
	return r
}

func mustRead(t *testing.T, sym *barcode.Symbol) *verify.PDF417Result {
	t.Helper()
	got, err := verify.PDF417(sym)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// REQ: PDF-001
func TestPatternTable(t *testing.T) {
	seen := map[uint32]bool{}
	for k, cluster := range pdf417tab.Patterns {
		for v, p := range cluster {
			if p>>16 != 1 || p&1 != 0 {
				t.Fatalf("cluster %d value %d: pattern %#x does not start with a bar and end with a space", 3*k, v, p)
			}
			// Szerokości kolejnych elementów.
			var widths []int
			run := 1
			for i := 15; i >= -1; i-- {
				if i >= 0 && p>>i&1 == p>>(i+1)&1 {
					run++
					continue
				}
				widths = append(widths, run)
				run = 1
			}
			if len(widths) != 8 {
				t.Fatalf("cluster %d value %d: %d elements", 3*k, v, len(widths))
			}
			for _, w := range widths {
				if w > 6 {
					t.Fatalf("cluster %d value %d: element of %d modules", 3*k, v, w)
				}
			}
			if got := (widths[0] - widths[2] + widths[4] - widths[6] + 9) % 9; got != 3*k {
				t.Fatalf("cluster %d value %d: widths %v give cluster %d", 3*k, v, widths, got)
			}
			if seen[p] {
				t.Fatalf("pattern %#x repeats", p)
			}
			seen[p] = true
		}
	}
	if len(seen) != 3*929 {
		t.Fatalf("%d patterns", len(seen))
	}
}

// REQ: PDF-002 PDF-003 PDF-004
func TestSymbolStructure(t *testing.T) {
	// „PDF417”: trzy wielkie litery (P, D, F), przejście do podtrybu mieszanego i trzy cyfry: 7 wartości
	// i jedna zmiana podtrybu jako wypełnienie, razem 4 słowa.
	want := []int{5, 15*30 + 3, 5*30 + 28, 4*30 + 1, 7*30 + 28}
	r := mustEncode(t, "PDF417", Options{Columns: 3, Level: Level1})
	sym := r.symbol
	if r.cols != 3 || r.rows != 3 || r.level != 1 {
		t.Fatalf("%d rows × %d columns, level %d", r.rows, r.cols, r.level)
	}
	if sym.Width != 17*3+69 || sym.Height != 3*3 || sym.QuietLeft != 2 || sym.QuietRight != 2 || sym.QuietTop != 2 || sym.QuietBottom != 2 {
		t.Fatalf("symbol %d × %d, quiet %d %d %d %d", sym.Width, sym.Height, sym.QuietLeft, sym.QuietRight, sym.QuietTop, sym.QuietBottom)
	}
	if r.rows != 3 || !equalInts(r.codewords[:5], want) {
		t.Fatalf("rows %d, codewords %v, want data %v", r.rows, r.codewords, want)
	}
	if len(r.codewords) != 9 {
		t.Fatalf("%d codewords, want 9", len(r.codewords))
	}
	// Wypełnienie: 4 kolumny × 3 wiersze = 12 słów, 4 korekcji, 5 danych, 3 słowa wypełnienia 900.
	r = mustEncode(t, "PDF417", Options{Columns: 4, Level: Level1})
	if got := r.codewords[:8]; !equalInts(got, []int{8, want[1], want[2], want[3], want[4], 900, 900, 900}) {
		t.Fatalf("codewords %v", got)
	}
	// Wskaźniki wierszy: 7 wierszy, 4 kolumny, poziom 2.
	for row, want := range [][2]int{{2, 3}, {6, 2}, {3, 6}, {32, 33}, {36, 32}, {33, 36}, {62, 63}} {
		if l, rt := indicators(row, 7, 4, 2); l != want[0] || rt != want[1] {
			t.Errorf("row %d: indicators %d, %d, want %v", row, l, rt, want)
		}
	}
	// Każdy wiersz: start, słowa z klastra wiersza, stop; sprawdza to dekoder.
	tall := mustEncode(t, strings.Repeat("row ", 40), Options{RowHeight: 5}).symbol
	got := mustRead(t, tall)
	// Wiersz jest zapisany raz, a jego wysokość niesie RowHeight symbolu (ADR 0008).
	if tall.RowHeight != 5 || tall.Rows() != got.Rows || tall.Height != 5*got.Rows || len(tall.Modules) != tall.Width*got.Rows {
		t.Errorf("symbol %d modules high is stored as %d row(s) of height %d", tall.Height, tall.Rows(), tall.RowHeight)
	}
	if got.RowHeight != 5 || string(got.Data) != strings.Repeat("row ", 40) {
		t.Fatalf("row height %d, data %q", got.RowHeight, got.Data)
	}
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

// REQ: PDF-005
func TestErrorCorrection(t *testing.T) {
	for level := 0; level <= 8; level++ {
		words := []int{5, 453, 178, 121, 239}
		all := appendCheck(append([]int(nil), words...), level)
		if len(all) != 5+2<<level {
			t.Fatalf("level %d: %d codewords", level, len(all))
		}
		root := 1
		for j := 1; j <= 2<<level; j++ {
			root = root * 3 % 929
			s := 0
			for _, w := range all {
				s = (s*root + w) % 929
			}
			if s != 0 {
				t.Fatalf("level %d: value at 3^%d is %d", level, j, s)
			}
		}
	}
	// Publiczny przykład (Wikipedia, „PDF417”, opis korekcji): słowa 5, 453, 178, 121, 239 na poziomie 1
	// dają słowa korekcji 452, 327, 657, 619.
	if got := appendCheck([]int{5, 453, 178, 121, 239}, 1)[5:]; !equalInts(got, []int{452, 327, 657, 619}) {
		t.Errorf("check codewords %v", got)
	}
}

// REQ: PDF-006
func TestTextCompaction(t *testing.T) {
	cases := []struct {
		in   string
		want []int
	}{
		{"AB", []int{0*30 + 1}},
		{"abc", []int{27*30 + 0, 1*30 + 2}},                         // ll a | b c
		{"A1", []int{0*30 + 28, 1*30 + 28}},                         // A ml | 1 al
		{"A;B", []int{0*30 + 29, 0*30 + 1}},                         // A ps | ; B
		{"aB", []int{27*30 + 0, 27*30 + 1}},                         // ll a | as B
		{"a;;;", []int{27*30 + 0, 28*30 + 25, 0*30 + 0, 0*30 + 29}}, // ll a | ml pl | ; ; | ; al
	}
	for _, c := range cases {
		if got := plan([]byte(c.in)); !equalInts(got, c.want) {
			t.Errorf("%q: codewords %v, want %v", c.in, got, c.want)
		}
	}
	// Każdy znak każdego podtrybu wraca z symbolu.
	all := "ABCDEFGHIJKLMNOPQRSTUVWXYZ abcdefghijklmnopqrstuvwxyz 0123456789&\r\t,:#-.$/+%*=^ ;<>@[\\]_`~!\r\t,:\n-.$/\"|*()?{}'"
	if got := mustRead(t, mustEncode(t, all, Options{}).symbol); string(got.Data) != all {
		t.Errorf("read %q", got.Data)
	}
}

// REQ: PDF-007
func TestByteCompaction(t *testing.T) {
	six := []byte{0x80, 0x81, 0x82, 0x83, 0x84, 0x85}
	// 0x808182838485 w systemie o podstawie 900, policzone osobno.
	v := new(big.Int).SetBytes(six)
	group := make([]int, 5)
	for i := 4; i >= 0; i-- {
		m := new(big.Int)
		v.DivMod(v, big.NewInt(900), m)
		group[i] = int(m.Int64())
	}
	if got := plan(six); !equalInts(got, append([]int{924}, group...)) {
		t.Errorf("six bytes: %v", got)
	}
	if got := plan(append(six[:6:6], 0xFF)); !equalInts(got, append(append([]int{901}, group...), 255)) {
		t.Errorf("seven bytes: %v", got)
	}
	if got := plan([]byte{0x80, 0x81, 0x82, 0x83, 0x84}); !equalInts(got, []int{901, 0x80, 0x81, 0x82, 0x83, 0x84}) {
		t.Errorf("five bytes: %v", got)
	}
	// Jeden bajt wśród tekstu: słowo 913.
	if got := plan([]byte("AB\xE9CD")); !equalInts(got, []int{1, 913, 0xE9, 2*30 + 3}) {
		t.Errorf("byte shift: %v", got)
	}
	for n := 1; n <= 40; n++ {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(0x80 + i*37%128)
		}
		r, err := encode(data, Options{ECI: ECINone})
		if err != nil {
			t.Fatal(err)
		}
		if got := mustRead(t, r.symbol); !bytes.Equal(got.Data, data) || got.DataCodewords != 2+n-n/6 {
			t.Errorf("%d bytes: read %x in %d codewords", n, got.Data, got.DataCodewords)
		}
	}
}

// REQ: PDF-008
func TestNumericCompaction(t *testing.T) {
	// Publiczny przykład (Wikipedia, „PDF417”): 000213298174000 → 1, 624, 434, 632, 282, 200.
	if got := appendNumeric(nil, []byte("000213298174000")); !equalInts(got, []int{1, 624, 434, 632, 282, 200}) {
		t.Errorf("codewords %v", got)
	}
	if got := plan([]byte(strings.Repeat("5", 44))); len(got) != 16 || got[0] != 902 {
		t.Errorf("44 digits: %v", got)
	}
	for _, n := range []int{13, 14, 43, 44, 45, 88, 89, 200} {
		digits := strings.Repeat("9876543210", 20)[:n]
		r := mustEncode(t, digits, Options{})
		want := 2 + 15*(n/44)
		if n%44 > 0 {
			want += n%44/3 + 1
		}
		if got := mustRead(t, r.symbol); string(got.Data) != digits || got.DataCodewords != want {
			t.Errorf("%d digits: read %q in %d codewords, want %d", n, got.Data, got.DataCodewords, want)
		}
	}
}

// bruteCost zwraca najmniejszą liczbę połówek słowa potrzebną do zapisania data, pełnym przeglądem: osobny
// zapis reguł, bez tablic kodera.
func bruteCost(data []byte) int {
	const inf = 1 << 20
	sets := [4]string{"ABCDEFGHIJKLMNOPQRSTUVWXYZ ", "abcdefghijklmnopqrstuvwxyz ", "0123456789&\r\t,:#-.$/+%*=^ ", ";<>@[\\]_`~!\r\t,:\n-.$/\"|*()?{}'"}
	// text(i, sub, vals): najmniejszy koszt reszty od pozycji i w trybie tekstowym, gdy zapisano vals wartości.
	var text func(i, sub, vals int) int
	var other func(i int) int
	memoOther := map[int]int{}
	other = func(i int) (cost int) { // na granicy słowa: wybór trybu dla reszty danych
		if i == len(data) {
			return 0
		}
		if c, ok := memoOther[i]; ok {
			return c
		}
		defer func() { memoOther[i] = cost }()
		best := inf
		for j := i + 1; j <= len(data); j++ { // bajty i .. j−1
			n := j - i
			c := 2 * (1 + n - n/6)
			if j < len(data) {
				c += 2 + min(text(j, 0, 0)-0, inf) // 900 i tekst
				c = min(c, 2*(1+n-n/6)+other(j))
			}
			best = min(best, c)
		}
		for j := i + 1; j <= len(data) && data[j-1] >= '0' && data[j-1] <= '9'; j++ { // cyfry i .. j−1
			n := j - i
			c := 2 * (1 + 15*(n/44))
			if n%44 > 0 {
				c += 2 * (n%44/3 + 1)
			}
			if j < len(data) {
				c += min(2+text(j, 0, 0), other(j))
			}
			best = min(best, c)
		}
		return best
	}
	// reach(sub) to podtryby osiągalne najwyżej trzema pojedynczymi wartościami zmiany podtrybu, z kosztem.
	single := [4][]int{{1, 2}, {2}, {0, 1, 3}, {0}}
	// afterPunct: ostatnią wartością było przejście z interpunkcji do wielkich liter (29); po nim, na granicy
	// słowa, koder nie używa słowa 913 (PDF-014).
	type hop struct {
		sub, cost  int
		afterPunct bool
	}
	reach := func(sub int) []hop {
		list := []hop{{sub, 0, false}}
		for from := 0; from < len(list); from++ {
			if list[from].cost == 3 {
				continue
			}
			for _, to := range single[list[from].sub] {
				list = append(list, hop{to, list[from].cost + 1, list[from].sub == 3 && to == 0})
			}
		}
		return list
	}
	// Koszt reszty zależy od liczby zapisanych wartości tylko przez jej parzystość, więc wyniki zapamiętujemy.
	memoText := map[[3]int]int{}
	text = func(i, sub, vals int) int {
		key := [3]int{i, sub, vals % 2}
		if c, ok := memoText[key]; ok {
			return vals + c
		}
		best := inf
		for _, h := range reach(sub) {
			v := vals%2 + h.cost
			if i == len(data) {
				if v%2 == 0 {
					best = min(best, v)
				}
				continue
			}
			ch := string(data[i : i+1])
			if strings.Contains(sets[h.sub], ch) {
				best = min(best, text(i+1, h.sub, v+1))
			}
			if h.sub != 3 && strings.Contains(sets[3], ch) || h.sub == 1 && strings.Contains(sets[0], ch) {
				best = min(best, text(i+1, h.sub, v+2)) // przełączenie na jeden znak
			}
			if v%2 == 0 {
				if !h.afterPunct {
					best = min(best, v+4+text(i+1, h.sub, 0)) // 913 i bajt
				}
				best = min(best, v+other(i))
			}
		}
		memoText[key] = best - vals%2
		return vals - vals%2 + best
	}
	return text(0, 0, 0)
}

// REQ: PDF-009
func TestMinimalCodewords(t *testing.T) {
	alphabet := []byte("Ab1;\xE9 ")
	check := func(data []byte) {
		got, want := 2*len(plan(data)), bruteCost(data)
		if got != want {
			t.Fatalf("%q: %d half codewords, exhaustive search finds %d (%v)", data, got, want, plan(data))
		}
	}
	// Wszystkie ciągi do długości 5 nad małym alfabetem z każdej klasy znaków.
	var walk func(prefix []byte, depth int)
	walk = func(prefix []byte, depth int) {
		if len(prefix) > 0 {
			check(prefix)
		}
		if depth == 0 {
			return
		}
		for _, c := range alphabet {
			walk(append(prefix[:len(prefix):len(prefix)], c), depth-1)
		}
	}
	walk(nil, 5)
	// Losowe dłuższe ciągi z długimi seriami cyfr i bajtów.
	rng := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 300; i++ {
		var data []byte
		for len(data) < 9 {
			run := 1 + rng.IntN(7)
			c := alphabet[rng.IntN(len(alphabet))]
			for j := 0; j < run && len(data) < 9; j++ {
				if c == '1' {
					data = append(data, byte('0'+rng.IntN(10)))
				} else {
					data = append(data, c)
				}
			}
		}
		check(data)
	}
}

// REQ: PDF-010
func TestLevelAndSize(t *testing.T) {
	for _, c := range []struct {
		n     int // liczba cyfr danych
		level int
	}{{10, 2}, {100, 2}, {120, 3}, {460, 3}, {480, 4}, {930, 4}, {960, 5}, {2500, 5}, {2560, 4}, {2640, 3}} {
		r := mustEncode(t, strings.Repeat("7", c.n), Options{})
		if r.level != c.level {
			t.Errorf("%d digits: level %d, want %d", c.n, r.level, c.level)
		}
		if r.rows < 3 || r.rows > 90 || r.cols < 1 || r.cols > 30 || r.rows*r.cols > 928 || len(r.codewords) != r.rows*r.cols {
			t.Errorf("%d digits: %d rows × %d columns, %d codewords", c.n, r.rows, r.cols, len(r.codewords))
		}
	}
	// Automatyczny wybór kolumn: szerokość bliska trzykrotności wysokości.
	for _, n := range []int{5, 50, 300, 1200} {
		r := mustEncode(t, strings.Repeat("x", n), Options{})
		w, h := r.symbol.Width, r.symbol.Height
		if r.rows > 3 && r.cols < 30 && (w > 5*h || w < 2*h) {
			t.Errorf("%d characters: %d × %d modules", n, w, h)
		}
	}
	r := mustEncode(t, "forced", Options{Rows: 10, Columns: 5, Level: Level3})
	if r.rows != 10 || r.cols != 5 || r.level != 3 || r.codewords[0] != 50-16 {
		t.Errorf("forced size: %d × %d, level %d, length %d", r.rows, r.cols, r.level, r.codewords[0])
	}
	if r := mustEncode(t, "rows only", Options{Rows: 4}); r.rows != 4 {
		t.Errorf("rows %d", r.rows)
	}
	if r := mustEncode(t, "columns only", Options{Columns: 7}); r.cols != 7 || r.rows != 3 {
		t.Errorf("%d × %d", r.rows, r.cols)
	}
}

// REQ: PDF-011
func TestECI(t *testing.T) {
	for _, c := range []struct {
		data string
		eci  ECI
		want []int // słowa po długości
		read int
	}{
		{"Zażółć", ECIAuto, []int{927, 26}, 26},
		{"ASCII", ECIAuto, []int{0*30 + 18}, -1},
		{"Zażółć", ECINone, []int{27*30 + 27, 25*30 + 0}, -1}, // ll as | Z a
		{"\xFF\xFE", ECIAuto, []int{901, 255, 254}, -1},
		{"A", 4, []int{927, 4}, 4},
		{"A", 900, []int{926, 0, 0}, 900},
		{"A", 810899, []int{926, 899, 899}, 810899},
		{"A", 810900, []int{925, 0}, 810900},
		{"A", 811799, []int{925, 899}, 811799},
	} {
		r := mustEncode(t, c.data, Options{ECI: c.eci})
		if !equalInts(r.codewords[1:1+len(c.want)], c.want) {
			t.Errorf("%q ECI %d: codewords %v, want %v", c.data, c.eci, r.codewords[1:], c.want)
		}
		if got := mustRead(t, r.symbol); got.ECI != c.read || string(got.Data) != c.data {
			t.Errorf("%q ECI %d: read ECI %d, data %q", c.data, c.eci, got.ECI, got.Data)
		}
	}
}

// REQ: PDF-012
func TestErrors(t *testing.T) {
	for _, c := range []struct {
		data string
		opt  Options
		code barcode.Code
	}{
		{"", Options{}, barcode.InvalidData},
		{"x", Options{Level: -1}, barcode.InvalidOption},
		{"x", Options{Level: Level8 + 1}, barcode.InvalidOption},
		{"x", Options{Columns: 31}, barcode.InvalidOption},
		{"x", Options{Columns: -1}, barcode.InvalidOption},
		{"x", Options{Rows: 2}, barcode.InvalidOption},
		{"x", Options{Rows: 91}, barcode.InvalidOption},
		{"x", Options{Rows: 90, Columns: 30}, barcode.InvalidOption},
		{"x", Options{RowHeight: -1}, barcode.InvalidOption},
		{"x", Options{RowHeight: 101}, barcode.InvalidOption},
		{"x", Options{ECI: -2}, barcode.InvalidOption},
		{"x", Options{ECI: 811800}, barcode.InvalidOption},
		{strings.Repeat("x", 2721), Options{}, barcode.TooLarge},
		{strings.Repeat("x", 1900), Options{}, barcode.TooLarge},
		{strings.Repeat("x", 100), Options{Rows: 3, Columns: 3}, barcode.TooLarge},
		{strings.Repeat("x", 100), Options{Columns: 1, Level: Level8}, barcode.TooLarge},
		{strings.Repeat("x", 900), Options{Level: Level8}, barcode.TooLarge},
		{strings.Repeat("x", 800), Options{Rows: 3}, barcode.TooLarge},
	} {
		sym, err := Encode([]byte(c.data), c.opt)
		var e *barcode.Error
		if sym != nil || !errors.As(err, &e) || e.Code != c.code {
			t.Errorf("%d bytes %+v: symbol %v, error %v, want code %s", len(c.data), c.opt, sym != nil, err, c.code)
		}
	}
	// Największe dane: 925 słów danych na poziomie 0.
	if r := mustEncode(t, strings.Repeat("1", 2700), Options{}); r.level > 5 {
		t.Errorf("level %d", r.level)
	}
}

// REQ: PDF-013 DET-001
func TestRoundTripAndDeterminism(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 7))
	sets := []string{"ABCDEFGHIJKLMNOPQRSTUVWXYZ ", "abcdefghijklmnopqrstuvwxyz ", "0123456789", "0123456789&\r\t,:#-.$/+%*=^", ";<>@[\\]_`~!\n\"|*()?{}'", "\x00\x7f\x80\xc4\x85\xff"}
	for i := 0; i < 2000; i++ {
		var data []byte
		for n := 1 + rng.IntN(60); len(data) < n; {
			set := sets[rng.IntN(len(sets))]
			for run := 1 + rng.IntN(12); run > 0; run-- {
				data = append(data, set[rng.IntN(len(set))])
			}
		}
		opt := Options{Level: Level(rng.IntN(10)), Columns: rng.IntN(12), RowHeight: rng.IntN(5), ECI: ECI(rng.IntN(3) - 1)}
		sym, err := Encode(data, opt)
		if errors.Is(err, &barcode.Error{Code: barcode.TooLarge}) && opt.Columns > 0 {
			continue // wymuszona liczba kolumn nie mieści danych w 90 wierszach
		}
		if err != nil {
			t.Fatalf("%q %+v: %v", data, opt, err)
		}
		got := mustRead(t, sym)
		if !bytes.Equal(got.Data, data) {
			t.Fatalf("%q %+v: read %q", data, opt, got.Data)
		}
		again, _ := Encode(data, opt)
		if !equalBools(sym.Modules, again.Modules) {
			t.Fatalf("%q: two runs differ", data)
		}
	}
}

func equalBools(a, b []bool) bool {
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

func BenchmarkEncode(b *testing.B) {
	data := []byte("Shipment 00340123450000000018, 12 parcels, route WAW-GDN-07, 2026-11-28")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Encode(data, Options{}); err != nil {
			b.Fatal(err)
		}
	}
}

// REQ: PDF-014
func TestNoPunctLatchBeforeByteShift(t *testing.T) {
	// offends zgłasza słowo 913 poprzedzone słowem tekstowym, którego druga wartość to 29 odczytana w podtrybie
	// interpunkcji (powrót do wielkich liter). Podtryb śledzimy tu osobno, bez tablic kodera.
	offends := func(words []int) bool {
		const alpha, lower, mixed, punct = 0, 1, 2, 3
		sub, shifted, text := alpha, false, true
		lastPunctLatch := false
		for i := 0; i < len(words); i++ {
			w := words[i]
			switch {
			case w == 913:
				if lastPunctLatch {
					return true
				}
				i++
			case w == 900:
				sub, shifted, text = alpha, false, true
			case w >= 900:
				text = false
			case text:
				for _, v := range [2]int{w / 30, w % 30} {
					lastPunctLatch = false
					if shifted {
						shifted = false
						continue
					}
					switch {
					case sub == punct && v == 29:
						sub, lastPunctLatch = alpha, true
					case sub != punct && v == 29, sub == lower && v == 27:
						shifted = true
					case (sub == alpha || sub == mixed) && v == 27:
						sub = lower
					case (sub == alpha || sub == lower) && v == 28:
						sub = mixed
					case sub == mixed && v == 28:
						sub = alpha
					case sub == mixed && v == 25:
						sub = punct
					}
				}
				continue
			}
			lastPunctLatch = false
		}
		return false
	}
	if !offends([]int{28*30 + 25, 29, 913, 112, 1}) || offends([]int{28*30 + 25, 1, 913, 112, 1}) || offends([]int{29, 913, 112, 1}) {
		t.Fatal("the check itself is wrong")
	}
	// Dane, dla których najkrótszy zapis bez tej reguły kończy interpunkcję wartością 29 tuż przed bajtem.
	for _, data := range []string{";;;;;\xE9AB", "n(3\",?$pRA6", ";<>@[\xE9A"} {
		if words := plan([]byte(data)); offends(words) {
			t.Errorf("%q: codewords %v latch from punctuation right before a byte shift", data, words)
		}
		r := mustEncode(t, data, Options{ECI: ECINone})
		if got, err := verify.PDF417(r.symbol); err != nil || string(got.Data) != data {
			t.Errorf("%q: read back %q, %v", data, got.Data, err)
		}
	}
	rng := rand.New(rand.NewPCG(14, 417))
	alphabet := []byte(";<>?A\xE9a1 ")
	for i := 0; i < 20000; i++ {
		data := make([]byte, 1+rng.IntN(14))
		for j := range data {
			data[j] = alphabet[rng.IntN(len(alphabet))]
		}
		if words := plan(data); offends(words) {
			t.Fatalf("%q: codewords %v latch from punctuation right before a byte shift", data, words)
		}
	}
}
