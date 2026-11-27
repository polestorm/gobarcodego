package qr

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/internal/qrtab"
	"github.com/polestorm/gobarcodego/internal/verify"
)

// roundTrip koduje dane i sprawdza własnym dekoderem, że symbol niesie te same dane i wybory.
func roundTrip(t *testing.T, data []byte, opt Options) *result {
	t.Helper()
	r, err := encode(data, opt)
	if err != nil {
		t.Fatalf("encode(%d bytes, %+v): %v", len(data), opt, err)
	}
	got, err := verify.QR(r.symbol)
	if err != nil {
		t.Fatalf("verify (%d bytes, %+v, version %d): %v", len(data), opt, r.version, err)
	}
	if !bytes.Equal(got.Data, data) {
		t.Fatalf("version %d: decoded %q, want %q", r.version, clip(got.Data), clip(data))
	}
	if got.Version != r.version || got.Level != r.level.index() || got.Mask != r.mask || got.GS1 != opt.GS1 {
		t.Fatalf("decoded version %d level %d mask %d gs1 %v; encoder chose %d, %d, %d, %v",
			got.Version, got.Level, got.Mask, got.GS1, r.version, r.level.index(), r.mask, opt.GS1)
	}
	return r
}

func clip(b []byte) []byte {
	if len(b) > 40 {
		return b[:40]
	}
	return b
}

// REQ: QR-001
func TestSize(t *testing.T) {
	for v := 1; v <= 40; v++ {
		r := roundTrip(t, []byte("1"), Options{Version: v})
		s := r.symbol
		if s.Width != 17+4*v || s.Height != s.Width || len(s.Modules) != s.Width*s.Height {
			t.Errorf("version %d: %d × %d modules", v, s.Width, s.Height)
		}
		if s.QuietLeft != 4 || s.QuietRight != 4 || s.QuietTop != 4 || s.QuietBottom != 4 {
			t.Errorf("version %d: quiet zone %d %d %d %d", v, s.QuietLeft, s.QuietRight, s.QuietTop, s.QuietBottom)
		}
	}
}

// REQ: QR-002
func TestFunctionPatterns(t *testing.T) {
	// Wybrane wiersze publicznej tabeli położeń wzorców wyrównania.
	public := map[int][]int{
		1: nil, 2: {6, 18}, 6: {6, 34}, 7: {6, 22, 38}, 14: {6, 26, 46, 66}, 15: {6, 26, 48, 70},
		16: {6, 26, 50, 74}, 21: {6, 28, 50, 72, 94}, 22: {6, 26, 50, 74, 98}, 28: {6, 26, 50, 74, 98, 122},
		32: {6, 34, 60, 86, 112, 138}, 35: {6, 30, 54, 78, 102, 126, 150}, 36: {6, 24, 50, 76, 102, 128, 154},
		39: {6, 26, 54, 82, 110, 138, 166}, 40: {6, 30, 58, 86, 114, 142, 170},
	}
	for v, want := range public {
		if got := qrtab.AlignmentCenters(v); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("version %d: alignment centres %v, want %v", v, got, want)
		}
	}
	for v := 1; v <= 40; v++ {
		tpl := templateOf(v)
		size := tpl.size
		at := func(x, y int) bool { return tpl.dark[y*size+x] }
		// Wzorzec wyszukiwania w przekroju: 1011101 i jasny separator.
		for _, c := range [][2]int{{0, 0}, {size - 7, 0}, {0, size - 7}} {
			for i, want := range []bool{true, false, true, true, true, false, true} {
				if at(c[0]+i, c[1]+3) != want || at(c[0]+3, c[1]+i) != want {
					t.Fatalf("version %d: finder at %v is wrong", v, c)
				}
			}
		}
		if at(7, 0) || at(0, 7) || at(size-8, 7) || at(7, size-8) {
			t.Errorf("version %d: separator is dark", v)
		}
		for i := 8; i < size-8; i++ {
			if at(i, 6) != (i%2 == 0) || at(6, i) != (i%2 == 0) {
				t.Fatalf("version %d: timing pattern wrong at %d", v, i)
			}
		}
		if !at(8, 4*v+9) {
			t.Errorf("version %d: dark module missing", v)
		}
		for _, cy := range qrtab.AlignmentCenters(v) {
			for _, cx := range qrtab.AlignmentCenters(v) {
				if cx == 6 && cy == 6 || cx == 6 && cy == size-7 || cx == size-7 && cy == 6 {
					continue
				}
				if !at(cx, cy) || at(cx+1, cy) || !at(cx+2, cy) || at(cx, cy-1) || !at(cx-2, cy+2) {
					t.Fatalf("version %d: alignment pattern at %d, %d is wrong", v, cx, cy)
				}
			}
		}
	}
}

