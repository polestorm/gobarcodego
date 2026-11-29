// Command gobarcodego encodes its argument as a QR Code; for the size measurement (docs/methodology.md).
package main

import (
	"fmt"
	"os"

	"github.com/polestorm/gobarcodego/qr"
)

func main() {
	sym, err := qr.Encode([]byte(os.Args[1]), qr.Options{Level: qr.M})
	if err != nil {
		panic(err)
	}
	fmt.Println(sym.Width)
}
