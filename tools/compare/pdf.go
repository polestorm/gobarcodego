package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/render"
)

// Kandydat „gobarcodego-pdf” mierzy kryterium K8 (ADR 0001): symbol biblioteki zapisany jako SVG trafia do
// strony HTML, gopdfgo (czarna skrzynka, program z ../gopdfgo) robi z niej PDF, pdftoppm (Poppler) rastruje
// stronę w 300 dpi, a obraz czytają te same dekodery co w K1. Ścieżkę programu gopdfgo podaje opcja -gopdfgo
// albo zmienna GOPDFGO, katalog czcionek (gopdfgo wymaga go zawsze) opcja -gopdfgo-fonts albo GOPDFGO_FONTS.
const pdfCandidateName = "gobarcodego-pdf"

var (
	gopdfgoPath  = os.Getenv("GOPDFGO")
	gopdfgoFonts = os.Getenv("GOPDFGO_FONTS")
)

const pdfDPI = 300

// pdfModuleMM to rozmiar modułu na stronie: wartości z dolnej części zakresów spotykanych na etykietach
// (2D 0,5 mm; 1D 0,33 mm, czyli nominalny moduł EAN-13; ITF-14 0,5 mm). Przy 300 dpi moduł 0,33 mm to 3,9 piksela.
func pdfModuleMM(sym gen.Symbology) float64 {
	switch sym {
	case gen.QR, gen.DataMatrix, gen.ITF14:
		return 0.5
	}
	return 0.33
}

func init() {
	encoders = append(encoders, encoder{pdfCandidateName, candidateSupports, pdfEncode})
}

func mm(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }

// pdfPage zwraca stronę HTML z jednym symbolem i marginesem 5 mm.
func pdfPage(sym *barcode.Symbol, moduleMM float64) []byte {
	w := float64(sym.QuietLeft+sym.Width+sym.QuietRight)*moduleMM + 10
	h := float64(sym.QuietTop+sym.Height+sym.QuietBottom)*moduleMM + 10
	var b strings.Builder
	fmt.Fprintf(&b, "<!DOCTYPE html><html><head><meta charset=\"utf-8\"><style>@page { size: %smm %smm; margin: 5mm } body { margin: 0 } svg { display: block }</style></head><body>",
		mm(w), mm(h))
	b.Write(render.SVG(sym, render.Options{ModuleMM: moduleMM}))
	b.WriteString("</body></html>")
	return []byte(b.String())
}

func pdfEncode(s gen.Sample, path string, scale int) error {
	if gopdfgoPath == "" || gopdfgoFonts == "" {
		return errors.New("the gopdfgo program and its font directory are not set (-gopdfgo and -gopdfgo-fonts, or GOPDFGO and GOPDFGO_FONTS)")
	}
	sym, err := candidateSymbol(s)
	if errors.Is(err, &barcode.Error{Code: barcode.TooLarge}) {
		return errTooLarge
	}
	if err != nil {
		return err
	}
	base := strings.TrimSuffix(path, ".png")
	html, pdf := base+".html", base+".pdf"
	defer os.Remove(html)
	defer os.Remove(pdf)
	if err := os.WriteFile(html, pdfPage(sym, pdfModuleMM(s.Symbology)), 0o600); err != nil {
		return err
	}
	// Strona nie ma tekstu, ale gopdfgo wymaga katalogu czcionek; czcionki nie wpływają na symbol.
	if _, stderr, err := run(encodeTimeout, nil, gopdfgoPath, "-quiet", "-fonts", gopdfgoFonts, "-in", html, "-out", pdf); err != nil {
		return fmt.Errorf("gopdfgo: %v: %s", err, firstLine(stderr))
	}
	if _, stderr, err := run(encodeTimeout, nil, "pdftoppm", "-r", strconv.Itoa(pdfDPI), "-png", "-singlefile", pdf, base); err != nil {
		return fmt.Errorf("pdftoppm: %v: %s", err, firstLine(stderr))
	}
	return nil
}
