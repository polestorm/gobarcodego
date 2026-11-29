// Command gozxing encodes its argument as a QR Code; for the size measurement (docs/methodology.md).
package main

import (
	"fmt"
	"os"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func main() {
	m, err := qrcode.NewQRCodeWriter().EncodeWithoutHint(os.Args[1], gozxing.BarcodeFormat_QR_CODE, 0, 0)
	if err != nil {
		panic(err)
	}
	fmt.Println(m.GetWidth())
}
