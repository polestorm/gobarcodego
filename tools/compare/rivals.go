package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"
	"unicode/utf8"

	bbcode128 "github.com/boombuler/barcode/code128"
	bbdm "github.com/boombuler/barcode/datamatrix"
	bbean "github.com/boombuler/barcode/ean"
	bbpdf "github.com/boombuler/barcode/pdf417"
	bbqr "github.com/boombuler/barcode/qr"
	bbitf "github.com/boombuler/barcode/twooffive"
	"github.com/makiuchi-d/gozxing"
	gzdm "github.com/makiuchi-d/gozxing/datamatrix"
	gzdmenc "github.com/makiuchi-d/gozxing/datamatrix/encoder"
	gzoned "github.com/makiuchi-d/gozxing/oned"
	gzqr "github.com/makiuchi-d/gozxing/qrcode"
	gzqrdec "github.com/makiuchi-d/gozxing/qrcode/decoder"
	skip2 "github.com/skip2/go-qrcode"
	yeqown "github.com/yeqown/go-qrcode/v2"
	rscqr "rsc.io/qr"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/render"
)

// Inne biblioteki Go kodujące kody kreskowe, mierzone tym samym korpusem i tymi samymi dekoderami co gobarcodego
// (polecenie rivals, docs/methodology.md). Wołamy tylko ich publiczne API; kodu nie czytamy (docs/provenance.md).
//
// Każda biblioteka dostaje dane jako tekst (wszystkie przyjmują string) i zwraca siatkę modułów. Obraz PNG
// rysuje dla każdej to samo: prostokąt ciemnych modułów ze strefą ciszy wymaganą przez symbolikę, w tej samej
// skali. Mierzymy więc kodowanie, nie rysowanie.

// rival to biblioteka i funkcja, która dla próbki zwraca siatkę modułów.
type rival struct {
	name   string
	module string // ścieżka modułu, do odczytu wersji z go.mod
	grid   func(s gen.Sample) (image.Image, error)
	// symbologies to symboliki, które biblioteka koduje (bez GS1).
	symbologies []gen.Symbology
}

var errUnsupported = errors.New("unsupported")

var rivals = []rival{
	{"boombuler/barcode", "github.com/boombuler/barcode", boombulerGrid,
		[]gen.Symbology{gen.QR, gen.DataMatrix, gen.Code128, gen.EAN13, gen.EAN8, gen.ITF14, gen.PDF417}},
	{"makiuchi-d/gozxing", "github.com/makiuchi-d/gozxing", gozxingGrid,
		[]gen.Symbology{gen.QR, gen.DataMatrix, gen.Code128, gen.EAN13, gen.EAN8, gen.UPCA, gen.ITF14}},
	{"skip2/go-qrcode", "github.com/skip2/go-qrcode", skip2Grid, []gen.Symbology{gen.QR}},
	{"yeqown/go-qrcode", "github.com/yeqown/go-qrcode/v2", yeqownGrid, []gen.Symbology{gen.QR}},
	{"rsc.io/qr", "rsc.io/qr", rscGrid, []gen.Symbology{gen.QR}},
}

func rivalByName(name string) *rival {
	for i := range rivals {
		if rivals[i].name == name {
			return &rivals[i]
		}
	}
	return nil
}

func (r *rival) encodes(sym gen.Symbology) bool {
	for _, s := range r.symbologies {
		if s == sym {
			return true
		}
	}
	return false
}

// rivalSupports: wspólny zakres porównania. Dane GS1 (żadna z bibliotek nie ma ich jako opcji z kontrolą
// składni), prostokątne Data Matrix i wymuszona liczba kolumn PDF417 odpadają; dane muszą być tekstem UTF-8 bez
// znaku NUL, bo biblioteki przyjmują string.
func rivalSupports(r *rival) func(gen.Sample) bool {
	return func(s gen.Sample) bool {
		return r.encodes(s.Symbology) && rivalCommon(s)
	}
}

func rivalCommon(s gen.Sample) bool {
	if s.GS1 || s.Rect || s.Columns != 0 || !utf8.Valid(s.Data) {
		return false
	}
	for _, b := range s.Data {
		if b == 0 {
			return false
		}
	}
	return true
}

// quietZone to strefa ciszy w modułach, którą dostaje obraz każdej biblioteki.
func quietZone(sym gen.Symbology) int {
	switch sym {
	case gen.QR:
		return 4
	case gen.DataMatrix, gen.PDF417:
		return 2
	}
	return 11
}

