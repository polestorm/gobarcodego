// Package pdf417tab trzyma stałe symboliki PDF417: wzorce słów kodowych (table_gen.go), wzorce startu i stopu
// oraz granice rozmiaru symbolu.
package pdf417tab

const (
	// Start to wzorzec startu każdego wiersza: 17 modułów, szerokości 8 1 1 1 1 1 1 3.
	Start uint32 = 0b11111111010101000
	// Stop to wzorzec stopu każdego wiersza: 18 modułów, szerokości 7 1 1 3 1 1 1 2 1.
	Stop uint32 = 0b111111101000101001

	Modulus      = 929 // słowa kodowe mają wartości 0–928
	MinRows      = 3
	MaxRows      = 90
	MaxColumns   = 30 // kolumny danych, bez wskaźników wiersza
	MaxCodewords = 928
	MaxLevel     = 8 // poziom korekcji l daje 2^(l+1) słów korekcji
)
