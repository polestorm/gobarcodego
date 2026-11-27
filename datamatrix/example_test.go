package datamatrix_test

import (
	"fmt"

	"github.com/polestorm/gobarcodego/datamatrix"
	"github.com/polestorm/gobarcodego/render"
)

func ExampleEncode() {
	// (01)09506000134352(17)261231(10)AB-12(21)S1: the separator GS follows the variable-length batch number.
	data := []byte("010950600013435217261231" + "10AB-12\x1d" + "21S1")
	sym, err := datamatrix.Encode(data, datamatrix.Options{GS1: true})
	if err != nil {
		fmt.Println(err)
		return
	}
	svg := render.SVG(sym, render.Options{ModuleMM: 0.5})
	fmt.Printf("%d × %d modules, quiet zone %d\n", sym.Height, sym.Width, sym.QuietLeft)
	fmt.Println(string(svg[:87]))
	// Output:
	// 20 × 20 modules, quiet zone 1
	// <svg xmlns="http://www.w3.org/2000/svg" width="11mm" height="11mm" viewBox="0 0 22 22">
}

func ExampleEncode_rectangle() {
	sym, err := datamatrix.Encode([]byte("LOT 2026-11"), datamatrix.Options{Shape: datamatrix.ShapeRectangle})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%d × %d modules\n", sym.Height, sym.Width)
	// Output:
	// 8 × 32 modules
}
