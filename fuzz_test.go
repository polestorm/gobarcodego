package gobarcodego

import (
	"bytes"
	"errors"
	"testing"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/datamatrix"
	"github.com/polestorm/gobarcodego/internal/dmtab"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/internal/svgcheck"
	"github.com/polestorm/gobarcodego/internal/verify"
	"github.com/polestorm/gobarcodego/linear"
	"github.com/polestorm/gobarcodego/pdf417"
	"github.com/polestorm/gobarcodego/qr"
	"github.com/polestorm/gobarcodego/render"
)

// fuzzTarget koduje dane w jednej symbolice z opcjami wyprowadzonymi z opt i sprawdza wynik: koder nie panikuje,
// a symbol odczytany przez własny dekoder macierzy (internal/verify) daje te same dane albo koder zwraca jawny
// błąd (kryterium K5).
type fuzzTarget struct {
	name string
	run  func(t *testing.T, data []byte, opt uint32)
}

// fuzzTargets: każda symbolika dopisuje tu swój cel razem z koderem (etapy 2–4 w docs/roadmap.md) i wyrocznią
// (etap 7).
var fuzzTargets = []fuzzTarget{
	{"qr", fuzzQR}, {"datamatrix", fuzzDataMatrix},
	{"code128", fuzzLinear(linear.Code128, verify.Code128, 10, 10, false, false)},
	{"gs1-128", fuzzLinear(linear.GS1128, verify.Code128, 10, 10, true, false)},
	{"ean13", fuzzLinear(linear.EAN13, func(s *barcode.Symbol) (*verify.LinearResult, error) { return verify.EAN(s, 11, 7) }, 11, 7, false, true)},
	{"ean8", fuzzLinear(linear.EAN8, func(s *barcode.Symbol) (*verify.LinearResult, error) { return verify.EAN(s, 7, 7) }, 7, 7, false, true)},
	{"upca", fuzzLinear(linear.UPCA, func(s *barcode.Symbol) (*verify.LinearResult, error) { return verify.EAN(s, 9, 9) }, 9, 9, false, true)},
	{"itf14", fuzzLinear(linear.ITF14, verify.ITF14, 10, 10, false, true)},
	{"pdf417", fuzzPDF417},
}

// fuzzLinear buduje cel dla symboliki 1D: opt niesie wysokość i ramkę. Dla symbolik cyfrowych (digits) dane
// mogą być podane bez cyfry kontrolnej, więc odczyt porównujemy z początkiem; UPC-A wraca jako EAN-13 z zerem.
//
// REQ: DET-002 LIN-012
func fuzzLinear(encode func([]byte, linear.Options) (*barcode.Symbol, error), decode func(*barcode.Symbol) (*verify.LinearResult, error),
	quietLeft, quietRight float64, gs1, digits bool) func(t *testing.T, data []byte, opt uint32) {
	return func(t *testing.T, data []byte, opt uint32) {
		o := linear.Options{Height: int(opt&0x7FF) - 8, NoBearer: opt>>11&1 != 0}
		sym, err := encode(data, o)
		if err != nil {
			var e *barcode.Error
			if !errors.As(err, &e) || sym != nil {
				t.Fatalf("error %v (%T) with symbol %v", err, err, sym != nil)
			}
			return
		}
		got, err := decode(sym)
		if err != nil {
			t.Fatalf("%+v %q: %v", o, data, err)
		}
		read := got.Data
		if digits {
			if sym.QuietLeft == 9 {
				read = read[1:] // UPC-A
			}
			read = read[:len(data)]
		}
		if !bytes.Equal(read, data) || got.GS1 != gs1 {
			t.Fatalf("%+v: decoded %q (GS1 %v), want %q", o, got.Data, got.GS1, data)
		}
		svg := render.SVG(sym, render.Options{})
		if v := svgcheck.Check(svg, svgcheck.Expect{QuietLeft: quietLeft, QuietRight: quietRight}); len(v) > 0 {
			t.Fatalf("SVG contract: %v", v)
		}
	}
}