// REQ: QR-003
func TestCodewordCounts(t *testing.T) {
	total := map[int]int{1: 26, 2: 44, 3: 70, 4: 100, 5: 134, 6: 172, 7: 196, 8: 242, 9: 292, 10: 346, 40: 3706}
	for v, want := range total {
		if got := templateOf(v).codewords; got != want {
			t.Errorf("version %d: %d codewords, want %d", v, got, want)
		}
	}
	// Słowa danych: wersja → L, M, Q, H.
	data := map[int][4]int{
		1: {19, 16, 13, 9}, 2: {34, 28, 22, 16}, 3: {55, 44, 34, 26}, 4: {80, 64, 48, 36}, 5: {108, 86, 62, 46},
		6: {136, 108, 76, 60}, 7: {156, 124, 88, 66}, 8: {194, 154, 110, 86}, 9: {232, 182, 132, 100},
		10: {274, 216, 154, 122}, 40: {2956, 2334, 1666, 1276},
	}
	for v, want := range data {
		for i, lv := range []Level{L, M, Q, H} {
			if got := blocksOf(v, lv).data; got != want[i] {
				t.Errorf("version %d level %d: %d data codewords, want %d", v, i, got, want[i])
			}
		}
	}
	prev := [4]int{}
	for v := 1; v <= 40; v++ {
		for i, lv := range []Level{L, M, Q, H} {
			b := blocksOf(v, lv)
			if b.shortData < 1 || b.shortCount < 1 || b.shortCount > b.count || b.data <= prev[i] {
				t.Errorf("version %d level %d: implausible block structure %+v", v, i, b)
			}
			if b.shortData+1+b.ec > 255 {
				t.Errorf("version %d level %d: block longer than 255 codewords", v, i)
			}
			prev[i] = b.data
		}
		if lo, hi := blocksOf(v, L).data, blocksOf(v, H).data; lo <= hi {
			t.Errorf("version %d: level L holds %d, H holds %d", v, lo, hi)
		}
	}
}

// REQ: QR-004
func TestDataEncodingVectors(t *testing.T) {
	cases := []struct {
		data string
		want []byte
		mode int
	}{
		// https://www.thonky.com/qr-code-tutorial/data-encoding (HELLO WORLD) i powszechnie cytowany przykład
		// trybu numerycznego „01234567”.
		{"HELLO WORLD", []byte{32, 91, 11, 120, 209, 114, 220, 77, 67, 64, 236, 17, 236, 17, 236, 17}, modeAlnum},
		{"01234567", []byte{0x10, 0x20, 0x0C, 0x56, 0x61, 0x80, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11}, modeNumeric},
		{"a", []byte{0x40, 0x16, 0x10, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC, 0x11, 0xEC}, modeByte},
	}
	for _, c := range cases {
		r := roundTrip(t, []byte(c.data), Options{Level: M, Version: 1})
		if !bytes.Equal(r.codewords, c.want) {
			t.Errorf("%q: codewords %v, want %v", c.data, r.codewords, c.want)
		}
		if len(r.segments) != 1 || r.segments[0].mode != c.mode {
			t.Errorf("%q: segments %+v, want one in mode %d", c.data, r.segments, c.mode)
		}
	}
	// Liczniki mają inną długość w każdej grupie wersji.
	for _, v := range []int{9, 10, 26, 27, 40} {
		for _, data := range []string{"12345", "ABCDE", "abcde"} {
			roundTrip(t, []byte(data), Options{Version: v})
		}
	}
	// Dane wypełniające symbol co do bitu: terminator jest wtedy krótszy niż cztery bity albo go nie ma.
	for n := 1; n <= 60; n++ {
		roundTrip(t, bytes.Repeat([]byte("7"), n), Options{Level: H})
		roundTrip(t, bytes.Repeat([]byte("Z"), n), Options{Level: Q})
		roundTrip(t, bytes.Repeat([]byte("z"), n), Options{Level: L})
	}
}

