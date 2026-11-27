// Package dmtab zawiera tablicę rozmiarów Data Matrix ECC 200 wspólną dla kodera (datamatrix) i dekodera
// idealnej macierzy (internal/verify). Wartości są publicznie znane (tabela atrybutów symboli ECC 200, m.in.
// w GS1 General Specifications, „GS1 DataMatrix”); test pakietu datamatrix sprawdza ich spójność arytmetyczną,
// a pomiar K1 odczyt każdego rozmiaru przez dekodery zewnętrzne.
package dmtab

// Size opisuje jeden rozmiar symbolu.
type Size struct {
	// Rows i Cols to bok symbolu w modułach razem ze wzorcami wyszukiwania i taktowania.
	Rows, Cols int
	// RegionRows i RegionCols to liczba regionów danych w pionie i w poziomie.
	RegionRows, RegionCols int
	// Data i EC to łączna liczba słów danych i korekcji; Blocks to liczba bloków Reeda–Solomona.
	Data, EC, Blocks int
}

// MapRows zwraca liczbę wierszy macierzy danych (symbol bez obramowań regionów).
func (s Size) MapRows() int { return s.Rows - 2*s.RegionRows }

// MapCols zwraca liczbę kolumn macierzy danych.
func (s Size) MapCols() int { return s.Cols - 2*s.RegionCols }

// Squares to liczba rozmiarów kwadratowych na początku Sizes.
const Squares = 24

// Sizes: 24 kwadraty rosnąco, potem 6 prostokątów rosnąco według pojemności.
var Sizes = [30]Size{
	{10, 10, 1, 1, 3, 5, 1},
	{12, 12, 1, 1, 5, 7, 1},
	{14, 14, 1, 1, 8, 10, 1},
	{16, 16, 1, 1, 12, 12, 1},
	{18, 18, 1, 1, 18, 14, 1},
	{20, 20, 1, 1, 22, 18, 1},
	{22, 22, 1, 1, 30, 20, 1},
	{24, 24, 1, 1, 36, 24, 1},
	{26, 26, 1, 1, 44, 28, 1},
	{32, 32, 2, 2, 62, 36, 1},
	{36, 36, 2, 2, 86, 42, 1},
	{40, 40, 2, 2, 114, 48, 1},
	{44, 44, 2, 2, 144, 56, 1},
	{48, 48, 2, 2, 174, 68, 1},
	{52, 52, 2, 2, 204, 84, 2},
	{64, 64, 4, 4, 280, 112, 2},
	{72, 72, 4, 4, 368, 144, 4},
	{80, 80, 4, 4, 456, 192, 4},
	{88, 88, 4, 4, 576, 224, 4},
	{96, 96, 4, 4, 696, 272, 4},
	{104, 104, 4, 4, 816, 336, 6},
	{120, 120, 6, 6, 1050, 408, 6},
	{132, 132, 6, 6, 1304, 496, 8},
	{144, 144, 6, 6, 1558, 620, 10},
	{8, 18, 1, 1, 5, 7, 1},
	{8, 32, 1, 2, 10, 11, 1},
	{12, 26, 1, 1, 16, 14, 1},
	{12, 36, 1, 2, 22, 18, 1},
	{16, 36, 1, 2, 32, 24, 1},
	{16, 48, 1, 2, 49, 28, 1},
}
