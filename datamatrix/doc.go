// Package datamatrix encodes data as a Data Matrix ECC 200 symbol: the 24 square and 6 rectangular sizes, the
// ASCII, C40, Text, X12, EDIFACT and Base 256 encodations mixed so that the symbol is as small as possible, and
// FNC1 for GS1 DataMatrix.
//
//	sym, err := datamatrix.Encode(data, datamatrix.Options{GS1: true})
//
// The data is a sequence of bytes and comes back from a reader unchanged; the encoder writes no character set
// header (ECI), so readers interpret bytes above 127 as ISO 8859-1 unless told otherwise. Macro codewords,
// Structured Append and reader programming are not supported.
package datamatrix