// bruteForce zwraca najmniejszą liczbę bitów po wszystkich przypisaniach trybów do tokenów.
func bruteForce(tokens []token, group int) int {
	best := -1
	modes := make([]int, len(tokens))
	var rec func(i int)
	rec = func(i int) {
		if i < len(tokens) {
			for m := 0; m < modeCount; m++ {
				if tokens[i].cost(m) > 0 {
					modes[i] = m
					rec(i + 1)
				}
			}
			return
		}
		bits, run := 0, 0
		for k := range tokens {
			if k == 0 || modes[k] != modes[k-1] {
				bits += (run+5)/6 + 4 + qrtab.CountBits[group][modes[k]]
				run = 0
			}
			run += tokens[k].cost(modes[k])
		}
		bits += (run + 5) / 6
		if best < 0 || bits < best {
			best = bits
		}
	}
	rec(0)
	return best
}

// REQ: QR-005
func TestSplitIsOptimal(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	alphabet := []string{"0", "1", "7", "A", "Z", "%", ":", "a", "\x1d", "\x93\x5f", "\xe4\xaa", "\x81\x41", "\xff"}
	for i := 0; i < 3000; i++ {
		var data []byte
		for n := 1 + r.IntN(9); n > 0; n-- {
			// Dłuższe serie jednego rodzaju, żeby zmiana trybu bywała opłacalna.
			c := alphabet[r.IntN(len(alphabet))]
			for k := 1 + r.IntN(3); k > 0; k-- {
				data = append(data, c...)
			}
		}
		gs1, sjis := i%3 == 1, i%3 == 2
		tokens := tokenize(data, gs1, sjis)
		if len(tokens) > 11 {
			tokens = tokens[:11]
		}
		for group := 0; group < 3; group++ {
			segments, bits := split(tokens, group)
			if want := bruteForce(tokens, group); bits != want {
				t.Fatalf("%q gs1=%v sjis=%v group %d: %d bits, brute force %d", data, gs1, sjis, group, bits, want)
			}
			// Segmenty pokrywają tokeny bez przerw, sąsiednie mają różne tryby, a zapis ma zapowiedzianą długość.
			end := 0
			var buf bitBuffer
			for k, s := range segments {
				if s.start != end || s.end <= s.start || k > 0 && s.mode == segments[k-1].mode {
					t.Fatalf("%q: bad segments %+v", data, segments)
				}
				end = s.end
				s.write(&buf, data, tokens, group)
			}
			if end != len(tokens) || buf.n != bits {
				t.Fatalf("%q: segments end at %d of %d, wrote %d bits, announced %d", data, end, len(tokens), buf.n, bits)
			}
		}
	}
	// Znane przypadki: cyfry w środku tekstu opłaca się wydzielić dopiero od pewnej długości.
	for _, c := range []struct {
		data  string
		modes []int
	}{
		{"abc123def", []int{modeByte}},
		{"abc1234567890123def", []int{modeByte, modeNumeric, modeByte}},
		{"ABC123", []int{modeAlnum}},
		{"1234567890123456ABC", []int{modeNumeric, modeAlnum}},
	} {
		r := roundTrip(t, []byte(c.data), Options{})
		var got []int
		for _, s := range r.segments {
			got = append(got, s.mode)
		}
		if fmt.Sprint(got) != fmt.Sprint(c.modes) {
			t.Errorf("%q: modes %v, want %v", c.data, got, c.modes)
		}
	}
}

func isTooLarge(err error) bool { return errors.Is(err, &barcode.Error{Code: barcode.TooLarge}) }

