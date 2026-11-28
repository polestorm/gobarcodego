// Package pdf417 encodes data as PDF417 symbols: a stacked barcode of 3 to 90 rows, used on transport
// documents, boarding passes and identity documents.
//
//	sym, err := pdf417.Encode([]byte("Shipment 00340123450000000018"), pdf417.Options{})
//
// The encoder mixes text, byte and numeric compaction so that the data takes the fewest codewords, and adds
// Reed–Solomon error correction of the requested level. The result is a barcode.Symbol; package render writes
// it as SVG or PNG. Compact (truncated) PDF417, MicroPDF417 and Macro PDF417 are not supported.
package pdf417
