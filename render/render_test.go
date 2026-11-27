package render_test

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image/color"
	"image/png"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/qr"
	"github.com/polestorm/gobarcodego/render"
)

func qrSymbol(t *testing.T, i int) *barcode.Symbol {
	t.Helper()
	s := gen.One(gen.QR, 5, i)
	if len(s.Data) > 500 {
		s.Data = s.Data[:500]
	}
	sym, err := qr.Encode(s.Data, qr.Options{ECI: qr.ECINone, GS1: s.GS1})
	if err != nil {
		t.Fatal(err)
	}
	return sym
}

// pattern to mały symbol o znanym układzie do testów zapisu, z różną strefą ciszy z każdej strony.
func pattern() *barcode.Symbol {
	rows := []string{
		"##..#",
		"##..#",
		".#...",
		"....#",
	}
	s := &barcode.Symbol{Width: 5, Height: 4, QuietLeft: 1, QuietRight: 2, QuietTop: 3, QuietBottom: 4}
	for _, row := range rows {
		for _, c := range row {
			s.Modules = append(s.Modules, c == '#')
		}
	}
	return s
}

type svgDoc struct {
	Width   string `xml:"width,attr"`
	Height  string `xml:"height,attr"`
	ViewBox string `xml:"viewBox,attr"`
	Rect    []struct {
		Width  string `xml:"width,attr"`
		Height string `xml:"height,attr"`
		Fill   string `xml:"fill,attr"`
	} `xml:"rect"`
	Path struct {
		Fill string `xml:"fill,attr"`
		D    string `xml:"d,attr"`
	} `xml:"path"`
}

func parseSVG(t *testing.T, svg []byte) svgDoc {
	t.Helper()
	var doc svgDoc
	if err := xml.Unmarshal(svg, &doc); err != nil {
		t.Fatalf("SVG is not XML: %v", err)
	}
	return doc
}

var rectangle = regexp.MustCompile(`^M(\d+) (\d+)h(\d+)v(\d+)h-(\d+)z`)

// REQ: OUT-002
func TestSVGSize(t *testing.T) {
	sym := pattern()
	for _, c := range []struct {
		mm            float64
		width, height string
	}{{0, "8mm", "11mm"}, {0.5, "4mm", "5.5mm"}, {0.33, "2.64mm", "3.63mm"}, {1.0 / 3, "2.666664mm", "3.666663mm"}, {-1, "8mm", "11mm"}} {
		doc := parseSVG(t, render.SVG(sym, render.Options{ModuleMM: c.mm}))
		if doc.Width != c.width || doc.Height != c.height || doc.ViewBox != "0 0 8 11" {
			t.Errorf("module %g mm: width %s height %s viewBox %q", c.mm, doc.Width, doc.Height, doc.ViewBox)
		}
	}
}

// REQ: OUT-003
func TestSVGPathCoversDarkModules(t *testing.T) {
	check := func(sym *barcode.Symbol) {
		doc := parseSVG(t, render.SVG(sym, render.Options{}))
		covered := make([]int, sym.Width*sym.Height)
		d := doc.Path.D
		for d != "" {
			m := rectangle.FindStringSubmatch(d)
			if m == nil {
				t.Fatalf("path is not a list of rectangles at %q", d[:min(len(d), 30)])
			}
			d = d[len(m[0]):]
			var n [5]int
			for i := range n {
				n[i], _ = strconv.Atoi(m[i+1])
			}
			if n[2] != n[4] || n[2] < 1 || n[3] < 1 {
				t.Fatalf("degenerate rectangle %s", m[0])
			}
			for y := n[1]; y < n[1]+n[3]; y++ {
				for x := n[0]; x < n[0]+n[2]; x++ {
					mx, my := x-sym.QuietLeft, y-sym.QuietTop
					if mx < 0 || my < 0 || mx >= sym.Width || my >= sym.Height {
						t.Fatalf("rectangle %s leaves the symbol", m[0])
					}
					covered[my*sym.Width+mx]++
				}
			}
		}
		for i, dark := range sym.Modules {
			if want := map[bool]int{true: 1, false: 0}[dark]; covered[i] != want {
				t.Fatalf("module %d (dark %v) is covered %d time(s)", i, dark, covered[i])
			}
		}
	}
	check(pattern())
	for i := 0; i < 18; i++ {
		check(qrSymbol(t, i))
	}
	if got := parseSVG(t, render.SVG(pattern(), render.Options{})).Path.D; got != "M1 3h2v2h-2zM5 3h1v2h-1zM2 5h1v1h-1zM5 6h1v1h-1z" {
		t.Errorf("path %q", got)
	}
}

