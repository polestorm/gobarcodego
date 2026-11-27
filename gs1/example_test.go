package gs1_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/polestorm/gobarcodego/datamatrix"
	"github.com/polestorm/gobarcodego/gs1"
	"github.com/polestorm/gobarcodego/internal/verify"
	"github.com/polestorm/gobarcodego/linear"
	"github.com/polestorm/gobarcodego/qr"
)

func ExampleParse() {
	// GTIN, expiry date, batch and serial number: the separator follows the variable-length batch number.
	data, err := gs1.Parse("(01)09506000134352(17)261231(10)AB-12(21)S1")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%q\n", data)
	sym, err := datamatrix.Encode(data, datamatrix.Options{GS1: true})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%d × %d modules\n", sym.Height, sym.Width)
	// Output:
	// "01095060001343521726123110AB-12\x1d21S1"
	// 20 × 20 modules
}

func ExampleParse_invalid() {
	_, err := gs1.Parse("(01)09506000134353")
	fmt.Println(err)
	// Output:
	// gobarcodego: gs1: (01): check digit is 3, want 2 (invalid-data)
}

func ExampleFormat() {
	text, err := gs1.Format([]byte("010950600013435210AB-12\x1d17261231"))
	fmt.Println(text, err)
	// Output:
	// (01)09506000134352(10)AB-12(17)261231 <nil>
}

// REQ: GS1-008
func TestSymbols(t *testing.T) {
	const elements = "(01)09506000134352(10)AB-12(17)261231(21)S\\(1)"
	data, err := gs1.Parse(elements)
	if err != nil {
		t.Fatal(err)
	}
	dm, err := datamatrix.Encode(data, datamatrix.Options{GS1: true})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := verify.DataMatrix(dm); err != nil || !got.GS1 || !bytes.Equal(got.Data, data) {
		t.Errorf("GS1 DataMatrix: %+v, %v", got, err)
	}
	q, err := qr.Encode(data, qr.Options{GS1: true})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := verify.QR(q); err != nil || !got.GS1 || !bytes.Equal(got.Data, data) {
		t.Errorf("GS1 QR: %+v, %v", got, err)
	}
	bar, err := linear.GS1128(data, linear.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := verify.Code128(bar); err != nil || !got.GS1 || !bytes.Equal(got.Data, data) || bar.Text != elements {
		t.Errorf("GS1-128: %+v, %v, text %q", got, err, bar.Text)
	}
}