// REQ: QR-006
func TestSmallestVersion(t *testing.T) {
	// Publiczne pojemności wersji 40: cyfry, znaki alfanumeryczne, bajty dla L, M, Q, H.
	limits := []struct {
		fill  byte
		sizes [4]int
	}{
		{'8', [4]int{7089, 5596, 3993, 3057}},
		{'K', [4]int{4296, 3391, 2420, 1852}},
		{'k', [4]int{2953, 2331, 1663, 1273}},
	}
	for _, lim := range limits {
		for i, lv := range []Level{L, M, Q, H} {
			if r := roundTrip(t, bytes.Repeat([]byte{lim.fill}, lim.sizes[i]), Options{Level: lv}); r.version != 40 {
				t.Errorf("%c × %d at level %d: version %d, want 40", lim.fill, lim.sizes[i], i, r.version)
			}
			if _, err := Encode(bytes.Repeat([]byte{lim.fill}, lim.sizes[i]+1), Options{Level: lv}); !isTooLarge(err) {
				t.Errorf("%c × %d at level %d: error %v, want too-large", lim.fill, lim.sizes[i]+1, i, err)
			}
		}
	}
	// Publiczne pojemności małych wersji w bajtach: 1-L 17, 1-H 7, 2-M 26, 3-Q 32, 4-H 34, 10-M 213.
	for _, c := range []struct {
		version int
		level   Level
		bytes   int
	}{{1, L, 17}, {1, H, 7}, {2, M, 26}, {3, Q, 32}, {4, H, 34}, {10, M, 213}} {
		if r := roundTrip(t, bytes.Repeat([]byte("x"), c.bytes), Options{Level: c.level}); r.version != c.version {
			t.Errorf("%d bytes at level %d: version %d, want %d", c.bytes, c.level, r.version, c.version)
		}
		if r := roundTrip(t, bytes.Repeat([]byte("x"), c.bytes+1), Options{Level: c.level}); r.version != c.version+1 {
			t.Errorf("%d bytes at level %d: version %d, want %d", c.bytes+1, c.level, r.version, c.version+1)
		}
		if _, err := Encode(bytes.Repeat([]byte("x"), c.bytes+1), Options{Level: c.level, Version: c.version}); !isTooLarge(err) {
			t.Errorf("%d bytes forced into version %d: error %v, want too-large", c.bytes+1, c.version, err)
		}
	}
	// Wymuszona większa wersja jest respektowana.
	if r := roundTrip(t, []byte("x"), Options{Version: 23}); r.version != 23 {
		t.Errorf("forced version 23, got %d", r.version)
	}
	if _, err := Encode(make([]byte, maxInput+1), Options{}); !isTooLarge(err) {
		t.Errorf("oversized input: %v", err)
	}
}

// REQ: QR-007 QR-008 QR-010
func TestEveryVersionLevelMask(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for v := 1; v <= 40; v++ {
		for _, lv := range []Level{L, M, Q, H} {
			// Dane losowe wypełniające symbol prawie do końca, żeby pracowały wszystkie bloki.
			n := blocksOf(v, lv).data - 3 - r.IntN(3)
			data := make([]byte, max(n, 1))
			for i := range data {
				data[i] = byte(r.IntN(256))
			}
			mask := Mask(1 + (v+int(lv))%8)
			res := roundTrip(t, data, Options{Level: lv, Version: v, Mask: mask, ECI: ECINone})
			if res.mask != int(mask)-1 {
				t.Fatalf("version %d: mask %d, forced %d", v, res.mask, mask-1)
			}
		}
	}
	for m := Mask0; m <= Mask7; m++ {
		for _, v := range []int{3, 7, 14} {
			roundTrip(t, []byte("https://example.com/d/F-31/3"), Options{Version: v, Mask: m})
		}
	}
}