// gridSymbol zamienia obraz z jednym pikselem na moduł w symbol: prostokąt ciemnych pikseli to symbol (każda
// z mierzonych symbolik ma ciemne moduły na wszystkich czterech krawędziach). Symbol liniowy dostaje 50 wierszy.
func gridSymbol(img image.Image, sym gen.Symbology) (*barcode.Symbol, error) {
	dark := func(x, y int) bool {
		r, g, b, a := img.At(x, y).RGBA()
		return a > 0x7FFF && r+g+b < 3*0x7FFF
	}
	b := img.Bounds()
	x0, y0, x1, y1 := b.Max.X, b.Max.Y, b.Min.X, b.Min.Y
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if dark(x, y) {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x+1), max(y1, y+1)
			}
		}
	}
	if x1 <= x0 {
		return nil, errors.New("the library returned an image without dark modules")
	}
	w, h := x1-x0, y1-y0
	linear := sym != gen.QR && sym != gen.DataMatrix && sym != gen.PDF417
	// Wiersz PDF417 ma u nas 3 moduły wysokości; biblioteka, która zwraca jeden piksel na wiersz, dostaje to samo.
	repeat := 1
	if sym == gen.PDF417 {
		repeat = 3
		for y := y0 + 1; y < y1 && repeat == 3; y++ {
			same := true
			for x := x0; x < x1 && same; x++ {
				same = dark(x, y) == dark(x, y-1)
			}
			if same {
				repeat = 1
			}
		}
	}
	rows := h * repeat
	if linear {
		rows = 50
	}
	out := barcode.New(w, rows, quietZone(sym))
	for y := 0; y < rows; y++ {
		sy := y0 + y/repeat
		if linear {
			sy = y0
		}
		for x := 0; x < w; x++ {
			out.Modules[y*w+x] = dark(x0+x, sy)
		}
	}
	return out, nil
}

// rivalEncoder opakowuje bibliotekę w kształt kodera pomiaru.
func rivalEncoder(r *rival) *encoder {
	return &encoder{
		name:     strings.ReplaceAll(strings.ReplaceAll(r.name, "/", "-"), ".", "-"),
		supports: rivalSupports(r),
		encode: func(s gen.Sample, path string, scale int) error {
			sym, err := rivalSymbol(r, s)
			if err != nil {
				return err
			}
			png, err := render.PNG(sym, scale)
			if err != nil {
				return err
			}
			return os.WriteFile(path, png, 0o600)
		},
	}
}

// rivalSymbol koduje próbkę biblioteką. Panika biblioteki jest błędem kodera.
func rivalSymbol(r *rival, s gen.Sample) (sym *barcode.Symbol, err error) {
	defer func() {
		if p := recover(); p != nil {
			sym, err = nil, fmt.Errorf("panic: %v", p)
		}
	}()
	img, err := r.grid(s)
	if err != nil {
		if refusesSize(err) {
			return nil, errTooLarge
		}
		return nil, err
	}
	return gridSymbol(img, s.Symbology)
}

// refusesSize rozpoznaje odmowę „za dużo danych” po treści błędu: biblioteki nie mają dla niej stałego kodu.
func refusesSize(err error) bool {
	m := strings.ToLower(err.Error())
	for _, part := range []string{"too long", "too large", "too big", "too much", "to large", "capacity", "data too", "overflow", "exceed", "can't find", "cannot find", "no version", "too many", "to much", "unable to fit", "could not match version"} {
		if strings.Contains(m, part) {
			return true
		}
	}
	return false
}

func boombulerGrid(s gen.Sample) (image.Image, error) {
	text := string(s.Data)
	switch s.Symbology {
	case gen.QR:
		level := map[string]bbqr.ErrorCorrectionLevel{"L": bbqr.L, "M": bbqr.M, "Q": bbqr.Q, "H": bbqr.H}[s.Level]
		// Tryb Auto odmawia tekstu spoza Latin-1 („No encoding found”); wtedy tryb Unicode, tak jak zrobiłby
		// to użytkownik biblioteki.
		c, err := bbqr.Encode(text, level, bbqr.Auto)
		if err != nil && !refusesSize(err) {
			return bbqr.Encode(text, level, bbqr.Unicode)
		}
		return c, err
	case gen.DataMatrix:
		return bbdm.Encode(text)
	case gen.Code128:
		return bbcode128.Encode(text)
	case gen.EAN13, gen.EAN8:
		return bbean.Encode(text)
	case gen.ITF14:
		return bbitf.Encode(text, true)
	case gen.PDF417:
		level := byte(2)
		if s.Level != "" {
			level = s.Level[0] - '0'
		}
		return bbpdf.Encode(text, level)
	}
	return nil, errUnsupported
}

