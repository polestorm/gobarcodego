package qr_test

import (
	"fmt"

	"github.com/polestorm/gobarcodego/qr"
	"github.com/polestorm/gobarcodego/render"
)

func ExampleEncode() {
	sym, err := qr.Encode([]byte("https://example.com/d/F-31/3"), qr.Options{Level: qr.M})
	if err != nil {
		fmt.Println(err)
		return
	}
	svg := render.SVG(sym, render.Options{ModuleMM: 0.5})
	fmt.Printf("%d × %d modules, quiet zone %d\n", sym.Width, sym.Height, sym.QuietLeft)
	fmt.Println(string(svg[:91]))
	// Output:
	// 29 × 29 modules, quiet zone 4
	// <svg xmlns="http://www.w3.org/2000/svg" width="18.5mm" height="18.5mm" viewBox="0 0 37 37">
}