// REQ: OUT-004
func TestSVGColors(t *testing.T) {
	doc := parseSVG(t, render.SVG(pattern(), render.Options{}))
	if doc.Path.Fill != "#000" || len(doc.Rect) != 0 {
		t.Errorf("default: fill %q, %d rect(s)", doc.Path.Fill, len(doc.Rect))
	}
	doc = parseSVG(t, render.SVG(pattern(), render.Options{
		Foreground: color.NRGBA{0x1a, 0x2b, 0x3c, 0x80}, Background: color.Gray{0xfe},
	}))
	if doc.Path.Fill != "#1a2b3c" || len(doc.Rect) != 1 || doc.Rect[0].Fill != "#fefefe" || doc.Rect[0].Width != "8" || doc.Rect[0].Height != "11" {
		t.Errorf("colours: path %q, rect %+v", doc.Path.Fill, doc.Rect)
	}
}

// REQ: OUT-005
func TestPNG(t *testing.T) {
	for _, sym := range []*barcode.Symbol{pattern(), qrSymbol(t, 3)} {
		for _, scale := range []int{1, 4, 0} {
			data, err := render.PNG(sym, scale)
			if err != nil {
				t.Fatal(err)
			}
			if data[24] != 1 || data[25] != 3 {
				t.Errorf("bit depth %d, colour type %d; want 1-bit palette", data[24], data[25])
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			k := max(scale, 1)
			w, h := sym.QuietLeft+sym.Width+sym.QuietRight, sym.QuietTop+sym.Height+sym.QuietBottom
			if img.Bounds().Dx() != w*k || img.Bounds().Dy() != h*k {
				t.Fatalf("scale %d: image %v, want %d × %d", scale, img.Bounds(), w*k, h*k)
			}
			for y := 0; y < h*k; y++ {
				for x := 0; x < w*k; x++ {
					r, _, _, _ := img.At(x, y).RGBA()
					if dark := sym.Dark(x/k-sym.QuietLeft, y/k-sym.QuietTop); dark != (r == 0) {
						t.Fatalf("scale %d: pixel %d, %d is dark=%v, module is dark=%v", scale, x, y, r == 0, dark)
					}
				}
			}
		}
	}
}

// REQ: OUT-006
func TestQuietZoneQR(t *testing.T) {
	sym := qrSymbol(t, 0)
	doc := parseSVG(t, render.SVG(sym, render.Options{}))
	if want := fmt.Sprintf("0 0 %d %d", sym.Width+8, sym.Height+8); doc.ViewBox != want || !strings.HasPrefix(doc.Path.D, "M4 4h7") {
		t.Errorf("viewBox %q (want %q), path starts %q", doc.ViewBox, want, doc.Path.D[:10])
	}
}

// REQ: DET-001
func TestDeterministic(t *testing.T) {
	for i := 0; i < 9; i++ {
		a, b := qrSymbol(t, i), qrSymbol(t, i)
		opt := render.Options{ModuleMM: 0.4, Background: color.White}
		if !bytes.Equal(render.SVG(a, opt), render.SVG(b, opt)) {
			t.Errorf("sample %d: SVG differs between runs", i)
		}
		pa, _ := render.PNG(a, 3)
		pb, _ := render.PNG(b, 3)
		if !bytes.Equal(pa, pb) {
			t.Errorf("sample %d: PNG differs between runs", i)
		}
	}
}
