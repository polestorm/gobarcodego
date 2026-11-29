package gs1

import (
	"fmt"
	"math"

	"github.com/polestorm/gobarcodego/barcode"
)

// SymbolSpecRelease is the release of the GS1 General Specifications the symbol specification tables of this
// package are taken from (section 5.12.3, ratified January 2026).
const SymbolSpecRelease = "26.0"

// Carrier is a kind of barcode named in the GS1 symbol specification tables. Only the kinds this module
// encodes are listed.
type Carrier int

const (
	// EAN13 is the EAN-13 symbol (linear.EAN13).
	EAN13 Carrier = iota + 1
	// EAN8 is the EAN-8 symbol (linear.EAN8).
	EAN8
	// UPCA is the UPC-A symbol (linear.UPCA).
	UPCA
	// ITF14 is the ITF-14 symbol (linear.ITF14).
	ITF14
	// GS1128 is the GS1-128 symbol (linear.GS1128).
	GS1128
	// GS1DataMatrix is Data Matrix ECC 200 carrying a GS1 element string (datamatrix.Encode with the GS1
	// option).
	GS1DataMatrix
	// GS1QRCode is QR Code carrying a GS1 element string (qr.Encode with the GS1 option).
	GS1QRCode
	// DataMatrixURI is Data Matrix ECC 200 carrying a GS1 Digital Link URI.
	DataMatrixURI
	// QRCodeURI is QR Code carrying a GS1 Digital Link URI.
	QRCodeURI
)

var carrierNames = [...]string{
	EAN13: "EAN-13", EAN8: "EAN-8", UPCA: "UPC-A", ITF14: "ITF-14", GS1128: "GS1-128",
	GS1DataMatrix: "GS1 DataMatrix", GS1QRCode: "GS1 QR Code",
	DataMatrixURI: "Data Matrix (GS1 Digital Link URI)", QRCodeURI: "QR Code (GS1 Digital Link URI)",
}

// String returns the name the GS1 General Specifications use for the carrier.
func (c Carrier) String() string {
	if c < 1 || int(c) >= len(carrierNames) {
		return "unknown carrier"
	}
	return carrierNames[c]
}

// Linear reports whether the carrier is a linear symbol, which has a minimum bar height.
func (c Carrier) Linear() bool { return c >= EAN13 && c <= GS1128 }

// SpecTable selects a GS1 symbol specification table, or the part of one that applies to one use. The
// application standards in section 2 of the GS1 General Specifications say which table governs a given use.
type SpecTable int

const (
	// SST1 is table 1: trade items scanned in general retail POS and not general distribution.
	SST1 SpecTable = iota + 1
	// SST1Addendum1 is table 1 addendum 1: 2D symbols carrying AI (8200) next to the retail POS symbol.
	SST1Addendum1
	// SST1Addendum2 is table 1 addendum 2: 2D symbols on retail consumer trade items scanned at POS.
	SST1Addendum2
	// SST2 is table 2: trade items scanned in general distribution only.
	SST2
	// SST3 is table 3: trade items scanned at general retail POS and general distribution.
	SST3
	// SST3Addendum1 is table 3 addendum 1: 2D symbols on trade items scanned at POS and in general
	// distribution.
	SST3Addendum1
	// SST4 is table 4: trade items not scanned at POS, in general distribution or in regulated healthcare.
	SST4
	// SST5 is table 5: logistic units scanned in general distribution.
	SST5
	// SST6 is table 6: regulated healthcare non-retail consumer trade items not scanned in general
	// distribution.
	SST6
	// SST7 is table 7, direct part marking of items other than medical devices.
	SST7
	// SST7MedicalInk is table 7, ink-based direct part marking of medical devices such as small medical or
	// surgical instruments.
	SST7MedicalInk
	// SST7MedicalA is table 7, direct part marking A (connected modules, e.g. laser or chemical etching) of
	// medical devices.
	SST7MedicalA
	// SST7MedicalB is table 7, direct part marking B (non-connected modules, e.g. dot peen) of small medical
	// or surgical instruments.
	SST7MedicalB
	// SST8 is table 8: trade items scanned in retail or non-retail pharmacy and general distribution.
	SST8
	// SST9 is table 9: the GS1 keys GDTI, GRAI, GIAI and GLN.
	SST9
	// SST10 is table 10: regulated healthcare retail consumer trade items not scanned in general
	// distribution.
	SST10
	// SST11 is table 11: GSRNs.
	SST11
	// SST12UnitPack is table 12, tobacco trade items at unit pack level (EU 2018/574). The regulation asks
	// for QR Code with error correction level H.
	SST12UnitPack
	// SST12Grouping is table 12, tobacco trade item groupings (EU 2018/574).
	SST12Grouping
	// SST12LogisticUnit is table 12, tobacco logistic units (EU 2018/574).
	SST12LogisticUnit
	// SST13 is table 13: durable labelling and durable marking enabling long distance scanning. The table
	// gives no target X-dimension.
	SST13
)

