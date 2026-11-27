package datamatrix

import (
	"fmt"
	"sync"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/dmtab"
	"github.com/polestorm/gobarcodego/internal/rs"
)

// Shape selects which symbol shapes Encode may choose from.
type Shape int

const (
	// ShapeSquare selects the smallest square symbol (10 × 10 to 144 × 144). It is the default.
	ShapeSquare Shape = iota
	// ShapeRectangle selects the smallest rectangular symbol (8 × 18 to 16 × 48, at most 49 codewords of data).
	ShapeRectangle
	// ShapeAny selects the symbol with the smallest area among squares and rectangles; a square wins a tie.
	ShapeAny
)

// Options control how Encode builds a symbol. The zero value gives the smallest square symbol that holds the
// data.
type Options struct {
	// Shape restricts the automatic choice of the symbol size. It is ignored when Rows and Columns are set.
	Shape Shape
	// Rows and Columns force one of the 30 ECC 200 sizes, for example 16 and 48. Both zero selects the
	// smallest symbol of the requested shape.
	Rows, Columns int
	// GS1 marks the symbol as GS1 DataMatrix (FNC1 in first position). The data is the element string as
	// produced by package gs1: no parentheses, with the separator character GS (0x1D) after
	// variable-length elements; each separator is written as FNC1.
	GS1 bool
}

// maxInput to największa liczba znaków mieszcząca się w Data Matrix (cyfry w 144×144). Dłuższe dane odrzucamy
// od razu, żeby koszt odmowy nie zależał od długości wejścia.
const maxInput = 3116

func failf(code barcode.Code, format string, args ...any) error {
	return &barcode.Error{Code: code, Message: "datamatrix: " + fmt.Sprintf(format, args...)}
}

// Encode returns the Data Matrix ECC 200 symbol for data, using the mix of ASCII, C40, Text, X12, EDIFACT and
// Base 256 encodation that needs the smallest symbol. It fails with code barcode.TooLarge when the data does
// not fit (in the largest symbol of the requested shape, or in the forced size) and with
// barcode.InvalidOption for options out of range.
func Encode(data []byte, opt Options) (*barcode.Symbol, error) {
	r, err := encode(data, opt)
	if err != nil {
		return nil, err
	}
	return r.symbol, nil
}

// result to symbol razem z tym, co wybrał koder; testy sprawdzają na nim wybory.
type result struct {
	symbol    *barcode.Symbol
	size      dmtab.Size
	runs      []run
	codewords []byte // słowa danych razem z wypełnieniem
}

