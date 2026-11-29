// Command boombuler encodes its argument as a QR Code; for the size measurement (docs/methodology.md).
package main

import (
	"fmt"
	"os"

	"github.com/boombuler/barcode/qr"
)

func main() {
	c, err := qr.Encode(os.Args[1], qr.M, qr.Auto)
	if err != nil {
		panic(err)
	}
	fmt.Println(c.Bounds().Dx())
}
