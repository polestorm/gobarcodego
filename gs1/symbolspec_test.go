package gs1_test

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"testing"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/datamatrix"
	"github.com/polestorm/gobarcodego/gs1"
	"github.com/polestorm/gobarcodego/linear"
	"github.com/polestorm/gobarcodego/qr"
)

// Wymiary w calach przepisane osobno z tych samych tablic GS1 General Specifications (wartości w nawiasach
// pod milimetrami): drugi zapis, który wychwytuje pomyłkę w przepisywaniu milimetrów. Kolejność wierszy jak
// w SymbolSpecs. Tablica 13 nie podaje wymiaru docelowego (0).
type inches struct{ x, h [3]float64 }

var (
	eanH   = [3]float64{0.720, 0.900, 1.800}
	ean8H  = [3]float64{0.574, 0.718, 1.435}
	eanH2  = [3]float64{1.350, 1.800, 1.800}
	ean8H2 = [3]float64{1.077, 1.435, 1.435}
	tall   = [3]float64{1.250, 1.250, 1.250}
	short  = [3]float64{0.500, 0.500, 0.500}
	none   = [3]float64{}

	retail = [3]float64{0.0104, 0.0130, 0.0260}
	distr  = [3]float64{0.0195, 0.0260, 0.0260}
	health = [3]float64{0.0067, 0.0130, 0.0260}
)

var symbolSpecInches = []inches{
	// 1
	{retail, eanH}, {retail, ean8H}, {retail, eanH},
	{[3]float64{0.0150, 0.0195, 0.0293}, none}, {[3]float64{0.0150, 0.0195, 0.0293}, none},
	{[3]float64{0.0150, 0.0195, 0.0390}, none}, {[3]float64{0.0150, 0.0195, 0.0390}, none}, {[3]float64{0.0150, 0.0195, 0.0390}, none},
	// 2
	{distr, eanH2}, {distr, eanH2},
	{[3]float64{0.0195, 0.0195, 0.0400}, tall}, {[3]float64{0.0195, 0.0195, 0.0400}, tall},
	{[3]float64{0.0292, 0.0292, 0.0591}, none}, {[3]float64{0.0292, 0.0292, 0.0591}, none},
	// 3
	{distr, eanH2}, {distr, ean8H2}, {distr, eanH2},
	{[3]float64{0.0292, 0.0390, 0.0390}, none}, {[3]float64{0.0292, 0.0390, 0.0390}, none}, {[3]float64{0.0292, 0.0390, 0.0390}, none},
	// 4
	{retail, eanH}, {retail, ean8H}, {retail, eanH},
	{[3]float64{0.00984, 0.0195, 0.0195}, short}, {[3]float64{0.00984, 0.0195, 0.0195}, short},
	{[3]float64{0.0148, 0.0195, 0.0390}, none}, {[3]float64{0.0148, 0.0195, 0.0390}, none},
	// 5
	{[3]float64{0.0195, 0.0195, 0.0370}, tall},
	{[3]float64{0.0292, 0.0292, 0.0591}, none}, {[3]float64{0.0292, 0.0292, 0.0591}, none},
	// 6
	{[3]float64{0.0067, 0.0195, 0.0195}, short},
	{[3]float64{0.0100, 0.0150, 0.0390}, none},
	{health, eanH}, {health, ean8H}, {health, eanH},
	{[3]float64{0.0067, 0.0195, 0.0195}, short},
	// 7
	{[3]float64{0.0100, 0.0118, 0.0242}, none}, {[3]float64{0.0100, 0.0118, 0.0242}, none}, {[3]float64{0.0100, 0.0118, 0.0242}, none},
	{[3]float64{0.0039, 0.0079, 0.0118}, none},
	{[3]float64{0.0079, 0.0118, 0.0195}, none},
	// 8
	{[3]float64{0.0195, 0.0195, 0.0400}, tall},
	{[3]float64{0.0300, 0.0300, 0.0600}, none},
	{distr, eanH2}, {distr, ean8H2}, {distr, eanH2},
	{[3]float64{0.0195, 0.0195, 0.0400}, tall},
	// 9
	{[3]float64{0.0098, 0.0098, 0.0195}, short},
	{[3]float64{0.0148, 0.0148, 0.0293}, none}, {[3]float64{0.0148, 0.0148, 0.0293}, none},
	// 10
	{retail, short},
	{[3]float64{0.0156, 0.0195, 0.0390}, none},
	{retail, eanH}, {retail, ean8H}, {retail, eanH},
	{retail, short},
	// 11
	{[3]float64{0.0067, 0.0098, 0.0195}, short},
	{[3]float64{0.0100, 0.0150, 0.0195}, none}, {[3]float64{0.0100, 0.0150, 0.0195}, none},
	// 12
	{[3]float64{0.0150, 0.0150, 0.0390}, none}, {[3]float64{0.0150, 0.0150, 0.0390}, none},
	{[3]float64{0.0295, 0.0295, 0.0600}, none}, {[3]float64{0.0295, 0.0295, 0.0600}, none},
	{[3]float64{0.0195, 0.0195, 0.0400}, tall},
	{[3]float64{0.0295, 0.0295, 0.0600}, none}, {[3]float64{0.0295, 0.0295, 0.0600}, none},
	{[3]float64{0.0195, 0.0195, 0.0370}, tall},
	// 13
	{[3]float64{0.0195, 0, 0.1378}, none}, {[3]float64{0.0195, 0, 0.1378}, none},
	{[3]float64{0.0195, 0, 0.0370}, short},
}

