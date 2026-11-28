package render_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/datamatrix"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/internal/svgcheck"
	"github.com/polestorm/gobarcodego/linear"
	"github.com/polestorm/gobarcodego/pdf417"
	"github.com/polestorm/gobarcodego/render"
)

// contractCase to jeden symbol zapisany jako SVG razem z tym, czego wymaga od niego umowa.
type contractCase struct {
	name   string
	svg    []byte
	expect svgcheck.Expect
}

// contractCases zbiera po kilka symboli każdej symboliki; symboliki 1D dochodzą z etapem 4.
func contractCases(t *testing.T) []contractCase {
	var cases []contractCase
	for i := 0; i < 27; i++ {
		sym := qrSymbol(t, i)
		mm := []float64{0, 0.25, 0.5}[i%3]
		opt := render.Options{ModuleMM: mm}
		if i%2 == 1 {
			opt.Background = color.White
		}
		if mm == 0 {
			mm = 1
		}
		cases = append(cases, contractCase{
			name: fmt.Sprintf("qr sample %d", i), svg: render.SVG(sym, opt),
			expect: svgcheck.Expect{
				Width: float64(sym.Width + 8), Height: float64(sym.Height + 8), ModuleMM: mm,
				QuietLeft: 4, QuietRight: 4, QuietTop: 4, QuietBottom: 4,
			},
		})
	}
	for i := 0; i < 27; i++ {
		s := gen.One(gen.DataMatrix, 5, i)
		if len(s.Data) > 400 {
			s.Data = s.Data[:400]
		}
		opt := datamatrix.Options{GS1: s.GS1}
		if s.Rect {
			opt.Shape = datamatrix.ShapeRectangle
		}
		sym, err := datamatrix.Encode(s.Data, opt)
		if err != nil {
			t.Fatal(err)
		}
		mm := []float64{0, 0.25, 0.5}[i%3]
		ropt := render.Options{ModuleMM: mm}
		if i%2 == 1 {
			ropt.Background = color.White
		}
		if mm == 0 {
			mm = 1
		}
		cases = append(cases, contractCase{
			name: fmt.Sprintf("datamatrix sample %d", i), svg: render.SVG(sym, ropt),
			expect: svgcheck.Expect{
				Width: float64(sym.Width + 2), Height: float64(sym.Height + 2), ModuleMM: mm,
				QuietLeft: 1, QuietRight: 1, QuietTop: 1, QuietBottom: 1,
			},
		})
	}
	linearCases := []struct {
		sym         gen.Symbology
		encode      func([]byte, linear.Options) (*barcode.Symbol, error)
		left, right float64
	}{
		{gen.Code128, linear.Code128, 10, 10}, {gen.GS1128, linear.GS1128, 10, 10}, {gen.EAN13, linear.EAN13, 11, 7},
		{gen.EAN8, linear.EAN8, 7, 7}, {gen.UPCA, linear.UPCA, 9, 9}, {gen.ITF14, linear.ITF14, 10, 10},
	}
	for _, lc := range linearCases {
		for i := 0; i < 6; i++ {
			sym, err := lc.encode(gen.One(lc.sym, 5, i).Data, linear.Options{Height: []int{0, 20}[i%2]})
			if err != nil {
				t.Fatal(err)
			}
			mm := []float64{0, 0.33, 0.495}[i%3]
			ropt := render.Options{ModuleMM: mm}
			if i%2 == 1 {
				ropt.Background = color.White
			}
			if mm == 0 {
				mm = 1
			}
			cases = append(cases, contractCase{
				name: fmt.Sprintf("%s sample %d", lc.sym, i), svg: render.SVG(sym, ropt),
				expect: svgcheck.Expect{
					Width: float64(sym.Width) + lc.left + lc.right, Height: float64(sym.Height), ModuleMM: mm,
					QuietLeft: lc.left, QuietRight: lc.right,
				},
			})
		}
	}
	for i := 0; i < 14; i++ {
		s := gen.One(gen.PDF417, 5, i)
		if len(s.Data) > 300 {
			s.Data = s.Data[:300]
		}
		sym, err := pdf417.Encode(s.Data, pdf417.Options{RowHeight: []int{0, 4}[i%2]})
		if err != nil {
			t.Fatal(err)
		}
		mm := []float64{0, 0.33}[i%2]
		ropt := render.Options{ModuleMM: mm}
		if mm == 0 {
			mm = 1
		}
		cases = append(cases, contractCase{
			name: fmt.Sprintf("pdf417 sample %d", i), svg: render.SVG(sym, ropt),
			expect: svgcheck.Expect{
				Width: float64(sym.Width + 4), Height: float64(sym.Height + 4), ModuleMM: mm,
				QuietLeft: 2, QuietRight: 2, QuietTop: 2, QuietBottom: 2,
			},
		})
	}
	return cases
}

// REQ: OUT-001
//
// TestSVGContract mierzy kryterium K6: każdy zapisany symbol spełnia umowę SVG sprawdzaną przez internal/svgcheck.
func TestSVGContract(t *testing.T) {
	cases := contractCases(t)
	for _, c := range cases {
		for _, v := range svgcheck.Check(c.svg, c.expect) {
			t.Errorf("%s: %s", c.name, v)
		}
	}
}