// fuzzQR: opt niesie poziom, wymuszoną wersję i maskę, ECI, GS1 i Shift JIS.
//
// REQ: DET-002 QR-015
func fuzzQR(t *testing.T, data []byte, opt uint32) {
	o := qr.Options{
		Level: qr.Level(opt & 7), Mask: qr.Mask(opt >> 3 & 15), Version: int(opt >> 7 & 63),
		GS1: opt>>13&1 != 0, ShiftJIS: opt>>14&1 != 0,
	}
	switch opt >> 15 & 3 {
	case 1:
		o.ECI = qr.ECINone
	case 2:
		o.ECI = qr.ECI(opt >> 17 % 1100000)
	}
	sym, err := qr.Encode(data, o)
	if err != nil {
		var e *barcode.Error
		if !errors.As(err, &e) || sym != nil {
			t.Fatalf("error %v (%T) with symbol %v", err, err, sym != nil)
		}
		if e.Code == barcode.InvalidData {
			t.Fatalf("QR accepts any bytes, got %v", err)
		}
		return
	}
	got, err := verify.QR(sym)
	if err != nil {
		t.Fatalf("%+v: %v", o, err)
	}
	if !bytes.Equal(got.Data, data) || got.GS1 != o.GS1 {
		t.Fatalf("%+v: decoded %q (GS1 %v), want %q", o, got.Data, got.GS1, data)
	}
	if o.Version != 0 && got.Version != o.Version || o.Mask != qr.MaskAuto && got.Mask != int(o.Mask)-1 {
		t.Fatalf("%+v: decoded version %d mask %d", o, got.Version, got.Mask)
	}
	svg := render.SVG(sym, render.Options{})
	if v := svgcheck.Check(svg, svgcheck.Expect{QuietLeft: 4, QuietRight: 4, QuietTop: 4, QuietBottom: 4}); len(v) > 0 {
		t.Fatalf("SVG contract: %v", v)
	}
}

// fuzzDataMatrix: opt niesie kształt, GS1 i wymuszony rozmiar (co czwarta wartość; indeks spoza tabeli daje
// rozmiar, którego nie ma, czyli błąd opcji).
//
// REQ: DET-002 DM-015
func fuzzDataMatrix(t *testing.T, data []byte, opt uint32) {
	o := datamatrix.Options{Shape: datamatrix.Shape(opt & 3), GS1: opt>>2&1 != 0}
	if opt>>3&3 == 3 {
		if i := int(opt >> 5 & 31); i < len(dmtab.Sizes) {
			o.Rows, o.Columns = dmtab.Sizes[i].Rows, dmtab.Sizes[i].Cols
		} else {
			o.Rows, o.Columns = i, 2*i
		}
	}
	sym, err := datamatrix.Encode(data, o)
	if err != nil {
		var e *barcode.Error
		if !errors.As(err, &e) || sym != nil {
			t.Fatalf("error %v (%T) with symbol %v", err, err, sym != nil)
		}
		if e.Code == barcode.InvalidData {
			t.Fatalf("Data Matrix accepts any bytes, got %v", err)
		}
		return
	}
	got, err := verify.DataMatrix(sym)
	if err != nil {
		t.Fatalf("%+v: %v", o, err)
	}
	if !bytes.Equal(got.Data, data) || got.GS1 != o.GS1 {
		t.Fatalf("%+v: decoded %q (GS1 %v), want %q", o, got.Data, got.GS1, data)
	}
	if o.Rows != 0 && (got.Rows != o.Rows || got.Cols != o.Columns) {
		t.Fatalf("%+v: decoded size %d × %d", o, got.Rows, got.Cols)
	}
	if o.Rows == 0 && (got.Rows == got.Cols) != (o.Shape != datamatrix.ShapeRectangle) && o.Shape != datamatrix.ShapeAny {
		t.Fatalf("%+v: decoded size %d × %d", o, got.Rows, got.Cols)
	}
	svg := render.SVG(sym, render.Options{})
	if v := svgcheck.Check(svg, svgcheck.Expect{QuietLeft: 1, QuietRight: 1, QuietTop: 1, QuietBottom: 1}); len(v) > 0 {
		t.Fatalf("SVG contract: %v", v)
	}
}

