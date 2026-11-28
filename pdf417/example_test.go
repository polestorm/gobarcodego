package pdf417_test

import (
	"fmt"

	"github.com/polestorm/gobarcodego/pdf417"
	"github.com/polestorm/gobarcodego/render"
)

// A shipment label: the encoder picks the compaction modes, the error correction level and the shape.
func ExampleEncode() {
	sym, err := pdf417.Encode([]byte("Shipment 00340123450000000018"), pdf417.Options{})
	if err != nil {
		fmt.Println(err)
		return
	}
	svg := render.SVG(sym, render.Options{ModuleMM: 0.33})
	fmt.Println(sym.Width, sym.Height, len(svg) > 0)
	// Output: 103 33 true
}

// Forcing four data columns and error correction level 4.
func ExampleEncode_options() {
	sym, err := pdf417.Encode([]byte("0123456789"), pdf417.Options{Columns: 4, Level: pdf417.Level4, RowHeight: 4})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(sym.Width, sym.Height)
	// Output: 137 40
}
