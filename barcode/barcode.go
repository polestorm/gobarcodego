// Package barcode defines the result shared by all encoders of this module: a Symbol, which is a grid of dark
// and light modules with the quiet zone its symbology requires, and the Error type the encoders return. A linear
// symbol is a grid too, but its bars are stored once: a single row that stands for the whole bar height (see
// Symbol.RowHeight).
package barcode

// Symbol is an encoded barcode. Encoders return it; package render writes it as SVG or PNG.
type Symbol struct {
	// Width and Height are the size of the symbol in modules, without the quiet zone.
	Width, Height int
	// RowHeight is the number of modules that one stored row covers vertically; it divides Height, and 0 means
	// 1. Matrix symbols have 1. A linear symbol stores its bars once, so its RowHeight is the bar height; a
	// PDF417 symbol stores each row once, so its RowHeight is the row height.
	RowHeight int
	// Modules holds Width × Rows() values in row order, top row first; true is a dark module. Code that draws
	// a symbol itself should either stretch every stored row to RowHeight modules or read the modules through
	// Dark, which takes positions in modules and hides the difference.
	Modules []bool
	// QuietLeft, QuietRight, QuietTop and QuietBottom are the widths of the quiet zone the symbology
	// requires on each side, in modules.
	QuietLeft, QuietRight, QuietTop, QuietBottom int
	// Text is the human-readable interpretation of a linear symbol, for the caller to print next to the
	// bars; it is empty for two-dimensional symbols.
	Text string
}

// New returns an all-light symbol of the given size with the same quiet zone on every side.
func New(width, height, quiet int) *Symbol {
	return &Symbol{
		Width: width, Height: height, RowHeight: 1, Modules: make([]bool, width*height),
		QuietLeft: quiet, QuietRight: quiet, QuietTop: quiet, QuietBottom: quiet,
	}
}

// Rows returns the number of rows stored in Modules: Height divided by RowHeight.
func (s *Symbol) Rows() int {
	if s.RowHeight > 1 {
		return s.Height / s.RowHeight
	}
	return s.Height
}

// Dark reports whether the module in column x, y modules below the top edge, is dark. Positions outside the
// symbol are light.
func (s *Symbol) Dark(x, y int) bool {
	if x < 0 || y < 0 || x >= s.Width || y >= s.Height {
		return false
	}
	if s.RowHeight > 1 {
		y /= s.RowHeight
	}
	return s.Modules[y*s.Width+x]
}

// Code is a stable identifier of an error cause. Messages may change between versions; codes do not.
type Code string

const (
	// TooLarge: the data does not fit in the symbology, or in the version or size the options force.
	TooLarge Code = "too-large"
	// InvalidOption: an option has a value outside its range, or two options contradict each other.
	InvalidOption Code = "invalid-option"
	// InvalidData: the data contains something the symbology or the selected mode cannot represent.
	InvalidData Code = "invalid-data"
)

// Error is the error type returned by the encoders of this module.
type Error struct {
	Code    Code
	Message string
}

// Error returns the message followed by the code.
func (e *Error) Error() string { return "gobarcodego: " + e.Message + " (" + string(e.Code) + ")" }

// Is reports whether target is an *Error with the same code, so that
// errors.Is(err, &barcode.Error{Code: barcode.TooLarge}) works.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Code == e.Code
}
