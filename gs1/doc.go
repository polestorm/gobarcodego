// Package gs1 converts GS1 element strings in bracketed notation, e.g. "(01)09506000134352(17)261231(10)AB-12",
// into data with FNC1 separators for GS1 symbols and back, and checks the syntax of each element against the
// table of Application Identifiers: the identifier itself, the length and character set of the value, and
// check digits (GTIN, SSCC, GLN and the other keys). The table is generated from the GS1 Barcode Syntax
// Dictionary.
//
// The package also holds the GS1 symbol specification tables: the smallest, target and largest module size
// (X-dimension), the smallest bar height and the quiet zones for each kind of symbol in each use, with helpers
// that check a print size and pick a module size for a printer resolution (SymbolSpec).
//
// The package checks syntax only. The meaning of the data (whether a date exists, which identifiers must appear
// together, what UDI requires) is left to the caller.
package gs1
