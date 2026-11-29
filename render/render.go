package render

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"

	"github.com/polestorm/gobarcodego/barcode"
)

// Options control the SVG output. The zero value gives modules of 1 mm, black on a transparent background.
type Options struct {
	// ModuleMM is the width of one module in millimetres, rounded to six decimal places; 0 means 1 mm.
	ModuleMM float64
	// Foreground is the colour of dark modules; nil means black. Transparency is ignored.
	Foreground color.Color
	// Background is the colour of light modules and of the quiet zone; nil means transparent (no
	// background element is written). Transparency is ignored.
	Background color.Color
}

// SVG writes the symbol as a standalone SVG document. The width and height are in millimetres and include the
// quiet zone; the viewBox is in modules. All dark modules are drawn by a single path made of rectangles. The
// document has no id attributes, no <defs>, no url(#) references, no scripts and no text, so any number of
// symbols can be inlined into one HTML page. The output for the same symbol and options is always the same.
func SVG(sym *barcode.Symbol, opt Options) []byte {
	// Rozmiar modułu z dokładnością do nanometra: iloczyn przez liczbę modułów jest wtedy ułamkiem dziesiętnym
	// o najwyżej sześciu miejscach i da się zapisać bez szumu arytmetyki zmiennoprzecinkowej.
	mm := math.Round(opt.ModuleMM*1e6) / 1e6
	if !(mm > 0) || mm > 1e6 {
		mm = 1
	}
	w := sym.QuietLeft + sym.Width + sym.QuietRight
	h := sym.QuietTop + sym.Height + sym.QuietBottom
	b := make([]byte, 0, 256+sym.Width*sym.Rows())
	b = append(b, `<svg xmlns="http://www.w3.org/2000/svg" width="`...)
	b = appendMM(b, float64(w)*mm)
	b = append(b, `mm" height="`...)
	b = appendMM(b, float64(h)*mm)
	b = append(b, `mm" viewBox="0 0 `...)
	b = strconv.AppendInt(b, int64(w), 10)
	b = append(b, ' ')
	b = strconv.AppendInt(b, int64(h), 10)
	b = append(b, `">`...)
	if opt.Background != nil {
		b = append(b, `<rect width="`...)
		b = strconv.AppendInt(b, int64(w), 10)
		b = append(b, `" height="`...)
		b = strconv.AppendInt(b, int64(h), 10)
		b = append(b, `" fill="`...)
		b = appendColor(b, opt.Background)
		b = append(b, `"/>`...)
	}
	b = append(b, `<path fill="`...)
	if opt.Foreground != nil {
		b = appendColor(b, opt.Foreground)
	} else {
		b = append(b, "#000"...)
	}
	b = append(b, `" d="`...)
	// Każdy nieużyty ciemny moduł zaczyna prostokąt: najpierw w prawo, potem w dół, dopóki cały pas jest ciemny
	// i nieużyty. Prostokąty nie nachodzą na siebie, więc reguła wypełniania nie ma znaczenia. Szukanie idzie
	// po zapisanych wierszach; wiersz zapisany raz, a wysoki na rh modułów, daje prostokąty rh razy wyższe,
	// czyli te same, które dałaby pełna siatka.
	rows, rh, width := sym.Rows(), max(sym.RowHeight, 1), sym.Width
	rect := func(x, y, x1, y1 int) {
		b = append(b, 'M')
		b = strconv.AppendInt(b, int64(sym.QuietLeft+x), 10)
		b = append(b, ' ')
		b = strconv.AppendInt(b, int64(sym.QuietTop+y*rh), 10)
		b = append(b, 'h')
		b = strconv.AppendInt(b, int64(x1-x), 10)
		b = append(b, 'v')
		b = strconv.AppendInt(b, int64((y1-y)*rh), 10)
		b = append(b, 'h')
		b = strconv.AppendInt(b, int64(x-x1), 10)
		b = append(b, 'z')
	}
	if rows == 1 {
		// Jeden wiersz kresek: nie ma czego łączyć w pionie.
		for x := 0; x < width; x++ {
			if !sym.Modules[x] {
				continue
			}
			x1 := x + 1
			for x1 < width && sym.Modules[x1] {
				x1++
			}
			rect(x, 0, x1, 1)
			x = x1
		}
		return append(b, `"/></svg>`...)
	}
	used := make([]bool, width*rows)
	free := func(x, y int) bool { return sym.Modules[y*width+x] && !used[y*width+x] }
	for y := 0; y < rows; y++ {
		for x := 0; x < width; x++ {
			if !free(x, y) {
				continue
			}
			x1 := x + 1
			for x1 < width && free(x1, y) {
				x1++
			}
			y1 := y + 1
		down:
			for y1 < rows {
				for i := x; i < x1; i++ {
					if !free(i, y1) {
						break down
					}
				}
				y1++
			}
			for j := y; j < y1; j++ {
				for i := x; i < x1; i++ {
					used[j*width+i] = true
				}
			}
			rect(x, y, x1, y1)
			x = x1 - 1
		}
	}
	return append(b, `"/></svg>`...)
}

// appendMM zapisuje długość z sześcioma miejscami po przecinku bez końcowych zer.
func appendMM(b []byte, v float64) []byte {
	b = strconv.AppendFloat(b, v, 'f', 6, 64)
	for b[len(b)-1] == '0' {
		b = b[:len(b)-1]
	}
	if b[len(b)-1] == '.' {
		b = b[:len(b)-1]
	}
	return b
}

func appendColor(b []byte, c color.Color) []byte {
	const hex = "0123456789abcdef"
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	b = append(b, '#')
	for _, v := range [3]uint8{n.R, n.G, n.B} {
		b = append(b, hex[v>>4], hex[v&15])
	}
	return b
}

// PNG writes the symbol as a PNG image with one bit per pixel, black on white, quiet zone included. Each module
// is scale × scale pixels; a scale below 1 is treated as 1.
func PNG(sym *barcode.Symbol, scale int) ([]byte, error) {
	if scale < 1 {
		scale = 1
	}
	w := (sym.QuietLeft + sym.Width + sym.QuietRight) * scale
	h := (sym.QuietTop + sym.Height + sym.QuietBottom) * scale
	img := image.NewPaletted(image.Rect(0, 0, w, h), color.Palette{color.Gray{255}, color.Gray{0}})
	rh := max(sym.RowHeight, 1)
	for y, rows := 0, sym.Rows(); y < rows; y++ {
		for x := 0; x < sym.Width; x++ {
			if !sym.Modules[y*sym.Width+x] {
				continue
			}
			x0, y0 := (sym.QuietLeft+x)*scale, (sym.QuietTop+y*rh)*scale
			for dy := 0; dy < scale*rh; dy++ {
				row := img.Pix[(y0+dy)*img.Stride+x0:]
				for dx := 0; dx < scale; dx++ {
					row[dx] = 1
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