// Ustawienia gozxing: poziom korekcji z próbki, zestaw znaków UTF-8 (domyślny to ISO-8859-1), margines 0,
// Data Matrix kwadratowy.
func gozxingGrid(s gen.Sample) (image.Image, error) {
	text := string(s.Data)
	hints := map[gozxing.EncodeHintType]interface{}{gozxing.EncodeHintType_MARGIN: 0}
	var w gozxing.Writer
	var format gozxing.BarcodeFormat
	switch s.Symbology {
	case gen.QR:
		w, format = gzqr.NewQRCodeWriter(), gozxing.BarcodeFormat_QR_CODE
		hints[gozxing.EncodeHintType_ERROR_CORRECTION] = map[string]gzqrdec.ErrorCorrectionLevel{
			"L": gzqrdec.ErrorCorrectionLevel_L, "M": gzqrdec.ErrorCorrectionLevel_M,
			"Q": gzqrdec.ErrorCorrectionLevel_Q, "H": gzqrdec.ErrorCorrectionLevel_H}[s.Level]
		hints[gozxing.EncodeHintType_CHARACTER_SET] = "UTF-8"
	case gen.DataMatrix:
		w, format = gzdm.NewDataMatrixWriter(), gozxing.BarcodeFormat_DATA_MATRIX
		// Próbki wspólnego zakresu proszą o symbol kwadratowy; bez tej wskazówki gozxing wybiera też prostokąty.
		hints[gozxing.EncodeHintType_DATA_MATRIX_SHAPE] = gzdmenc.SymbolShapeHint_FORCE_SQUARE
	case gen.Code128:
		w, format = gzoned.NewCode128Writer(), gozxing.BarcodeFormat_CODE_128
	case gen.EAN13:
		w, format = gzoned.NewEAN13Writer(), gozxing.BarcodeFormat_EAN_13
	case gen.EAN8:
		w, format = gzoned.NewEAN8Writer(), gozxing.BarcodeFormat_EAN_8
	case gen.UPCA:
		w, format = gzoned.NewUPCAWriter(), gozxing.BarcodeFormat_UPC_A
	case gen.ITF14:
		w, format = gzoned.NewITFWriter(), gozxing.BarcodeFormat_ITF
	default:
		return nil, errUnsupported
	}
	m, err := w.Encode(text, format, 0, 0, hints)
	if err != nil {
		return nil, err
	}
	return m, nil
}

var skip2Level = map[string]skip2.RecoveryLevel{"L": skip2.Low, "M": skip2.Medium, "Q": skip2.High, "H": skip2.Highest}

func skip2Grid(s gen.Sample) (image.Image, error) {
	q, err := skip2.New(string(s.Data), skip2Level[s.Level])
	if err != nil {
		return nil, err
	}
	q.DisableBorder = true
	return boolGrid(q.Bitmap()), nil
}

// boolGrid to siatka [wiersz][kolumna] jako obraz.
type boolGrid [][]bool

func (g boolGrid) Bounds() image.Rectangle {
	if len(g) == 0 {
		return image.Rectangle{}
	}
	return image.Rect(0, 0, len(g[0]), len(g))
}

func (g boolGrid) ColorModel() color.Model { return color.GrayModel }

func (g boolGrid) At(x, y int) color.Color {
	if g[y][x] {
		return color.Gray{}
	}
	return color.Gray{Y: 0xFF}
}

// yeqownCapture odbiera macierz z biblioteki yeqown/go-qrcode przez jej interfejs Writer.
type yeqownCapture struct{ grid [][]bool }

func (c *yeqownCapture) Write(mat yeqown.Matrix) error {
	c.grid = make([][]bool, mat.Height())
	for y := range c.grid {
		c.grid[y] = make([]bool, mat.Width())
	}
	mat.Iterate(yeqown.IterDirection_ROW, func(x, y int, v yeqown.QRValue) {
		c.grid[y][x] = v.IsSet()
	})
	return nil
}

func (c *yeqownCapture) Close() error { return nil }

func yeqownGrid(s gen.Sample) (image.Image, error) {
	level := yeqown.ErrorCorrectionMedium
	switch s.Level {
	case "L":
		level = yeqown.ErrorCorrectionLow
	case "Q":
		level = yeqown.ErrorCorrectionQuart
	case "H":
		level = yeqown.ErrorCorrectionHighest
	}
	q, err := yeqown.NewWith(string(s.Data), yeqown.WithErrorCorrectionLevel(level))
	if err != nil {
		return nil, err
	}
	var c yeqownCapture
	if err := q.Save(&c); err != nil {
		return nil, err
	}
	return boolGrid(c.grid), nil
}

var rscLevel = map[string]rscqr.Level{"L": rscqr.L, "M": rscqr.M, "Q": rscqr.Q, "H": rscqr.H}

func rscGrid(s gen.Sample) (image.Image, error) {
	c, err := rscqr.Encode(string(s.Data), rscLevel[s.Level])
	if err != nil {
		return nil, err
	}
	g := make([][]bool, c.Size)
	for y := range g {
		g[y] = make([]bool, c.Size)
		for x := range g[y] {
			g[y][x] = c.Black(x, y)
		}
	}
	return boolGrid(g), nil
}
