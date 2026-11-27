package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/internal/verify"
)

// symbolFromPNG odczytuje macierz modułów z obrazu kodera odniesienia: prostokąt ciemnych pikseli to symbol
// (lewa kolumna i dolny wiersz Data Matrix są ciemne), a moduł ma scale pikseli.
func symbolFromPNG(path string, scale int) (*barcode.Symbol, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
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
	if x1 <= x0 || (x1-x0)%scale != 0 || (y1-y0)%scale != 0 {
		return nil, fmt.Errorf("dark area %d × %d pixels is not a whole number of modules", x1-x0, y1-y0)
	}
	sym := barcode.New((x1-x0)/scale, (y1-y0)/scale, 1)
	for y := 0; y < sym.Height; y++ {
		for x := 0; x < sym.Width; x++ {
			sym.Modules[y*sym.Width+x] = dark(x0+x*scale+scale/2, y0+y*scale+scale/2)
		}
	}
	return sym, nil
}

// TestVerifyReadsReferenceDataMatrix: własny dekoder idealnej macierzy odczytuje symbole koderów odniesienia.
// To niezależne potwierdzenie rozmieszczenia słów, podziału na bloki i reguł kodowań w internal/verify (koder
// biblioteki i verify powstały razem; kodery odniesienia nie).
func TestVerifyReadsReferenceDataMatrix(t *testing.T) {
	needPrograms(t)
	dir := t.TempDir()
	const scale = 2
	for _, name := range []string{"dmtxwrite", "zxing"} {
		enc := encoderByName(name)
		read, sizes, modes := 0, map[string]bool{}, map[int]bool{}
		problems := map[string]int{}
		for i := 0; i < 600; i++ {
			s := gen.One(gen.DataMatrix, 6, i)
			if !enc.supports(s) || name == "zxing" && !s.GS1 && !utf8.Valid(s.Data) {
				continue // do danych spoza UTF-8 ZXingWriter dopisuje ECI, którego verify nie czyta
			}
			path := filepath.Join(dir, fmt.Sprintf("%s-%d.png", name, i))
			if err := enc.encode(s, path, scale); err != nil {
				continue
			}
			sym, err := symbolFromPNG(path, scale)
			if err != nil {
				t.Fatalf("%s sample %d: %v", name, i, err)
			}
			got, err := verify.DataMatrix(sym)
			size := fmt.Sprintf("%dx%d", sym.Height, sym.Width)
			switch {
			case err != nil:
				problems[size+": "+err.Error()]++
			case !bytes.Equal(got.Data, s.Data) || got.GS1 != s.GS1:
				problems[size+": different data"]++
				if problems[size+": different data"] == 1 {
					t.Logf("%s sample %d (%s): decoded %q, want %q; codewords %v", name, i, s.Class, clipBytes(got.Data), clipBytes(s.Data), clipBytes(got.Codewords))
				}
			default:
				read++
				sizes[size] = true
				for _, m := range got.Modes {
					modes[m] = true
				}
			}
		}
		t.Logf("%s: %d symbols read, %d sizes, encodations %v, problems %v", name, read, len(sizes), modes, problems)
		if len(problems) > 0 || read < 300 {
			t.Errorf("%s: verify disagrees with the reference encoder", name)
		}
	}
}

func clipBytes(b []byte) []byte {
	if len(b) > 80 {
		return b[:80]
	}
	return b
}