var specTables = [...]struct{ name, section string }{
	SST1:              {"1", "5.12.3.1"},
	SST1Addendum1:     {"1 addendum 1", "5.12.3.1"},
	SST1Addendum2:     {"1 addendum 2", "5.12.3.1"},
	SST2:              {"2", "5.12.3.2"},
	SST3:              {"3", "5.12.3.3"},
	SST3Addendum1:     {"3 addendum 1", "5.12.3.3"},
	SST4:              {"4", "5.12.3.4"},
	SST5:              {"5", "5.12.3.5"},
	SST6:              {"6", "5.12.3.6"},
	SST7:              {"7 (items other than medical devices)", "5.12.3.7"},
	SST7MedicalInk:    {"7 (medical devices, ink based)", "5.12.3.7"},
	SST7MedicalA:      {"7 (medical devices, direct part marking A)", "5.12.3.7"},
	SST7MedicalB:      {"7 (medical devices, direct part marking B)", "5.12.3.7"},
	SST8:              {"8", "5.12.3.8"},
	SST9:              {"9", "5.12.3.9"},
	SST10:             {"10", "5.12.3.10"},
	SST11:             {"11", "5.12.3.11"},
	SST12UnitPack:     {"12 (unit packs)", "5.12.3.12"},
	SST12Grouping:     {"12 (trade item groupings)", "5.12.3.12"},
	SST12LogisticUnit: {"12 (logistic units)", "5.12.3.12"},
	SST13:             {"13", "5.12.3.13"},
}

// String returns the number of the table as the GS1 General Specifications write it, with the part of the
// table in brackets where a table has several, for example "7 (medical devices, ink based)".
func (t SpecTable) String() string {
	if t < 1 || int(t) >= len(specTables) {
		return "unknown table"
	}
	return specTables[t].name
}

// Section returns the section of the GS1 General Specifications that holds the table, for example
// "5.12.3.6".
func (t SpecTable) Section() string {
	if t < 1 || int(t) >= len(specTables) {
		return ""
	}
	return specTables[t].section
}

// SymbolSpec is one row of a GS1 symbol specification table: the sizes at which one kind of symbol may be
// printed for one use. Lengths are in millimetres.
//
// The rows are the tables themselves. The exceptions the footnotes allow (a smaller X-dimension for on-demand
// printing or for items too small for the symbol, truncated bars, a larger maximum for location marking) are
// not applied; a caller relying on one of them compares the fields directly.
type SymbolSpec struct {
	Table   SpecTable
	Carrier Carrier
	// MinX, TargetX and MaxX are the smallest, target and largest X-dimension: the width of one module.
	// TargetX is 0 where the table gives none (table 13).
	MinX, TargetX, MaxX float64
	// MinHeightAtMinX, MinHeightAtTargetX and MinHeightAtMaxX are the smallest bar heights of a linear
	// symbol printed at MinX, TargetX and MaxX, without the human-readable interpretation and without the
	// bearer bars of ITF-14. They are 0 for 2D symbols, whose height follows from the X-dimension and the
	// data.
	MinHeightAtMinX, MinHeightAtTargetX, MinHeightAtMaxX float64
	// QuietLeft and QuietRight are the quiet zones in multiples of X. For a 2D symbol both hold the quiet
	// zone required on all four sides.
	QuietLeft, QuietRight int
	// Quality is the minimum quality specification as grade/aperture/wavelength, for example "1.5/06/660".
	// "0.8X" as the aperture (table 13) stands for 80 % of the chosen X-dimension.
	Quality string
}