// REQ: GS1-009
func TestSymbolSpecInches(t *testing.T) {
	specs := gs1.SymbolSpecs()
	if len(specs) != len(symbolSpecInches) {
		t.Fatalf("%d rows, %d rows of inch values", len(specs), len(symbolSpecInches))
	}
	for i, s := range specs {
		in := symbolSpecInches[i]
		name := fmt.Sprintf("table %s, %s", s.Table, s.Carrier)
		// Tablice zaokrąglają cale różnie (0.396 mm stoi obok 0.0150″ i obok 0.0156″), stąd tolerancja
		// 0,02 mm dla modułu; dla wysokości 0,05 mm.
		for k, mm := range [3]float64{s.MinX, s.TargetX, s.MaxX} {
			if math.Abs(mm-in.x[k]*25.4) > 0.02 {
				t.Errorf("%s: X-dimension %d is %.3f mm, the table gives %.5f in = %.3f mm", name, k, mm, in.x[k], in.x[k]*25.4)
			}
		}
		for k, mm := range [3]float64{s.MinHeightAtMinX, s.MinHeightAtTargetX, s.MinHeightAtMaxX} {
			if math.Abs(mm-in.h[k]*25.4) > 0.05 {
				t.Errorf("%s: height %d is %.2f mm, the table gives %.3f in = %.2f mm", name, k, mm, in.h[k], in.h[k]*25.4)
			}
		}
	}
}

