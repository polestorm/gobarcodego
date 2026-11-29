// Command skip2 encodes its argument as a QR Code; for the size measurement (docs/methodology.md).
package main

import (
	"fmt"
	"os"

	qrcode "github.com/skip2/go-qrcode"
)

func main() {
	q, err := qrcode.New(os.Args[1], qrcode.Medium)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(q.Bitmap()))
}
