package main

import (
	"fmt"
	"image"
	_ "image/png"
	"os"

	"github.com/polestorm/gobarcodego/barcode"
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