// REQ: GS1-009
func TestSymbolSpecRows(t *testing.T) {
	specs := gs1.SymbolSpecs()
	if len(specs) != 70 {
		t.Errorf("%d rows, want 70", len(specs))
	}
	quiet := map[gs1.Carrier][2]int{
		gs1.EAN13: {11, 7}, gs1.EAN8: {7, 7}, gs1.UPCA: {9, 9}, gs1.ITF14: {10, 10}, gs1.GS1128: {10, 10},
		gs1.GS1DataMatrix: {1, 1}, gs1.DataMatrixURI: {1, 1}, gs1.GS1QRCode: {4, 4}, gs1.QRCodeURI: {4, 4},
	}
	quality := regexp.MustCompile(`^(DPM)?[13]\.5/(\d\d(-\d\d)?|0\.8X)/6[56]0(/\(45Q\|30Q\|30T\|30S\|90\))?$`)
	type key struct {
		t gs1.SpecTable
		c gs1.Carrier
	}
	seen := map[key]bool{}
	tables := map[gs1.SpecTable]bool{}
	prev := gs1.SpecTable(0)
	for _, s := range specs {
		name := fmt.Sprintf("table %s, %s", s.Table, s.Carrier)
		if seen[key{s.Table, s.Carrier}] {
			t.Errorf("%s: repeated row", name)
		}
		seen[key{s.Table, s.Carrier}] = true
		tables[s.Table] = true
		if s.Table < prev {
			t.Errorf("%s: rows are not in the order of the tables", name)
		}
		prev = s.Table
		if s.Table.Section() == "" || s.Table.String() == "unknown table" || s.Carrier.String() == "unknown carrier" {
			t.Errorf("%s: no name or section", name)
		}
		if !(s.MinX > 0) || s.MaxX < s.MinX {
			t.Errorf("%s: X-dimensions %v–%v", name, s.MinX, s.MaxX)
		}
		if s.Table == gs1.SST13 {
			if s.TargetX != 0 {
				t.Errorf("%s: table 13 has no target X-dimension", name)
			}
		} else if s.TargetX < s.MinX || s.TargetX > s.MaxX {
			t.Errorf("%s: target %v outside %v–%v", name, s.TargetX, s.MinX, s.MaxX)
		}
		h := [3]float64{s.MinHeightAtMinX, s.MinHeightAtTargetX, s.MinHeightAtMaxX}
		if s.Carrier.Linear() {
			if !(h[0] >= 5.08) || h[1] < h[0] || h[2] < h[1] {
				t.Errorf("%s: heights %v", name, h)
			}
		} else if h != [3]float64{} {
			t.Errorf("%s: a 2D symbol with heights %v", name, h)
		}
		if q := quiet[s.Carrier]; s.QuietLeft != q[0] || s.QuietRight != q[1] {
			t.Errorf("%s: quiet zones %dX and %dX, want %v", name, s.QuietLeft, s.QuietRight, q)
		}
		if !quality.MatchString(s.Quality) {
			t.Errorf("%s: quality %q", name, s.Quality)
		}
		if got, ok := gs1.LookupSymbolSpec(s.Table, s.Carrier); !ok || got != s {
			t.Errorf("%s: LookupSymbolSpec returns %+v, %v", name, got, ok)
		}
	}
	if len(tables) != int(gs1.SST13) {
		t.Errorf("%d tables have rows, want %d", len(tables), int(gs1.SST13))
	}
	// Zwracana lista jest kopią.
	specs[0].MinX = 99
	if gs1.SymbolSpecs()[0].MinX == 99 {
		t.Error("SymbolSpecs returns the table itself, not a copy")
	}
}