const (
	dpmA = "DPM1.5/04-12/650/(45Q|30Q|30T|30S|90)"
	dpmB = "DPM1.5/08-20/650/(45Q|30Q|30T|30S|90)"
)

// Tablice 5-44 … 5-59 z GS1 General Specifications, wydanie 26.0 (styczeń 2026), rozdział 5.12.3. Przepisane
// ręcznie z dokumentu PDF; wymiary w milimetrach tak, jak w tablicach. Wiersze symbolik, których moduł nie
// koduje (UPC-E, GS1 DataBar, składniki Composite, GS1 DotCode, dodatki +2 i +5), są pominięte. Test
// TestSymbolSpecInches porównuje każdy wymiar z osobno przepisaną wartością w calach.
var symbolSpecs = []SymbolSpec{
	// Tablica 1.
	{SST1, EAN13, 0.264, 0.330, 0.660, 18.28, 22.85, 45.70, 11, 7, "1.5/06/660"},
	{SST1, EAN8, 0.264, 0.330, 0.660, 14.58, 18.23, 36.46, 7, 7, "1.5/06/660"},
	{SST1, UPCA, 0.264, 0.330, 0.660, 18.28, 22.85, 45.70, 9, 9, "1.5/06/660"},
	{SST1Addendum1, GS1DataMatrix, 0.396, 0.495, 0.743, 0, 0, 0, 1, 1, "1.5/12/660"},
	{SST1Addendum1, GS1QRCode, 0.396, 0.495, 0.743, 0, 0, 0, 4, 4, "1.5/12/660"},
	{SST1Addendum2, GS1DataMatrix, 0.396, 0.495, 0.990, 0, 0, 0, 1, 1, "1.5/12/660"},
	{SST1Addendum2, DataMatrixURI, 0.396, 0.495, 0.990, 0, 0, 0, 1, 1, "1.5/12/660"},
	{SST1Addendum2, QRCodeURI, 0.396, 0.495, 0.990, 0, 0, 0, 4, 4, "1.5/12/660"},
	// Tablica 2.
	{SST2, EAN13, 0.495, 0.660, 0.660, 34.28, 45.70, 45.70, 11, 7, "1.5/10/660"},
	{SST2, UPCA, 0.495, 0.660, 0.660, 34.28, 45.70, 45.70, 9, 9, "1.5/10/660"},
	{SST2, ITF14, 0.495, 0.495, 1.016, 31.75, 31.75, 31.75, 10, 10, "1.5/10/660"},
	{SST2, GS1128, 0.495, 0.495, 1.016, 31.75, 31.75, 31.75, 10, 10, "1.5/10/660"},
	{SST2, GS1DataMatrix, 0.743, 0.743, 1.50, 0, 0, 0, 1, 1, "1.5/20/660"},
	{SST2, GS1QRCode, 0.743, 0.743, 1.50, 0, 0, 0, 4, 4, "1.5/20/660"},
	// Tablica 3.
	{SST3, EAN13, 0.495, 0.660, 0.660, 34.28, 45.70, 45.70, 11, 7, "1.5/06/660"},
	{SST3, EAN8, 0.495, 0.660, 0.660, 27.35, 36.46, 36.46, 7, 7, "1.5/06/660"},
	{SST3, UPCA, 0.495, 0.660, 0.660, 34.28, 45.70, 45.70, 9, 9, "1.5/06/660"},
	{SST3Addendum1, GS1DataMatrix, 0.743, 0.990, 0.990, 0, 0, 0, 1, 1, "1.5/20/660"},
	{SST3Addendum1, DataMatrixURI, 0.743, 0.990, 0.990, 0, 0, 0, 1, 1, "1.5/20/660"},
	{SST3Addendum1, QRCodeURI, 0.743, 0.990, 0.990, 0, 0, 0, 4, 4, "1.5/20/660"},
	// Tablica 4.
	{SST4, EAN13, 0.264, 0.330, 0.660, 18.28, 22.85, 45.70, 11, 7, "1.5/06/660"},
	{SST4, EAN8, 0.264, 0.330, 0.660, 14.58, 18.23, 36.46, 7, 7, "1.5/06/660"},
	{SST4, UPCA, 0.264, 0.330, 0.660, 18.28, 22.85, 45.70, 9, 9, "1.5/06/660"},
	{SST4, ITF14, 0.250, 0.495, 0.495, 12.70, 12.70, 12.70, 10, 10, "1.5/06/660"},
	{SST4, GS1128, 0.250, 0.495, 0.495, 12.70, 12.70, 12.70, 10, 10, "1.5/06/660"},
	{SST4, GS1DataMatrix, 0.375, 0.495, 0.990, 0, 0, 0, 1, 1, "1.5/08/660"},
	{SST4, GS1QRCode, 0.375, 0.495, 0.990, 0, 0, 0, 4, 4, "1.5/08/660"},
	// Tablica 5.
	{SST5, GS1128, 0.495, 0.495, 0.940, 31.75, 31.75, 31.75, 10, 10, "1.5/10/660"},
	{SST5, GS1DataMatrix, 0.743, 0.743, 1.50, 0, 0, 0, 1, 1, "1.5/20/660"},
	{SST5, GS1QRCode, 0.743, 0.743, 1.50, 0, 0, 0, 4, 4, "1.5/20/660"},
	// Tablica 6.
	{SST6, GS1128, 0.170, 0.495, 0.495, 12.70, 12.70, 12.70, 10, 10, "1.5/06/660"},
	{SST6, GS1DataMatrix, 0.254, 0.380, 0.990, 0, 0, 0, 1, 1, "1.5/08/660"},
	{SST6, EAN13, 0.170, 0.330, 0.660, 18.28, 22.85, 45.70, 11, 7, "1.5/06/660"},
	{SST6, EAN8, 0.170, 0.330, 0.660, 14.58, 18.23, 36.46, 7, 7, "1.5/06/660"},
	{SST6, UPCA, 0.170, 0.330, 0.660, 18.28, 22.85, 45.70, 9, 9, "1.5/06/660"},
	{SST6, ITF14, 0.170, 0.495, 0.495, 12.70, 12.70, 12.70, 10, 10, "1.5/06/660"},
	// Tablica 7.
	{SST7, GS1DataMatrix, 0.254, 0.300, 0.615, 0, 0, 0, 1, 1, "1.5/06/660"},
	{SST7, GS1QRCode, 0.254, 0.300, 0.615, 0, 0, 0, 4, 4, "1.5/06/660"},
	{SST7MedicalInk, GS1DataMatrix, 0.254, 0.300, 0.615, 0, 0, 0, 1, 1, "1.5/08/660"},
	{SST7MedicalA, GS1DataMatrix, 0.100, 0.200, 0.300, 0, 0, 0, 1, 1, dpmA},
	{SST7MedicalB, GS1DataMatrix, 0.200, 0.300, 0.495, 0, 0, 0, 1, 1, dpmB},
	// Tablica 8.
	{SST8, GS1128, 0.495, 0.495, 1.016, 31.75, 31.75, 31.75, 10, 10, "1.5/10/660"},
	{SST8, GS1DataMatrix, 0.750, 0.750, 1.520, 0, 0, 0, 1, 1, "1.5/20/660"},
	{SST8, EAN13, 0.495, 0.660, 0.660, 34.28, 45.70, 45.70, 11, 7, "1.5/10/660"},
	{SST8, EAN8, 0.495, 0.660, 0.660, 27.35, 36.46, 36.46, 7, 7, "1.5/10/660"},
	{SST8, UPCA, 0.495, 0.660, 0.660, 34.28, 45.70, 45.70, 9, 9, "1.5/10/660"},
	{SST8, ITF14, 0.495, 0.495, 1.016, 31.75, 31.75, 31.75, 10, 10, "1.5/10/660"},
	// Tablica 9.
	{SST9, GS1128, 0.250, 0.250, 0.495, 12.70, 12.70, 12.70, 10, 10, "1.5/06/660"},
	{SST9, GS1DataMatrix, 0.375, 0.375, 0.743, 0, 0, 0, 1, 1, "1.5/08/660"},
	{SST9, GS1QRCode, 0.375, 0.375, 0.743, 0, 0, 0, 4, 4, "1.5/08/660"},
	// Tablica 10.
	{SST10, GS1128, 0.264, 0.330, 0.660, 12.70, 12.70, 12.70, 10, 10, "1.5/06/660"},
	{SST10, GS1DataMatrix, 0.396, 0.495, 0.990, 0, 0, 0, 1, 1, "1.5/08/660"},
	{SST10, EAN13, 0.264, 0.330, 0.660, 18.28, 22.85, 45.70, 11, 7, "1.5/06/660"},
	{SST10, EAN8, 0.264, 0.330, 0.660, 14.58, 18.23, 36.46, 7, 7, "1.5/06/660"},
	{SST10, UPCA, 0.264, 0.330, 0.660, 18.28, 22.85, 45.70, 9, 9, "1.5/06/660"},
	{SST10, ITF14, 0.264, 0.330, 0.660, 12.70, 12.70, 12.70, 10, 10, "1.5/06/660"},
	// Tablica 11.
	{SST11, GS1128, 0.170, 0.250, 0.495, 12.70, 12.70, 12.70, 10, 10, "1.5/05/660"},
	{SST11, GS1DataMatrix, 0.254, 0.380, 0.495, 0, 0, 0, 1, 1, "1.5/08/660"},
	{SST11, GS1QRCode, 0.254, 0.380, 0.495, 0, 0, 0, 4, 4, "1.5/08/660"},
	// Tablica 12.
	{SST12UnitPack, GS1DataMatrix, 0.380, 0.380, 0.990, 0, 0, 0, 1, 1, "3.5/08/660"},
	{SST12UnitPack, GS1QRCode, 0.380, 0.380, 0.990, 0, 0, 0, 4, 4, "3.5/08/660"},
	{SST12Grouping, GS1DataMatrix, 0.750, 0.750, 1.520, 0, 0, 0, 1, 1, "3.5/20/660"},
	{SST12Grouping, GS1QRCode, 0.750, 0.750, 1.520, 0, 0, 0, 4, 4, "3.5/20/660"},
	{SST12Grouping, GS1128, 0.495, 0.495, 1.016, 31.75, 31.75, 31.75, 10, 10, "3.5/10/660"},
	{SST12LogisticUnit, GS1DataMatrix, 0.750, 0.750, 1.520, 0, 0, 0, 1, 1, "3.5/20/660"},
	{SST12LogisticUnit, GS1QRCode, 0.750, 0.750, 1.520, 0, 0, 0, 4, 4, "3.5/20/660"},
	{SST12LogisticUnit, GS1128, 0.495, 0.495, 0.940, 31.75, 31.75, 31.75, 10, 10, "3.5/10/660"},
	// Tablica 13 (bez wymiaru docelowego).
	{SST13, GS1DataMatrix, 0.495, 0, 3.50, 0, 0, 0, 1, 1, "1.5/0.8X/660"},
	{SST13, GS1QRCode, 0.495, 0, 3.50, 0, 0, 0, 4, 4, "1.5/0.8X/660"},
	{SST13, GS1128, 0.495, 0, 0.940, 12.70, 12.70, 12.70, 10, 10, "1.5/0.8X/660"},
}