// REQ: QR-008
func TestMaskTouchesOnlyData(t *testing.T) {
	for _, v := range []int{1, 2, 7, 25} {
		tpl := templateOf(v)
		for mask := 0; mask < 8; mask++ {
			modules := make([]bool, len(tpl.dark))
			applyMask(modules, tpl, mask)
			flipped := 0
			for i, f := range tpl.function {
				if f && modules[i] {
					t.Fatalf("version %d mask %d: function module %d changed", v, mask, i)
				}
				if modules[i] {
					flipped++
				}
			}
			free := 8*tpl.codewords + (len(tpl.dark)-countTrue(tpl.function))%8
			if flipped < free/4 || flipped > 3*free/4 {
				t.Errorf("version %d mask %d flips %d of %d data modules", v, mask, flipped, free)
			}
		}
	}
	// Wzory masek w punktach: (x, y) → maski, które odwracają moduł.
	for _, c := range []struct {
		x, y  int
		masks string
	}{{0, 0, "01234567"}, {1, 0, "1456"}, {0, 1, "2456"}, {1, 1, "046"}, {2, 1, "346"}, {3, 2, "12456"}} {
		got := ""
		for m := 0; m < 8; m++ {
			if maskBit(m, c.x, c.y) {
				got += fmt.Sprint(m)
			}
		}
		if got != c.masks {
			t.Errorf("column %d, row %d: masks %s, want %s", c.x, c.y, got, c.masks)
		}
	}
}

func countTrue(b []bool) int {
	n := 0
	for _, v := range b {
		if v {
			n++
		}
	}
	return n
}

// REQ: QR-009
func TestMaskSelection(t *testing.T) {
	line := func(s string) []bool {
		b := make([]bool, len(s))
		for i := range s {
			b[i] = s[i] == '#'
		}
		return b
	}
	for _, c := range []struct {
		line string
		want int
	}{
		{"#.#.#.#.", 0},
		{"#####...", 3},
		{"######.#", 4},
		{".......", 5},
		{"#.###.#....", 40},
		{"....#.###.#", 40},
		{"....#.###.#....", 40},
		{"#####.#####", 6},
		// Krawędź symbolu liczy się jako jasna (strefa ciszy).
		{"#.###.#", 40},
		{"#.###.#.#.#", 40},
		{"#.#.#.###.#.", 40},
		{"#.#.#.###.#.#.#.#", 0},
		{"#...#.###.#...#", 0},
		{"..#.###.#...#", 40},
	} {
		if got := linePenalty(line(c.line)); got != c.want {
			t.Errorf("linePenalty(%s) = %d, want %d", c.line, got, c.want)
		}
	}
	// Symbol 4×4 w szachownicę: bez kar; jednolity: serie w 8 liniach, 9 bloków 2×2 i 100% ciemnych.
	checker, full := make([]bool, 16), make([]bool, 16)
	for i := range checker {
		checker[i], full[i] = (i/4+i%4)%2 == 0, true
	}
	if got := penalty(checker, 4); got != 0 {
		t.Errorf("checkerboard penalty %d, want 0", got)
	}
	if got := penalty(full, 4); got != 9*3+10*10 {
		t.Errorf("solid penalty %d, want %d", got, 9*3+10*10)
	}
	for i := 0; i < 40; i++ {
		s := gen.One(gen.QR, 9, i)
		if len(s.Data) > 400 {
			s.Data = s.Data[:400]
		}
		auto, err := encode(s.Data, Options{ECI: ECINone})
		if err != nil {
			t.Fatal(err)
		}
		best, bestMask := -1, 0
		for m := Mask0; m <= Mask7; m++ {
			forced, err := encode(s.Data, Options{ECI: ECINone, Mask: m})
			if err != nil {
				t.Fatal(err)
			}
			if p := penalty(forced.symbol.Modules, forced.symbol.Width); best < 0 || p < best {
				best, bestMask = p, int(m)-1
			}
		}
		if auto.mask != bestMask {
			t.Errorf("sample %d: mask %d chosen, mask %d has the lowest penalty", i, auto.mask, bestMask)
		}
	}
}