// REQ: GS1-010
func TestLookupSymbolSpec(t *testing.T) {
	s, ok := gs1.LookupSymbolSpec(gs1.SST6, gs1.GS1DataMatrix)
	want := gs1.SymbolSpec{Table: gs1.SST6, Carrier: gs1.GS1DataMatrix, MinX: 0.254, TargetX: 0.380, MaxX: 0.990, QuietLeft: 1, QuietRight: 1, Quality: "1.5/08/660"}
	if !ok || s != want {
		t.Errorf("table 6, GS1 DataMatrix: %+v, %v", s, ok)
	}
	s, ok = gs1.LookupSymbolSpec(gs1.SST5, gs1.GS1128)
	want = gs1.SymbolSpec{Table: gs1.SST5, Carrier: gs1.GS1128, MinX: 0.495, TargetX: 0.495, MaxX: 0.940,
		MinHeightAtMinX: 31.75, MinHeightAtTargetX: 31.75, MinHeightAtMaxX: 31.75, QuietLeft: 10, QuietRight: 10, Quality: "1.5/10/660"}
	if !ok || s != want {
		t.Errorf("table 5, GS1-128: %+v, %v", s, ok)
	}
	// Tablica 6 nie dopuszcza kodu QR, tablica 5 symboli EAN, tablica 2 symbolu EAN-8.
	for _, c := range []struct {
		t gs1.SpecTable
		c gs1.Carrier
	}{{gs1.SST6, gs1.GS1QRCode}, {gs1.SST5, gs1.EAN13}, {gs1.SST2, gs1.EAN8}, {0, gs1.EAN13}, {gs1.SST1, 0}, {99, 99}} {
		if s, ok := gs1.LookupSymbolSpec(c.t, c.c); ok {
			t.Errorf("table %s, %s: found %+v", c.t, c.c, s)
		}
	}
	if got := gs1.SST7MedicalInk.String() + " / " + gs1.SST7MedicalInk.Section() + " / " + gs1.DataMatrixURI.String(); got != "7 (medical devices, ink based) / 5.12.3.7 / Data Matrix (GS1 Digital Link URI)" {
		t.Errorf("names: %q", got)
	}
	if gs1.SpecTable(0).String() != "unknown table" || gs1.SpecTable(99).Section() != "" || gs1.Carrier(0).String() != "unknown carrier" {
		t.Error("names of unknown values")
	}
	if !gs1.GS1128.Linear() || !gs1.EAN13.Linear() || gs1.GS1DataMatrix.Linear() || gs1.QRCodeURI.Linear() || gs1.Carrier(0).Linear() {
		t.Error("Linear")
	}
}

func spec(t *testing.T, table gs1.SpecTable, c gs1.Carrier) gs1.SymbolSpec {
	t.Helper()
	s, ok := gs1.LookupSymbolSpec(table, c)
	if !ok {
		t.Fatalf("no row for table %s, %s", table, c)
	}
	return s
}

// REQ: GS1-011
func TestSymbolSpecCheck(t *testing.T) {
	heights := []struct {
		table   gs1.SpecTable
		carrier gs1.Carrier
		x, want float64
	}{
		{gs1.SST1, gs1.EAN13, 0.264, 18.28},
		{gs1.SST1, gs1.EAN13, 0.330, 22.85},
		{gs1.SST1, gs1.EAN13, 0.495, 34.275}, // w połowie między wymiarem docelowym i największym
		{gs1.SST1, gs1.EAN13, 0.660, 45.70},
		{gs1.SST1, gs1.EAN13, 0.1, 18.28}, // poza zakresem: najbliższa wartość tablicy
		{gs1.SST1, gs1.EAN13, 2, 45.70},
		{gs1.SST6, gs1.EAN13, 0.170, 18.28},
		{gs1.SST6, gs1.EAN13, 0.250, 20.565},
		{gs1.SST2, gs1.EAN13, 0.5775, 39.99}, // wymiar docelowy równy największemu
		{gs1.SST2, gs1.GS1128, 0.7, 31.75},
		{gs1.SST13, gs1.GS1128, 0.7, 12.70},
		{gs1.SST2, gs1.GS1DataMatrix, 1, 0},
	}
	for _, c := range heights {
		if got := spec(t, c.table, c.carrier).MinHeight(c.x); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("table %s, %s: MinHeight(%v) = %v, want %v", c.table, c.carrier, c.x, got, c.want)
		}
	}
	checks := []struct {
		table   gs1.SpecTable
		carrier gs1.Carrier
		x, h    float64
		ok      bool
	}{
		{gs1.SST6, gs1.GS1128, 0.170, 12.70, true},
		{gs1.SST6, gs1.GS1128, 0.495, 40, true},
		{gs1.SST6, gs1.GS1128, 0.169, 12.70, false},
		{gs1.SST6, gs1.GS1128, 0.496, 12.70, false},
		{gs1.SST6, gs1.GS1128, 0.250, 12.69, false},
		{gs1.SST6, gs1.GS1128, 0.250, math.NaN(), false},
		{gs1.SST6, gs1.GS1128, math.NaN(), 12.70, false},
		{gs1.SST1, gs1.EAN13, 0.330, 22.85, true},
		{gs1.SST1, gs1.EAN13, 0.495, 34, false},
		{gs1.SST6, gs1.GS1DataMatrix, 0.254, 0, true}, // wysokość symbolu 2D nie jest sprawdzana
		{gs1.SST6, gs1.GS1DataMatrix, 0.990, math.NaN(), true},
		{gs1.SST6, gs1.GS1DataMatrix, 0.253, 0, false},
		{gs1.SST6, gs1.GS1DataMatrix, 1, 0, false},
		{gs1.SST6, gs1.GS1DataMatrix, math.Inf(1), 0, false},
	}
	for _, c := range checks {
		err := spec(t, c.table, c.carrier).Check(c.x, c.h)
		if c.ok != (err == nil) {
			t.Errorf("table %s, %s: Check(%v, %v) = %v", c.table, c.carrier, c.x, c.h, err)
		}
		if err != nil && !errors.Is(err, &barcode.Error{Code: barcode.InvalidOption}) {
			t.Errorf("table %s, %s: Check(%v, %v) returns %v, want code invalid-option", c.table, c.carrier, c.x, c.h, err)
		}
	}
}

