// Package linear encodes one-dimensional symbols: Code 128 (with optimal switching between code sets A, B and C),
// GS1-128, EAN-13, EAN-8, UPC-A and ITF-14.
//
//	sym, err := linear.EAN13([]byte("590123412345"), linear.Options{})
//
// A linear symbol is returned as a grid like any other symbol: every row holds the same bars and the number of
// rows is the bar height in modules, so package render writes it without special handling. The symbol's Text
// field holds the human-readable interpretation; drawing it under the bars is left to the caller.
package linear