// fuzzPDF417: opt niesie poziom korekcji, liczbę wierszy i kolumn, wysokość wiersza i ECI (także wartości spoza
// zakresu, czyli błąd opcji).
//
// REQ: DET-002 PDF-013
func fuzzPDF417(t *testing.T, data []byte, opt uint32) {
	o := pdf417.Options{
		Level: pdf417.Level(opt&15) - 1, Columns: int(opt >> 4 & 31), RowHeight: int(opt >> 9 & 7),
		ECI: pdf417.ECI(opt>>12&3) - 1,
	}
	if opt>>14&1 != 0 {
		o.Rows = int(opt >> 15 & 127)
	}
	if opt>>22&7 == 7 {
		o.ECI = pdf417.ECI(opt >> 12)
	}
	sym, err := pdf417.Encode(data, o)
	if err != nil {
		var e *barcode.Error
		if !errors.As(err, &e) || sym != nil {
			t.Fatalf("error %v (%T) with symbol %v", err, err, sym != nil)
		}
		if e.Code == barcode.InvalidData && len(data) > 0 {
			t.Fatalf("PDF417 accepts any bytes, got %v", err)
		}
		return
	}
	got, err := verify.PDF417(sym)
	if err != nil {
		t.Fatalf("%+v: %v", o, err)
	}
	if !bytes.Equal(got.Data, data) {
		t.Fatalf("%+v: decoded %q, want %q", o, got.Data, data)
	}
	if o.Columns != 0 && got.Cols != o.Columns || o.Rows != 0 && got.Rows != o.Rows || o.Level != pdf417.LevelAuto && got.Level != int(o.Level-pdf417.Level0) ||
		o.RowHeight != 0 && got.RowHeight != o.RowHeight || o.ECI > 0 && got.ECI != int(o.ECI) || o.ECI == pdf417.ECINone && got.ECI != -1 {
		t.Fatalf("%+v: decoded %d rows × %d columns, level %d, row height %d, ECI %d", o, got.Rows, got.Cols, got.Level, got.RowHeight, got.ECI)
	}
	svg := render.SVG(sym, render.Options{})
	if v := svgcheck.Check(svg, svgcheck.Expect{QuietLeft: 2, QuietRight: 2, QuietTop: 2, QuietBottom: 2}); len(v) > 0 {
		t.Fatalf("SVG contract: %v", v)
	}
}

// FuzzEncode to jedyny fuzzer biblioteki: which wybiera symbolikę, opt jej opcje (poziom korekcji, wymuszona
// wersja albo rozmiar, maska, kształt, GS1), data to dane do zakodowania. Ziarna pochodzą z generatora pomiarów,
// po jednym na klasę danych każdej symboliki. Długie przebiegi (K5: 24 h) biegną na Synology, nie na Macu
// (.claude/CLAUDE.md).
func FuzzEncode(f *testing.F) {
	for which, sym := range gen.Symbologies {
		for i := 0; i < 9; i++ {
			s := gen.One(sym, 1, i)
			if len(s.Data) > 300 {
				s.Data = s.Data[:300]
			}
			f.Add(uint8(which), uint32(i), s.Data)
		}
	}
	f.Add(uint8(0), uint32(0), []byte{})
	f.Fuzz(func(t *testing.T, which uint8, opt uint32, data []byte) {
		fuzzTargets[int(which)%len(fuzzTargets)].run(t, data, opt)
	})
}
