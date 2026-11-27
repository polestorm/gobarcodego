// Package qr encodes data as a QR Code symbol (Model 2, versions 1–40, error correction levels L, M, Q, H; numeric,
// alphanumeric, byte and kanji modes, ECI, FNC1 for GS1). The data is split into segments so that the
// symbol is as small as possible, and the result is a barcode.Symbol that package render writes as SVG or PNG.
//
//	sym, err := qr.Encode([]byte("https://example.com/d/F-31/3"), qr.Options{Level: qr.M})
package qr
