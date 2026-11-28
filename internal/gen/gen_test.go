package gen

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDeterministic(t *testing.T) {
	for _, sym := range Symbologies {
		all := Samples(sym, 7, 50)
		for i, s := range all {
			if again := One(sym, 7, i); !reflect.DeepEqual(s, again) {
				t.Fatalf("%s #%d differs between calls", sym, i)
			}
		}
		if reflect.DeepEqual(all[0].Data, One(sym, 8, 0).Data) && reflect.DeepEqual(all[1].Data, One(sym, 8, 1).Data) {
			t.Errorf("%s: seeds 7 and 8 give the same data", sym)
		}
	}
}

// TestPinned przypina strumień generatora: pomiary K1 i K2 podają tylko ziarno i liczbę próbek, więc zmiana
// generatora albo biblioteki standardowej nie może po cichu zmienić korpusu. Po celowej zmianie generatora
// trzeba zaktualizować skróty i powtórzyć pomiary.
func TestPinned(t *testing.T) {
	want := map[Symbology]string{
		QR:         "d2a9f1c69e3dca96",
		DataMatrix: "bb1717e79cf11205",
		Code128:    "4499d4e9a2dda675",
		GS1128:     "e67ce99c8d68e2cf",
		EAN13:      "607f83cb13d3cf26",
		EAN8:       "40692e45bb54f9fc",
		UPCA:       "62b18272a38f373b",
		ITF14:      "042f7f543e64ccf7",
		PDF417:     "90765862a2e4c2d5",
	}
	for _, sym := range Symbologies {
		h := sha256.New()
		for _, s := range Samples(sym, 1, 300) {
			fmt.Fprintf(h, "%d|%s|%s|%x|%v|%s|%s|%v\n", s.Index, s.Symbology, s.Class, s.Data, s.GS1, s.Elements, s.Level, s.Rect)
			if s.Columns != 0 { // pole dodane z PDF417; pozostałe skróty się nie zmieniają
				fmt.Fprintf(h, "columns %d\n", s.Columns)
			}
		}
		if got := hex.EncodeToString(h.Sum(nil))[:16]; got != want[sym] {
			t.Errorf("%s: digest %s, want %s", sym, got, want[sym])
		}
	}
}

func TestCheckDigit(t *testing.T) {
	// Przykłady: GS1 General Specifications, „Check digit calculations” oraz powszechnie znane numery przykładowe.
	for body, want := range map[string]byte{
		"590123412345":      '7', // EAN-13
		"03600029145":       '2', // UPC-A
		"5901234":           '4', // EAN-8
		"0950600013435":     '2', // GTIN-14 z przykładów GS1
		"1540014128876":     '3', // ITF-14
		"00000000000000000": '0',
	} {
		if got := CheckDigit([]byte(body)); got != want {
			t.Errorf("CheckDigit(%s) = %c, want %c", body, got, want)
		}
	}
}

func onlyFrom(b []byte, set string) bool {
	for _, c := range b {
		if !strings.ContainsRune(set, rune(c)) {
			return false
		}
	}
	return true
}

func TestLinear(t *testing.T) {
	for sym, n := range map[Symbology]int{EAN13: 13, EAN8: 8, UPCA: 12, ITF14: 14} {
		for _, s := range Samples(sym, 3, 200) {
			if len(s.Data) != n || !onlyFrom(s.Data, digitSet) || CheckDigit(s.Data[:n-1]) != s.Data[n-1] {
				t.Fatalf("%s #%d: bad data %q", sym, s.Index, s.Data)
			}
		}
	}
	for _, s := range Samples(Code128, 3, 500) {
		if len(s.Data) == 0 || len(s.Data) > 40 {
			t.Fatalf("code128 #%d: length %d", s.Index, len(s.Data))
		}
		for _, c := range s.Data {
			if c == 0 || c > 0x7E {
				t.Fatalf("code128 #%d: byte %#x outside 0x01–0x7E", s.Index, c)
			}
		}
	}
}

