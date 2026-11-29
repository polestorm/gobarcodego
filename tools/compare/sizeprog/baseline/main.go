// Command baseline is the program of the size measurement without any barcode library (docs/methodology.md).
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println(len(os.Args[1]))
}
