package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/datamatrix"
	"github.com/polestorm/gobarcodego/gs1"
	"github.com/polestorm/gobarcodego/linear"
	"github.com/polestorm/gobarcodego/pdf417"
	"github.com/polestorm/gobarcodego/qr"
	"github.com/polestorm/gobarcodego/render"
)

// sheetItem to jeden symbol arkusza próbnego (kryterium K8: wydruk i skan telefonem).
type sheetItem struct {
	name     string
	content  string // treść, którą ma pokazać czytnik
	moduleMM float64
	sym      *barcode.Symbol
}

func must(sym *barcode.Symbol, err error) *barcode.Symbol {
	if err != nil {
		fatal(err)
	}
	return sym
}

// sheetItems: każda symbolika w rozmiarze nominalnym i w najmniejszym, jaki chcemy drukować. Numery GTIN, SSCC
// i GLN pochodzą z zakresu przykładów GS1 (prefiks 952).
func sheetItems() []sheetItem {
	const elements = "(01)09521234500001(17)271231(10)ABC123(21)SN0001"
	data, err := gs1.Parse(elements)
	if err != nil {
		fatal(err)
	}
	const url = "https://example.com/d/F-31/3"
	const pdfText = "EQ-2026-00417; LOT 2026-11/A7; 2027-12-31"
	return []sheetItem{
		{"QR, poziom M", url, 0.5, must(qr.Encode([]byte(url), qr.Options{}))},
		{"QR, poziom M", url, 0.33, must(qr.Encode([]byte(url), qr.Options{}))},
		{"QR, poziom H, polskie znaki (ECI 26)", "Zażółć gęślą jaźń 2026", 0.4, must(qr.Encode([]byte("Zażółć gęślą jaźń 2026"), qr.Options{Level: qr.H}))},
		{"GS1 QR", elements, 0.4, must(qr.Encode(data, qr.Options{GS1: true}))},
		{"GS1 DataMatrix", elements, 0.5, must(datamatrix.Encode(data, datamatrix.Options{GS1: true}))},
		{"GS1 DataMatrix", elements, 0.33, must(datamatrix.Encode(data, datamatrix.Options{GS1: true}))},
		{"GS1 DataMatrix", elements, 0.25, must(datamatrix.Encode(data, datamatrix.Options{GS1: true}))},
		{"Data Matrix prostokątny 12×36", "LOT 2026-11/A7", 0.4, must(datamatrix.Encode([]byte("LOT 2026-11/A7"), datamatrix.Options{Shape: datamatrix.ShapeRectangle}))},
		{"Code 128", "EQ-2026-00417", 0.33, must(linear.Code128([]byte("EQ-2026-00417"), linear.Options{Height: 40}))},
		{"Code 128", "EQ-2026-00417", 0.25, must(linear.Code128([]byte("EQ-2026-00417"), linear.Options{Height: 40}))},
		{"GS1-128", "(01)09521234500001(10)ABC123", 0.33, must(linear.GS1128([]byte("010952123450000110ABC123"), linear.Options{Height: 45}))},
		{"GS1-128", "(01)09521234500001(10)ABC123", 0.25, must(linear.GS1128([]byte("010952123450000110ABC123"), linear.Options{Height: 45}))},
		{"EAN-13, wielkość nominalna", "9521234500018", 0.33, must(linear.EAN13([]byte("952123450001"), linear.Options{}))},
		{"EAN-13, 80%", "9521234500018", 0.264, must(linear.EAN13([]byte("952123450001"), linear.Options{}))},
		{"EAN-8", "95212340", 0.33, must(linear.EAN8([]byte("9521234"), linear.Options{}))},
		{"UPC-A", "036000291452", 0.33, must(linear.UPCA([]byte("03600029145"), linear.Options{}))},
		{"ITF-14 z ramką", "09521234500001", 0.5, must(linear.ITF14([]byte("0952123450000"), linear.Options{}))},
		{"ITF-14 z ramką, wielkość nominalna", "09521234500001", 1.016, must(linear.ITF14([]byte("0952123450000"), linear.Options{}))},
		{"PDF417", pdfText, 0.33, must(pdf417.Encode([]byte(pdfText), pdf417.Options{}))},
		{"PDF417", pdfText, 0.25, must(pdf417.Encode([]byte(pdfText), pdf417.Options{}))},
	}
}

// sheetHTML zwraca arkusz A4: symbole z podpisami i miejscem na wynik skanu.
func sheetHTML(commit string) []byte {
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="pl"><head><meta charset="utf-8"><title>gobarcodego: arkusz próbny</title><style>
@page { size: A4; margin: 12mm }
body { font-family: "DejaVu Sans", "Liberation Sans", sans-serif; font-size: 8pt; margin: 0 }
h1 { font-size: 11pt; margin: 0 0 1mm }
p { margin: 0 0 3mm }
.item { display: inline-block; vertical-align: top; min-width: 86mm; margin: 0 6mm 7mm 0; page-break-inside: avoid }
.item svg { display: block; margin-bottom: 1mm }
.cap { width: 84mm; overflow-wrap: anywhere }
.box { display: inline-block; width: 3mm; height: 3mm; border: 0.2mm solid #000; vertical-align: middle }
</style></head><body>`)
	fmt.Fprintf(&b, "<h1>gobarcodego: arkusz próbny wydruku (K8), commit %s</h1>", html.EscapeString(commit))
	b.WriteString("<p>Wydrukuj w skali 100% (bez dopasowania do strony), zeskanuj każdy symbol telefonem i zaznacz kratkę, " +
		"gdy czytnik pokazał treść z podpisu. Zapisz drukarkę, rozdzielczość, telefon i aplikację.</p>")
	for i, it := range sheetItems() {
		b.WriteString(`<div class="item">`)
		b.Write(render.SVG(it.sym, render.Options{ModuleMM: it.moduleMM}))
		fmt.Fprintf(&b, `<div class="cap"><span class="box"></span> %d. %s, moduł %g mm<br>%s</div></div>`,
			i+1, html.EscapeString(it.name), it.moduleMM, html.EscapeString(it.content))
	}
	b.WriteString("</body></html>")
	return []byte(b.String())
}

// writeSheet zapisuje arkusz jako HTML i, gdy podano program gopdfgo, jako PDF.
func writeSheet(dir string) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fatal(err)
	}
	htmlPath, pdfPath := filepath.Join(dir, "sheet.html"), filepath.Join(dir, "sheet.pdf")
	if err := os.WriteFile(htmlPath, sheetHTML(commit()), 0o644); err != nil {
		fatal(err)
	}
	fmt.Println("wrote", htmlPath)
	if gopdfgoPath == "" || gopdfgoFonts == "" {
		fmt.Println("no PDF: set -gopdfgo and -gopdfgo-fonts")
		return
	}
	if _, stderr, err := run(encodeTimeout, nil, gopdfgoPath, "-quiet", "-fonts", gopdfgoFonts, "-in", htmlPath, "-out", pdfPath); err != nil {
		fatal(fmt.Errorf("gopdfgo: %v: %s", err, firstLine(stderr)))
	}
	fmt.Println("wrote", pdfPath)
}