// SymbolSpecs returns every row of the GS1 symbol specification tables for the carriers this module encodes,
// in the order of the tables.
func SymbolSpecs() []SymbolSpec {
	return append([]SymbolSpec(nil), symbolSpecs...)
}

// LookupSymbolSpec returns the row of a symbol specification table for one carrier, and false when the table
// does not allow that carrier.
func LookupSymbolSpec(table SpecTable, carrier Carrier) (SymbolSpec, bool) {
	for _, s := range symbolSpecs {
		if s.Table == table && s.Carrier == carrier {
			return s, true
		}
	}
	return SymbolSpec{}, false
}

// Dopuszczalna niedokładność porównań: render zaokrągla wymiar modułu do sześciu miejsc.
const specEpsilon = 1e-6

// MinHeight returns the smallest bar height in millimetres for a linear symbol printed at X-dimension x. The
// table gives the height at the minimum, target and maximum X-dimension; between them the value is
// interpolated linearly, which is exact where the height is proportional to X (EAN/UPC) or constant, and not
// smaller than either neighbour otherwise. Below MinX and above MaxX the nearest table value is returned. For
// a 2D symbol the result is 0.
func (s SymbolSpec) MinHeight(x float64) float64 {
	type point struct{ x, h float64 }
	pts := []point{{s.MinX, s.MinHeightAtMinX}}
	if s.TargetX > s.MinX && s.TargetX < s.MaxX {
		pts = append(pts, point{s.TargetX, s.MinHeightAtTargetX})
	}
	pts = append(pts, point{s.MaxX, s.MinHeightAtMaxX})
	if !(x > pts[0].x) {
		return pts[0].h
	}
	for i := 1; i < len(pts); i++ {
		if x <= pts[i].x {
			a, b := pts[i-1], pts[i]
			return a.h + (b.h-a.h)*(x-a.x)/(b.x-a.x)
		}
	}
	return pts[len(pts)-1].h
}