// REQ: QR-011
func TestECI(t *testing.T) {
	for _, c := range []struct {
		data string
		opt  ECI
		want []int
	}{
		{"plain ASCII", ECIAuto, nil},
		{"zażółć gęślą jaźń", ECIAuto, []int{26}},
		{"\xff\xfe not UTF-8", ECIAuto, nil},
		{"zażółć", ECINone, nil},
		{"ASCII", ECIUTF8, []int{26}},
		{"\xb1\xe6", 4, []int{4}},
		{"x", 127, []int{127}},
		{"x", 128, []int{128}},
		{"x", 16383, []int{16383}},
		{"x", 16384, []int{16384}},
		{"x", 999999, []int{999999}},
	} {
		r, err := encode([]byte(c.data), Options{ECI: c.opt})
		if err != nil {
			t.Fatal(err)
		}
		got, err := verify.QR(r.symbol)
		if err != nil {
			t.Fatalf("%q ECI %d: %v", c.data, c.opt, err)
		}
		if fmt.Sprint(got.ECI) != fmt.Sprint(c.want) || string(got.Data) != c.data {
			t.Errorf("%q ECI %d: decoded ECI %v data %q, want ECI %v", c.data, c.opt, got.ECI, got.Data, c.want)
		}
	}
}

// REQ: QR-012
func TestGS1(t *testing.T) {
	data := []byte("0109506000134352172612311012AB%\x1d2112345")
	r := roundTrip(t, data, Options{GS1: true})
	// Wskaźnik FNC1 to pierwsze cztery bity.
	if r.codewords[0]>>4 != indicatorFNC1 {
		t.Errorf("first indicator %04b, want FNC1", r.codewords[0]>>4)
	}
	// W trybie alfanumerycznym separator to „%”, a znak % to „%%”.
	tokens := tokenize([]byte("A\x1dB%C"), true, false)
	var buf bitBuffer
	segment{modeAlnum, 0, len(tokens)}.write(&buf, []byte("A\x1dB%C"), tokens, 0)
	var want bitBuffer
	want.put(modeIndicator[modeAlnum], 4)
	want.put(6, 9)
	for _, pair := range []string{"A%", "B%", "%C"} {
		want.put(uint(alnumValue[pair[0]])*45+uint(alnumValue[pair[1]]), 11)
	}
	if !bytes.Equal(buf.bytes, want.bytes) || buf.n != want.n {
		t.Errorf("GS1 alphanumeric segment %x, want %x", buf.bytes, want.bytes)
	}
	// Bez GS1 znak GS nie jest alfanumeryczny, a % jest zwykłym znakiem.
	if tk := tokenize([]byte("\x1d%"), false, false); tk[0].alnum != 0 || tk[1].alnum != 1 {
		t.Errorf("without GS1: tokens %+v", tk)
	}
	for i := 0; i < 200; i++ {
		s := gen.One(gen.QR, 3, 8+9*i) // klasa gs1
		if !s.GS1 {
			t.Fatal("sample is not GS1")
		}
		roundTrip(t, s.Data, Options{GS1: true, Level: Level(1 + i%4)})
	}
}

