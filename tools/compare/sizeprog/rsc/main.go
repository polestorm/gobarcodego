// Command rsc encodes its argument as a QR Code; for the size measurement (docs/methodology.md).
package main

import (
	"fmt"
	"os"

	"rsc.io/qr"
)

func main() {
	c, err := qr.Encode(os.Args[1], qr.M)
	if err != nil {
		panic(err)
	}
	fmt.Println(c.Size)
}
