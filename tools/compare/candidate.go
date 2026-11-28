package main

import (
	"errors"
	"os"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/datamatrix"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/linear"
	"github.com/polestorm/gobarcodego/pdf417"
	"github.com/polestorm/gobarcodego/qr"
	"github.com/polestorm/gobarcodego/render"
)

func init() {
	encoders = append([]encoder{{candidateName, candidateSupports, candidateEncode}}, encoders...)
}

// candidateSupports: biblioteka koduje wszystkie symboliki v1.
func candidateSupports(s gen.Sample) bool { return true }

var linearEncoders = map[gen.Symbology]func([]byte, linear.Options) (*barcode.Symbol, error){
	gen.Code128: linear.Code128, gen.GS1128: linear.GS1128, gen.EAN13: linear.EAN13, gen.EAN8: linear.EAN8,
	gen.UPCA: linear.UPCA, gen.ITF14: linear.ITF14,
}

var qrLevel = map[string]qr.Level{"L": qr.L, "M": qr.M, "Q": qr.Q, "H": qr.H}

// candidateSymbol koduje próbkę biblioteką z ustawieniami domyślnymi poza tym, co wynika z próbki (poziom,
// kształt, GS1).
func candidateSymbol(s gen.Sample) (*barcode.Symbol, error) {
	if s.Symbology == gen.DataMatrix {
		opt := datamatrix.Options{GS1: s.GS1}
		if s.Rect {
			opt.Shape = datamatrix.ShapeRectangle
		}
		return datamatrix.Encode(s.Data, opt)
	}
	if s.Symbology == gen.PDF417 {
		opt := pdf417.Options{Columns: s.Columns}
		if s.Level != "" {
			opt.Level = pdf417.Level0 + pdf417.Level(s.Level[0]-'0')
		}
		return pdf417.Encode(s.Data, opt)
	}
	if encode, ok := linearEncoders[s.Symbology]; ok {
		return encode(s.Data, linear.Options{})
	}
	return qr.Encode(s.Data, qr.Options{Level: qrLevel[s.Level], GS1: s.GS1})
}

func candidateEncode(s gen.Sample, path string, scale int) error {
	sym, err := candidateSymbol(s)
	if errors.Is(err, &barcode.Error{Code: barcode.TooLarge}) {
		return errTooLarge
	}
	if err != nil {
		return err
	}
	png, err := render.PNG(sym, scale)
	if err != nil {
		return err
	}
	return os.WriteFile(path, png, 0o600)
}