// Check reports whether a symbol printed with X-dimension x and, for a linear symbol, bars of the given
// height (both in millimetres) is within the row: x between MinX and MaxX and the bars not lower than
// MinHeight(x). barHeight is ignored for 2D symbols. The error is a *barcode.Error with the code
// barcode.InvalidOption.
func (s SymbolSpec) Check(x, barHeight float64) error {
	fail := func(format string, args ...any) error {
		return &barcode.Error{Code: barcode.InvalidOption, Message: "gs1: " + fmt.Sprintf(format, args...)}
	}
	if math.IsNaN(x) || x < s.MinX-specEpsilon || x > s.MaxX+specEpsilon {
		return fail("X-dimension %.3f mm is outside %.3f–%.3f mm of symbol specification table %s for %s",
			x, s.MinX, s.MaxX, s.Table, s.Carrier)
	}
	if !s.Carrier.Linear() {
		return nil
	}
	if min := s.MinHeight(x); math.IsNaN(barHeight) || barHeight < min-specEpsilon {
		return fail("bar height %.2f mm is below %.2f mm of symbol specification table %s for %s at X-dimension %.3f mm",
			barHeight, min, s.Table, s.Carrier, x)
	}
	return nil
}

// FitX returns the X-dimension a printer of the given resolution (dots per inch) should use: a whole number
// of dots within MinX–MaxX, the one closest to TargetX (the wider of two equally close; the narrowest where
// the table gives no target). The X-dimension is in millimetres, rounded to six decimal places like
// render.Options.ModuleMM. ok is false when no whole number of dots falls in the range.
func (s SymbolSpec) FitX(dpi float64) (x float64, dots int, ok bool) {
	if !(dpi > 0) || math.IsInf(dpi, 0) {
		return 0, 0, false
	}
	dot := 25.4 / dpi
	lo := int(math.Ceil((s.MinX - specEpsilon) / dot))
	hi := int(math.Floor((s.MaxX + specEpsilon) / dot))
	if lo < 1 {
		lo = 1
	}
	if hi < lo {
		return 0, 0, false
	}
	best := lo
	if s.TargetX > 0 {
		best = int(math.Round(s.TargetX / dot)) // przy remisie szerszy moduł: Round zaokrągla połówki w górę
		best = min(max(best, lo), hi)
	}
	return math.Round(float64(best)*dot*1e6) / 1e6, best, true
}