// REQ: GS1-012
func TestSymbolSpecFitX(t *testing.T) {
	cases := []struct {
		table   gs1.SpecTable
		carrier gs1.Carrier
		dpi     float64
		x       float64
		dots    int
		ok      bool
	}{
		{gs1.SST1, gs1.EAN13, 203, 0.375369, 3, true},
		{gs1.SST1, gs1.EAN13, 300, 0.338667, 4, true},
		{gs1.SST1, gs1.EAN13, 600, 0.338667, 8, true},
		{gs1.SST6, gs1.GS1DataMatrix, 203, 0.375369, 3, true},
		{gs1.SST6, gs1.GS1DataMatrix, 300, 0.338667, 4, true}, // 4 kropki (0,339) są bliżej 0,380 niż 5 (0,423)
		{gs1.SST7MedicalA, gs1.GS1DataMatrix, 203, 0.250246, 2, true},
		{gs1.SST4, gs1.ITF14, 203, 0.375369, 3, true},          // 4 kropki to 0,500 mm, ponad największy wymiar
		{gs1.SST9, gs1.GS1128, 203, 0.250246, 2, true},         // 2 kropki to 0,2502 mm, tuż nad najmniejszym
		{gs1.SST9, gs1.GS1128, 25.4, 0, 0, false},              // kropka 1 mm
		{gs1.SST1, gs1.EAN13, 30, 0, 0, false},                 // kropka 0,847 mm
		{gs1.SST13, gs1.GS1DataMatrix, 203, 0.500493, 4, true}, // bez wymiaru docelowego: najwęższy
		{gs1.SST5, gs1.GS1128, 0, 0, 0, false},
		{gs1.SST5, gs1.GS1128, -300, 0, 0, false},
		{gs1.SST5, gs1.GS1128, math.NaN(), 0, 0, false},
		{gs1.SST5, gs1.GS1128, math.Inf(1), 0, 0, false},
	}
	for _, c := range cases {
		s := spec(t, c.table, c.carrier)
		x, dots, ok := s.FitX(c.dpi)
		if ok != c.ok || dots != c.dots || math.Abs(x-c.x) > 1e-9 {
			t.Errorf("table %s, %s: FitX(%v) = %v, %d, %v; want %v, %d, %v", c.table, c.carrier, c.dpi, x, dots, ok, c.x, c.dots, c.ok)
		}
		if ok && s.Check(x, 1000) != nil {
			t.Errorf("table %s, %s: FitX(%v) = %v does not pass Check", c.table, c.carrier, c.dpi, x)
		}
	}
	// Dla każdego wiersza i typowych rozdzielczości wynik mieści się w zakresie i jest całkowitą liczbą kropek.
	for _, s := range gs1.SymbolSpecs() {
		for _, dpi := range []float64{203, 300, 406, 600, 1200} {
			x, dots, ok := s.FitX(dpi)
			if !ok {
				continue
			}
			if s.Check(x, 1000) != nil || math.Abs(x-float64(dots)*25.4/dpi) > 1e-6 {
				t.Errorf("table %s, %s at %v dpi: %v mm, %d dots", s.Table, s.Carrier, dpi, x, dots)
			}
		}
	}
}