// REQ: QR-013
func TestKanji(t *testing.T) {
	// 0x935F → 0x0D9F i 0xE4AA → 0x1AAA: przykład z opisu trybu kanji
	// (https://www.thonky.com/qr-code-tutorial/kanji-mode-encoding).
	data := []byte{0x93, 0x5F, 0xE4, 0xAA}
	tokens := tokenize(data, false, true)
	if len(tokens) != 2 || !tokens[0].kanji || !tokens[1].kanji {
		t.Fatalf("tokens %+v", tokens)
	}
	var buf, want bitBuffer
	segment{modeKanji, 0, 2}.write(&buf, data, tokens, 0)
	want.put(modeIndicator[modeKanji], 4)
	want.put(2, 8)
	want.put(0x0D9F, 13)
	want.put(0x1AAA, 13)
	if !bytes.Equal(buf.bytes, want.bytes) {
		t.Errorf("kanji segment %x, want %x", buf.bytes, want.bytes)
	}
	r := roundTrip(t, data, Options{ShiftJIS: true})
	if len(r.segments) != 1 || r.segments[0].mode != modeKanji {
		t.Errorf("segments %+v, want one kanji segment", r.segments)
	}
	// Bez opcji te same bajty idą trybem bajtowym.
	if r := roundTrip(t, data, Options{ECI: ECINone}); r.segments[0].mode != modeByte {
		t.Errorf("without ShiftJIS: mode %d", r.segments[0].mode)
	}
	// Granice zakresów i znaki dwubajtowe spoza nich (np. 0xEBC0, 0xFA40) oraz drugi bajt wyglądający jak litera.
	edge := []byte{0x81, 0x40, 0x9F, 0xFC, 0xE0, 0x40, 0xEB, 0xBF, 0xEB, 0xC0, 0xFA, 0x40, 0x83, 0x41, 'A', '1', 0x83}
	r = roundTrip(t, edge, Options{ShiftJIS: true})
	for _, tk := range tokenize(edge, false, true)[4:6] {
		if tk.kanji || tk.bytes != 2 {
			t.Errorf("token outside the kanji ranges: %+v", tk)
		}
	}
	rnd := rand.New(rand.NewPCG(11, 12))
	for i := 0; i < 300; i++ {
		var d []byte
		for n := 1 + rnd.IntN(60); n > 0; n-- {
			switch rnd.IntN(4) {
			case 0:
				d = append(d, byte(0x81+rnd.IntN(0x1F)), byte(0x40+rnd.IntN(0x3F)))
			case 1:
				d = append(d, byte(0xE0+rnd.IntN(0x1D)), byte(0x80+rnd.IntN(0x7D)))
			case 2:
				d = append(d, byte('0'+rnd.IntN(10)))
			default:
				d = append(d, byte(rnd.IntN(256)))
			}
		}
		roundTrip(t, d, Options{ShiftJIS: true})
	}
}

// REQ: QR-014
func TestOptionErrors(t *testing.T) {
	for _, opt := range []Options{
		{Level: 5}, {Level: -1}, {Version: 41}, {Version: -1}, {Mask: 9}, {Mask: -1}, {ECI: -2}, {ECI: 1000000},
		{ShiftJIS: true, GS1: true}, {ShiftJIS: true, ECI: ECIUTF8},
	} {
		sym, err := Encode([]byte("x"), opt)
		var e *barcode.Error
		if sym != nil || !errors.As(err, &e) || e.Code != barcode.InvalidOption {
			t.Errorf("%+v: symbol %v, error %v; want invalid-option", opt, sym != nil, err)
		}
	}
	_, err := Encode(make([]byte, 3000), Options{Level: H})
	var e *barcode.Error
	if !errors.As(err, &e) || e.Code != barcode.TooLarge || e.Error() == "" {
		t.Errorf("error %v, want too-large", err)
	}
}

// REQ: QR-015
func TestRoundTripSamples(t *testing.T) {
	n := 900
	if testing.Short() {
		n = 180
	}
	for i := 0; i < n; i++ {
		s := gen.One(gen.QR, 2, i)
		opt := Options{Level: map[string]Level{"L": L, "M": M, "Q": Q, "H": H}[s.Level], GS1: s.GS1}
		if _, err := encode(s.Data, opt); isTooLarge(err) {
			continue
		}
		roundTrip(t, s.Data, opt)
	}
	roundTrip(t, nil, Options{})
	roundTrip(t, []byte{0}, Options{})
}

func TestDeterministic(t *testing.T) {
	data := []byte("https://example.com/d/F-31/3?v=7")
	a, _ := Encode(data, Options{})
	b, _ := Encode(data, Options{})
	if !bytes.Equal(boolBytes(a.Modules), boolBytes(b.Modules)) {
		t.Error("two encodings of the same data differ")
	}
}

func boolBytes(m []bool) []byte {
	b := make([]byte, len(m))
	for i, v := range m {
		if v {
			b[i] = 1
		}
	}
	return b
}

func BenchmarkEncode(b *testing.B) {
	data := []byte("https://example.com/documents/F-31/revision/3?check=4f2a9c01b7")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Encode(data, Options{}); err != nil {
			b.Fatal(err)
		}
	}
}
