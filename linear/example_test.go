package linear_test

import (
	"fmt"

	"github.com/polestorm/gobarcodego/linear"
	"github.com/polestorm/gobarcodego/render"
)

func ExampleEAN13() {
	// Twelve digits: the encoder appends the check digit.
	sym, err := linear.EAN13([]byte("590123412345"), linear.Options{})
	if err != nil {
		fmt.Println(err)
		return
	}
	svg := render.SVG(sym, render.Options{ModuleMM: 0.33})
	fmt.Printf("%s: %d modules wide, %d high, quiet zone %d and %d\n", sym.Text, sym.Width, sym.Height, sym.QuietLeft, sym.QuietRight)
	fmt.Println(string(svg[:94]))
	// Output:
	// 5901234123457: 95 modules wide, 69 high, quiet zone 11 and 7
	// <svg xmlns="http://www.w3.org/2000/svg" width="37.29mm" height="22.77mm" viewBox="0 0 113 69">
}

func ExampleGS1128() {
	// (01)09506000134352(10)AB-12(21)S1 as an element string: GS separates the variable-length batch number
	// from the next element.
	sym, err := linear.GS1128([]byte("0109506000134352"+"10AB-12\x1d"+"21S1"), linear.Options{Height: 40})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%d modules wide, %d high\n", sym.Width, sym.Height)
	// Output:
	// 266 modules wide, 40 high
}