// REQ: GS1-013
func TestEncodersMeetQuietZones(t *testing.T) {
	element, err := gs1.Parse("(01)09506000134352(10)AB-12")
	if err != nil {
		t.Fatal(err)
	}
	uri := []byte("https://id.gs1.org/01/09506000134352")
	symbols := map[gs1.Carrier]func() (*barcode.Symbol, error){
		gs1.EAN13:         func() (*barcode.Symbol, error) { return linear.EAN13([]byte("590123412345"), linear.Options{}) },
		gs1.EAN8:          func() (*barcode.Symbol, error) { return linear.EAN8([]byte("5512345"), linear.Options{}) },
		gs1.UPCA:          func() (*barcode.Symbol, error) { return linear.UPCA([]byte("03600029145"), linear.Options{}) },
		gs1.ITF14:         func() (*barcode.Symbol, error) { return linear.ITF14([]byte("0950600013435"), linear.Options{}) },
		gs1.GS1128:        func() (*barcode.Symbol, error) { return linear.GS1128(element, linear.Options{}) },
		gs1.GS1DataMatrix: func() (*barcode.Symbol, error) { return datamatrix.Encode(element, datamatrix.Options{GS1: true}) },
		gs1.GS1QRCode:     func() (*barcode.Symbol, error) { return qr.Encode(element, qr.Options{GS1: true}) },
		gs1.DataMatrixURI: func() (*barcode.Symbol, error) { return datamatrix.Encode(uri, datamatrix.Options{}) },
		gs1.QRCodeURI:     func() (*barcode.Symbol, error) { return qr.Encode(uri, qr.Options{}) },
	}
	checked := 0
	for _, s := range gs1.SymbolSpecs() {
		sym, err := symbols[s.Carrier]()
		if err != nil {
			t.Fatalf("%s: %v", s.Carrier, err)
		}
		if sym.QuietLeft < s.QuietLeft || sym.QuietRight < s.QuietRight {
			t.Errorf("table %s, %s: encoder gives quiet zones %d and %d modules, the table asks for %dX and %dX",
				s.Table, s.Carrier, sym.QuietLeft, sym.QuietRight, s.QuietLeft, s.QuietRight)
		}
		if !s.Carrier.Linear() && (sym.QuietTop < s.QuietLeft || sym.QuietBottom < s.QuietLeft) {
			t.Errorf("table %s, %s: encoder gives quiet zones %d and %d modules above and below, the table asks for %dX",
				s.Table, s.Carrier, sym.QuietTop, sym.QuietBottom, s.QuietLeft)
		}
		checked++
	}
	if checked != 70 {
		t.Errorf("checked %d rows", checked)
	}
}

func ExampleLookupSymbolSpec() {
	// A healthcare label (table 6) with a GS1 DataMatrix, printed on a 300 dpi thermal printer.
	spec, _ := gs1.LookupSymbolSpec(gs1.SST6, gs1.GS1DataMatrix)
	x, dots, _ := spec.FitX(300)
	fmt.Printf("X-dimension %.3f–%.3f mm, target %.3f mm\n", spec.MinX, spec.MaxX, spec.TargetX)
	fmt.Printf("at 300 dpi: %d dots = %.3f mm\n", dots, x)
	fmt.Println(spec.Check(0.2, 0))
	// Output:
	// X-dimension 0.254–0.990 mm, target 0.380 mm
	// at 300 dpi: 4 dots = 0.339 mm
	// gobarcodego: gs1: X-dimension 0.200 mm is outside 0.254–0.990 mm of symbol specification table 6 for GS1 DataMatrix (invalid-option)
}