func TestClasses(t *testing.T) {
	check := func(sym Symbology, classes []string, valid map[string]func(Sample) bool) {
		seen := map[string]int{}
		levels := map[string]int{}
		rect := 0
		for _, s := range Samples(sym, 5, 40*len(classes)) {
			seen[s.Class]++
			levels[s.Level]++
			if s.Rect {
				rect++
			}
			if len(s.Data) == 0 {
				t.Fatalf("%s #%d: empty data", sym, s.Index)
			}
			if f := valid[s.Class]; f != nil && !f(s) {
				t.Fatalf("%s #%d: data %q does not fit class %s", sym, s.Index, s.Data, s.Class)
			}
			if s.GS1 != (s.Class == "gs1") || s.GS1 != (s.Elements != "") {
				t.Fatalf("%s #%d: GS1 flag, class and elements disagree", sym, s.Index)
			}
		}
		for _, c := range classes {
			if seen[c] != 40 {
				t.Errorf("%s: class %s has %d sample(s), want 40", sym, c, seen[c])
			}
		}
		if sym == QR {
			for _, l := range qrLevels {
				if levels[l] != 10*len(classes) {
					t.Errorf("qr: level %s has %d sample(s), want %d", l, levels[l], 10*len(classes))
				}
			}
		}
		if sym == DataMatrix && rect != 10*len(classes) {
			t.Errorf("datamatrix: %d rectangular sample(s), want %d", rect, 10*len(classes))
		}
	}
	text := func(s Sample) bool { return utf8.Valid(s.Data) }
	check(QR, QRClasses, map[string]func(Sample) bool{
		"numeric": func(s Sample) bool { return onlyFrom(s.Data, digitSet) },
		"alnum":   func(s Sample) bool { return onlyFrom(s.Data, alnumSet) },
		"ascii":   func(s Sample) bool { return onlyFrom(s.Data, allPrintable()) },
		"url": func(s Sample) bool {
			return bytes.HasPrefix(s.Data, []byte("https://")) && len(s.Data) >= 25 && len(s.Data) <= 100
		},
		"utf8":  text,
		"kana":  text,
		"mixed": text,
	})
	check(DataMatrix, DataMatrixClasses, map[string]func(Sample) bool{
		"digits":  func(s Sample) bool { return onlyFrom(s.Data, digitSet) },
		"upper":   func(s Sample) bool { return onlyFrom(s.Data, upperSet+digitSet+" ") },
		"lower":   func(s Sample) bool { return onlyFrom(s.Data, lowerSet+digitSet+" ") },
		"x12":     func(s Sample) bool { return onlyFrom(s.Data, upperSet+digitSet+" \r*>") },
		"edifact": func(s Sample) bool { return onlyFrom(s.Data, allPrintable()[:0x5F-0x20]) },
		"ascii":   func(s Sample) bool { return onlyFrom(s.Data, allPrintable()) },
	})
	check(Code128, Code128Classes, nil)
	check(PDF417, PDF417Classes, map[string]func(Sample) bool{
		"digits": func(s Sample) bool { return onlyFrom(s.Data, digitSet) },
		"upper":  func(s Sample) bool { return onlyFrom(s.Data, upperSet+" ") },
		"ascii":  func(s Sample) bool { return onlyFrom(s.Data, allPrintable()) },
		"utf8":   text,
	})
}

// allPrintable to znaki 0x20–0x7E po kolei.
func allPrintable() string {
	b := make([]byte, 0, 0x7F-0x20)
	for c := byte(0x20); c < 0x7F; c++ {
		b = append(b, c)
	}
	return string(b)
}

// TestSpread sprawdza, że długości pokrywają cały zakres: są próbki jednoznakowe i bliskie największej pojemności.
func TestSpread(t *testing.T) {
	min, max := 1<<30, 0
	for i := 0; i < 4000; i++ {
		s := One(QR, 1, i*len(QRClasses)) // klasa numeric, poziom zależny od i
		if s.Level != "L" {
			continue
		}
		if n := len(s.Data); n < min {
			min = n
		}
		if n := len(s.Data); n > max {
			max = n
		}
	}
	if min > 3 || max < 6800 || max > 7089 {
		t.Errorf("numeric L lengths span %d..%d, want about 1..7089", min, max)
	}
}

// TestGS1Elements sprawdza zgodność obu postaci danych GS1: dane symbolu to elementy bez nawiasów, ze znakiem GS
// dokładnie po elementach spoza tabeli długości z góry określonych, które nie są ostatnie.
func TestGS1Elements(t *testing.T) {
	byAI := map[string]gs1AI{}
	for _, a := range gs1AIs {
		byAI[a.ai] = a
	}
	separators, fixedNoFNC1 := 0, 0
	for _, sym := range []Symbology{GS1128, QR, DataMatrix} {
		for _, s := range Samples(sym, 9, 900) {
			if !s.GS1 {
				continue
			}
			parts := strings.Split(strings.TrimPrefix(s.Elements, "("), "(")
			var want []byte
			seen := map[string]bool{}
			for i, p := range parts {
				ai, value, ok := strings.Cut(p, ")")
				a, known := byAI[ai]
				if !ok || !known || value == "" || seen[ai] {
					t.Fatalf("%s #%d: bad element %q in %q", sym, s.Index, p, s.Elements)
				}
				seen[ai] = true
				want = append(want, ai+value...)
				if !a.predefined && i < len(parts)-1 {
					want = append(want, GS)
					separators++
				}
				if a.predefined && i < len(parts)-1 {
					fixedNoFNC1++
				}
			}
			if !bytes.Equal(want, s.Data) {
				t.Fatalf("%s #%d: data %q, want %q", sym, s.Index, s.Data, want)
			}
			if sym == GS1128 && len(s.Data) > 48 {
				t.Fatalf("gs1-128 #%d: %d characters, GS1-128 carries at most 48", s.Index, len(s.Data))
			}
		}
	}
	if separators == 0 || fixedNoFNC1 == 0 {
		t.Errorf("samples exercise %d separator(s) and %d predefined-length junction(s); want both", separators, fixedNoFNC1)
	}
}
