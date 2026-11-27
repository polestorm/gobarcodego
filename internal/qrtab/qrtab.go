// Package qrtab zawiera dane QR wspólne dla kodera (qr) i dekodera idealnej macierzy (internal/verify): tabelę
// bloków korekcji, długości pól licznika i położenia wzorców wyrównania.
package qrtab

// Size zwraca bok symbolu w modułach.
func Size(version int) int { return 17 + 4*version }

// Liczba słów korekcji w bloku i liczba bloków według poziomu (L, M, Q, H) i wersji (indeks 0 nieużywany).
// To dane z publicznej tabeli bloków korekcji QR (https://www.thonky.com/qr-code-tutorial/error-correction-table);
// podział na bloki krótkie i długie wynika z nich i z liczby słów w symbolu (pakiet qr).
// ECPerBlock: słowa korekcji w bloku.
var ECPerBlock = [4][41]uint8{
	{0, 7, 10, 15, 20, 26, 18, 20, 24, 30, 18, 20, 24, 26, 30, 22, 24, 28, 30, 28, 28, 28, 28, 30, 30, 26, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
	{0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26, 26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28},
	{0, 13, 22, 18, 26, 18, 24, 18, 22, 20, 24, 28, 26, 24, 20, 30, 24, 28, 28, 26, 30, 28, 30, 30, 30, 30, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
	{0, 17, 28, 22, 16, 22, 28, 26, 26, 24, 28, 24, 28, 22, 24, 24, 30, 28, 28, 26, 28, 30, 24, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
}

// BlockCount: liczba bloków.
var BlockCount = [4][41]uint8{
	{0, 1, 1, 1, 1, 1, 2, 2, 2, 2, 4, 4, 4, 4, 4, 6, 6, 6, 6, 7, 8, 8, 9, 9, 10, 12, 12, 12, 13, 14, 15, 16, 17, 18, 19, 19, 20, 21, 22, 24, 25},
	{0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16, 17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49},
	{0, 1, 1, 2, 2, 4, 4, 6, 6, 8, 8, 8, 10, 12, 16, 12, 17, 16, 18, 21, 20, 23, 23, 25, 27, 29, 34, 34, 35, 38, 40, 43, 45, 48, 51, 53, 56, 59, 62, 65, 68},
	{0, 1, 1, 2, 4, 4, 4, 5, 6, 8, 8, 11, 11, 16, 16, 18, 16, 19, 21, 25, 25, 25, 34, 30, 32, 35, 37, 40, 42, 45, 48, 51, 54, 57, 60, 63, 66, 70, 74, 77, 81},
}

// CountBits: liczba bitów pola długości według trybu (numeryczny, alfanumeryczny, bajtowy, kanji) w trzech grupach wersji:
// 1–9, 10–26, 27–40.
var CountBits = [3][4]int{{10, 9, 8, 8}, {12, 11, 16, 10}, {14, 13, 16, 12}}

// GroupRange to pierwsza i ostatnia wersja każdej grupy.
var GroupRange = [3][2]int{{1, 9}, {10, 26}, {27, 40}}

// AlignmentCenters zwraca współrzędne środków wzorców wyrównania (te same w wierszach i kolumnach). Pierwszy
// środek leży w 6, ostatni 6 modułów od krawędzi, pozostałe co parzysty krok liczony od końca; pierwszy odstęp
// bywa krótszy. Wersja 32 ma krok 26, choć z reguły wynikałoby 28: to jedyny wyjątek w publicznej tabeli
// (https://www.thonky.com/qr-code-tutorial/alignment-pattern-locations).
func AlignmentCenters(version int) []int {
	if version == 1 {
		return nil
	}
	n := version/7 + 2
	last := Size(version) - 7
	step := 2 * ((last - 6 + 2*(n-1) - 1) / (2 * (n - 1)))
	if version == 32 {
		step = 26
	}
	centers := make([]int, n)
	centers[0] = 6
	for i := n - 1; i > 0; i-- {
		centers[i] = last - (n-1-i)*step
	}
	return centers
}