// byArea to wszystkie rozmiary w kolejności rosnącego pola; przy równym polu kwadrat pierwszy.
var byArea = func() []int {
	order := make([]int, len(dmtab.Sizes))
	for i := range order {
		order[i] = i
	}
	area := func(i int) int { return dmtab.Sizes[i].Rows * dmtab.Sizes[i].Cols }
	for i := 1; i < len(order); i++ { // sortowanie przez wstawianie: stabilne, kwadraty są wcześniej w tablicy
		for j := i; j > 0 && area(order[j]) < area(order[j-1]); j-- {
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
	return order
}()

// candidates zwraca indeksy rozmiarów do sprawdzenia, od najmniejszego.
func candidates(opt Options) ([]int, error) {
	if opt.Rows != 0 || opt.Columns != 0 {
		for i, s := range dmtab.Sizes {
			if s.Rows == opt.Rows && s.Cols == opt.Columns {
				return []int{i}, nil
			}
		}
		return nil, failf(barcode.InvalidOption, "%d × %d is not a Data Matrix ECC 200 size", opt.Rows, opt.Columns)
	}
	if opt.Shape < ShapeSquare || opt.Shape > ShapeAny {
		return nil, failf(barcode.InvalidOption, "shape %d is not ShapeSquare, ShapeRectangle or ShapeAny", opt.Shape)
	}
	var list []int
	for _, i := range byArea {
		if opt.Shape == ShapeAny || (i < dmtab.Squares) == (opt.Shape == ShapeSquare) {
			list = append(list, i)
		}
	}
	return list, nil
}

func encode(data []byte, opt Options) (*result, error) {
	list, err := candidates(opt)
	if err != nil {
		return nil, err
	}
	largest := dmtab.Sizes[list[len(list)-1]]
	if len(data) > maxInput {
		return nil, failf(barcode.TooLarge, "%d bytes of data; no Data Matrix symbol holds more than %d characters", len(data), maxInput)
	}
	in := input{data, opt.GS1}
	p := newPlan(in)
	for _, i := range list {
		size := dmtab.Sizes[i]
		for _, e := range p.endings(size.Data) {
			runs := p.runs(e.state, e.pos)
			if cw, ok := emit(in, runs, size.Data); ok {
				return &result{symbol: build(i, cw), size: size, runs: runs, codewords: cw}, nil
			}
		}
	}
	return nil, failf(barcode.TooLarge, "the data needs at least %d codewords; a %d × %d symbol holds %d",
		p.cost[len(data)][stASCII], largest.Rows, largest.Cols, largest.Data)
}

var (
	layouts    [len(dmtab.Sizes)]*layout
	layoutOnce [len(dmtab.Sizes)]sync.Once
	checkers   [len(dmtab.Sizes)]*rs.Encoder
)

// layoutOf zwraca rozmieszczenie i koder korekcji rozmiaru o indeksie i; liczone raz.
func layoutOf(i int) (*layout, *rs.Encoder) {
	layoutOnce[i].Do(func() {
		s := dmtab.Sizes[i]
		layouts[i] = newLayout(s.MapRows(), s.MapCols())
		checkers[i] = rs.NewEncoder(rs.DataMatrix, s.EC/s.Blocks, 1)
	})
	return layouts[i], checkers[i]
}

// interleave dopisuje do słów danych słowa korekcji. Słowo danych i należy do bloku i mod liczba bloków,
// a słowo korekcji j do bloku j mod liczba bloków. W 144×144 liczba słów danych nie dzieli się przez liczbę
// bloków (osiem bloków po 156 słów i dwa po 155); tak dzielą słowa oba kodery odniesienia i tak czytają je oba
// dekodery (ADR 0003).
func interleave(size dmtab.Size, enc *rs.Encoder, data []byte) []byte {
	out := make([]byte, size.Data+size.EC)
	copy(out, data)
	block := make([]byte, 0, size.Data/size.Blocks+1)
	for b := 0; b < size.Blocks; b++ {
		block = block[:0]
		for i := b; i < size.Data; i += size.Blocks {
			block = append(block, data[i])
		}
		check := enc.Check(block)
		for j, c := range check {
			out[size.Data+b+j*size.Blocks] = c
		}
	}
	return out
}

// build składa symbol rozmiaru o indeksie i ze słów danych.
func build(i int, data []byte) *barcode.Symbol {
	size := dmtab.Sizes[i]
	lay, enc := layoutOf(i)
	words := interleave(size, enc, data)
	sym := barcode.New(size.Cols, size.Rows, 1)
	set := func(row, col int) { sym.Modules[row*size.Cols+col] = true }

	// Obramowanie każdego regionu: lewa kolumna i dolny wiersz ciemne, górny wiersz i prawa kolumna na przemian.
	rh, rw := size.Rows/size.RegionRows, size.Cols/size.RegionCols
	for row := 0; row < size.Rows; row++ {
		for col := 0; col < size.Cols; col++ {
			r, c := row%rh, col%rw
			if c == 0 || r == rh-1 || r == 0 && c%2 == 0 || c == rw-1 && r%2 == 1 {
				set(row, col)
			}
		}
	}
	// Moduł macierzy danych (r, c) leży w symbolu przesunięty o obramowania regionów przed nim.
	ncol := size.MapCols()
	place := func(index int32) {
		r, c := int(index)/ncol, int(index)%ncol
		set(r+1+2*(r/(rh-2)), c+1+2*(c/(rw-2)))
	}
	for k, w := range words {
		for bit := 0; bit < 8; bit++ {
			if w&(0x80>>bit) != 0 {
				place(lay.bits[8*k+bit])
			}
		}
	}
	if lay.fixed {
		place(int32(lay.nrow*ncol - 1))
		place(int32((lay.nrow-1)*ncol - 2))
	}
	return sym
}
