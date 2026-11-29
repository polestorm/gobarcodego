// Command yeqown encodes its argument as a QR Code; for the size measurement (docs/methodology.md).
package main

import (
	"fmt"
	"os"

	qrcode "github.com/yeqown/go-qrcode/v2"
)

func main() {
	q, err := qrcode.New(os.Args[1])
	if err != nil {
		panic(err)
	}
	fmt.Println(q.Dimension())
}
