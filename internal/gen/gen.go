// Package gen wytwarza powtarzalne losowe dane do pomiarów K1 i K2 (ADR 0001) i do testów własnej wyroczni.
//
// Próbka o numerze i dla danej symboliki i ziarna jest zawsze taka sama, niezależnie od tego, ile próbek
// wytworzono wcześniej, więc pomiar da się podzielić na części, a pojedynczą próbkę odtworzyć po numerze.
// Generator jest częścią metody pomiaru: zmiana rozkładu to zmiana korpusu i wymaga nowego pomiaru.
package gen

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// Symbology to nazwa symboliki w pomiarach, danych testowych i wynikach narzędzi.
type Symbology string

const (
	QR         Symbology = "qr"
	DataMatrix Symbology = "datamatrix"
	Code128    Symbology = "code128"
	GS1128     Symbology = "gs1-128"
	EAN13      Symbology = "ean13"
	EAN8       Symbology = "ean8"
	UPCA       Symbology = "upca"
	ITF14      Symbology = "itf14"
	PDF417     Symbology = "pdf417"
)

// Symbologies to wszystkie symboliki v1 w ustalonej kolejności (kolejność wchodzi do strumienia losowego).
var Symbologies = []Symbology{QR, DataMatrix, Code128, GS1128, EAN13, EAN8, UPCA, ITF14, PDF417}

// Sample to jedna próbka: dane do zakodowania i opcje, które pomiar ma rozłożyć na całą przestrzeń symboliki.
type Sample struct {
	Index     int
	Symbology Symbology
	// Class to klasa danych (np. "numeric", "binary", "gs1"); raport liczy pokrycie według klas.
	Class string
	// Data to bajty, które ma zwrócić dekoder. Dla klas tekstowych to UTF-8. Dla GS1 to elementy bez nawiasów,
	// ze znakiem GS (0x1D) po elemencie zmiennej długości, po którym następuje kolejny element.
	Data []byte
	// GS1 mówi, że symbol ma nieść dane GS1 (FNC1 na początku); Elements to te same dane w zapisie z nawiasami.
	GS1      bool
	Elements string
	// Level to poziom korekcji QR ("L", "M", "Q" albo "H") albo PDF417 ("0"–"8"; pusty to wybór kodera);
	// pusty dla innych symbolik.
	Level string
	// Columns to wymuszona liczba kolumn danych PDF417; 0 zostawia wybór koderowi.
	Columns int
	// Rect prosi o prostokątny symbol Data Matrix.
	Rect bool
}

// GS to separator elementów zmiennej długości w danych GS1 odczytanych z symbolu.
const GS = 0x1D

// One zwraca próbkę numer index dla symboliki sym i ziarna seed.
func One(sym Symbology, seed uint64, index int) Sample {
	// Ziarno, symbolika i numer przechodzą przez funkcję mieszającą: strumienie PCG o sąsiednich parametrach
	// zaczynają się podobnie, więc bez mieszania sąsiednie próbki byłyby skorelowane.
	a := mix(seed ^ mix(uint64(index)<<8|uint64(symbologyIndex(sym))))
	r := rand.New(rand.NewPCG(a, mix(a)))
	s := Sample{Index: index, Symbology: sym}
	switch sym {
	case QR:
		genQR(r, &s)
	case DataMatrix:
		genDataMatrix(r, &s)
	case Code128:
		genCode128(r, &s)
	case GS1128:
		s.Class, s.GS1 = "gs1", true
		s.Elements, s.Data = gs1Elements(r, 48)
	case EAN13:
		s.Class, s.Data = "digits", withCheckDigit(digits(r, 12))
	case EAN8:
		s.Class, s.Data = "digits", withCheckDigit(digits(r, 7))
	case UPCA:
		s.Class, s.Data = "digits", withCheckDigit(digits(r, 11))
	case ITF14:
		s.Class, s.Data = "digits", withCheckDigit(digits(r, 13))
	case PDF417:
		genPDF417(r, &s)
	default:
		panic(fmt.Sprintf("gen: unknown symbology %q", sym))
	}
	return s
}

// Samples zwraca próbki o numerach 0..n-1.
func Samples(sym Symbology, seed uint64, n int) []Sample {
	out := make([]Sample, n)
	for i := range out {
		out[i] = One(sym, seed, i)
	}
	return out
}

// mix to finalizator SplitMix64 (Steele, Lea, Flood, „Fast splittable pseudorandom number generators”, 2014).
func mix(x uint64) uint64 {
	x += 0x9E3779B97F4A7C15
	x = (x ^ x>>30) * 0xBF58476D1CE4E5B9
	x = (x ^ x>>27) * 0x94D049BB133111EB
	return x ^ x>>31
}

func symbologyIndex(sym Symbology) int {
	for i, s := range Symbologies {
		if s == sym {
			return i
		}
	}
	panic(fmt.Sprintf("gen: unknown symbology %q", sym))
}

// QRClasses to klasy danych QR. Klasa i poziom korekcji wynikają z numeru próbki, więc każda para klasa × poziom
// ma równy udział; długość jest losowa.
var QRClasses = []string{"numeric", "alnum", "ascii", "url", "utf8", "kana", "binary", "mixed", "gs1"}

var qrLevels = []string{"L", "M", "Q", "H"}

// Największa pojemność QR (wersja 40) według poziomu L, M, Q, H: cyfry, znaki alfanumeryczne, bajty, znaki kanji.
// Wartości publicznie znane; służą tylko do doboru długości, pojemność sprawdza koder.
var (
	qrMaxNumeric = [4]int{7089, 5596, 3993, 3057}
	qrMaxAlnum   = [4]int{4296, 3391, 2420, 1852}
	qrMaxBytes   = [4]int{2953, 2331, 1663, 1273}
	qrMaxKanji   = [4]int{1817, 1435, 1024, 784}
)

const (
	digitSet = "0123456789"
	alnumSet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:"
	upperSet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lowerSet = "abcdefghijklmnopqrstuvwxyz"
	urlSet   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~"
)

func genQR(r *rand.Rand, s *Sample) {
	s.Class = QRClasses[s.Index%len(QRClasses)]
	lv := (s.Index / len(QRClasses)) % len(qrLevels)
	s.Level = qrLevels[lv]
	switch s.Class {
	case "numeric":
		s.Data = fromSet(r, digitSet, spread(r, qrMaxNumeric[lv]))
	case "alnum":
		s.Data = fromSet(r, alnumSet, spread(r, qrMaxAlnum[lv]))
	case "ascii":
		s.Data = printable(r, spread(r, qrMaxBytes[lv]))
	case "url":
		s.Data = url(r)
	case "utf8":
		s.Data = utf8Text(r, spread(r, qrMaxBytes[lv]/2))
	case "kana":
		s.Data = kana(r, spread(r, qrMaxKanji[lv]))
	case "binary":
		s.Data = binary(r, spread(r, qrMaxBytes[lv]))
	case "mixed":
		s.Data = mixed(r, spread(r, qrMaxBytes[lv]), []func(*rand.Rand, int) []byte{
			func(r *rand.Rand, n int) []byte { return fromSet(r, digitSet, n) },
			func(r *rand.Rand, n int) []byte { return fromSet(r, alnumSet, n) },
			printable,
			kana,
		})
	case "gs1":
		s.GS1 = true
		s.Elements, s.Data = gs1Elements(r, 20+r.IntN(180))
	}
}

// DataMatrixClasses to klasy danych Data Matrix: po jednej na każde kodowanie ECC 200, mieszane i GS1.
var DataMatrixClasses = []string{"digits", "ascii", "upper", "lower", "x12", "edifact", "binary", "mixed", "gs1"}

// Największa pojemność Data Matrix 144×144: cyfry, znaki C40 i Text, bajty Base 256.
const (
	dmMaxDigits = 3116
	dmMaxC40    = 2335
	dmMaxBytes  = 1555
)

func genDataMatrix(r *rand.Rand, s *Sample) {
	s.Class = DataMatrixClasses[s.Index%len(DataMatrixClasses)]
	// Co czwarta próbka w obrębie klasy prosi o prostokąt; prostokąty mieszczą najwyżej 49 słów danych (16×48),
	// więc dane są krótkie.
	s.Rect = (s.Index/len(DataMatrixClasses))%4 == 3
	limit := func(max, rectMax int) int {
		if s.Rect {
			return 1 + r.IntN(rectMax)
		}
		return spread(r, max)
	}
	switch s.Class {
	case "digits":
		s.Data = fromSet(r, digitSet, limit(dmMaxDigits, 98))
	case "ascii":
		s.Data = printable(r, limit(dmMaxBytes, 47))
	case "upper":
		s.Data = fromSet(r, upperSet+digitSet+" ", limit(dmMaxC40, 72))
	case "lower":
		s.Data = fromSet(r, lowerSet+digitSet+" ", limit(dmMaxC40, 72))
	case "x12":
		s.Data = fromSet(r, upperSet+digitSet+" \r*>", limit(dmMaxC40, 72))
	case "edifact":
		s.Data = edifact(r, limit(dmMaxBytes, 60))
	case "binary":
		s.Data = binary(r, limit(dmMaxBytes, 45))
	case "mixed":
		s.Data = mixed(r, limit(dmMaxBytes, 45), []func(*rand.Rand, int) []byte{
			func(r *rand.Rand, n int) []byte { return fromSet(r, digitSet, n) },
			func(r *rand.Rand, n int) []byte { return fromSet(r, upperSet+digitSet+" ", n) },
			func(r *rand.Rand, n int) []byte { return fromSet(r, lowerSet+digitSet+" ", n) },
			printable,
			binary,
		})
	case "gs1":
		s.GS1 = true
		max := 20 + r.IntN(180)
		if s.Rect {
			max = 20 + r.IntN(40)
		}
		s.Elements, s.Data = gs1Elements(r, max)
	}
}

// Code128Classes to klasy danych Code 128: "digits" ćwiczy zestaw C (także nieparzystą liczbę cyfr), "control"
// zestaw A, "ascii" zestaw B, "mixed" przełączanie.
var Code128Classes = []string{"digits", "ascii", "upper", "control", "mixed"}

func genCode128(r *rand.Rand, s *Sample) {
	s.Class = Code128Classes[s.Index%len(Code128Classes)]
	n := 1 + r.IntN(40)
	switch s.Class {
	case "digits":
		s.Data = fromSet(r, digitSet, n)
	case "ascii":
		s.Data = printable(r, n)
	case "upper":
		s.Data = fromSet(r, upperSet+digitSet+" -./", n)
	case "control":
		// Znaki sterujące 0x01–0x1F przeplatane wielkimi literami. Bez NUL: programy odniesienia przekazują dane
		// jako napisy C.
		s.Data = make([]byte, n)
		for i := range s.Data {
			if r.IntN(3) == 0 {
				s.Data[i] = byte(1 + r.IntN(31))
			} else {
				s.Data[i] = upperSet[r.IntN(len(upperSet))]
			}
		}
	case "mixed":
		s.Data = mixed(r, n, []func(*rand.Rand, int) []byte{
			func(r *rand.Rand, n int) []byte { return fromSet(r, digitSet, n) },
			func(r *rand.Rand, n int) []byte { return fromSet(r, upperSet, n) },
			func(r *rand.Rand, n int) []byte { return fromSet(r, lowerSet, n) },
			printable,
		})
	}
}

// PDF417Classes to klasy danych PDF417: "digits" ćwiczy tryb liczbowy, "upper" i "text" podtryby tekstowe,
// "binary" i "utf8" tryb bajtowy, "mixed" przełączanie trybów.
var PDF417Classes = []string{"digits", "upper", "text", "ascii", "utf8", "binary", "mixed"}

// genPDF417: klasa i poziom korekcji wynikają z numeru próbki (poziomy 0–8 i wybór kodera, równe udziały);
// co druga dziesiątka próbek w klasie wymusza losową liczbę kolumn. Długość jest skalowana do miejsca, jakie
// zostaje po słowach korekcji, żeby odmowy „za dużo danych” nie dominowały.
func genPDF417(r *rand.Rand, s *Sample) {
	s.Class = PDF417Classes[s.Index%len(PDF417Classes)]
	block := s.Index / len(PDF417Classes)
	room := 925
	if lv := block % 10; lv < 9 {
		s.Level = string(rune('0' + lv))
		room = 928 - 2<<lv - 3
	} else {
		room = 925 - 64
	}
	if block/10%2 == 1 {
		s.Columns = 1 + r.IntN(30)
	}
	limit := func(perCodeword float64) int { return spread(r, int(float64(room)*perCodeword)) }
	text := func(r *rand.Rand, n int) []byte {
		return fromSet(r, upperSet+lowerSet+lowerSet+digitSet+"   .,;:-/()'\"\r\n", n)
	}
	switch s.Class {
	case "digits":
		s.Data = fromSet(r, digitSet, limit(2.9))
	case "upper":
		s.Data = fromSet(r, upperSet+" ", limit(2))
	case "text":
		s.Data = text(r, limit(1.5))
	case "ascii":
		s.Data = printable(r, limit(1.2))
	case "utf8":
		s.Data = utf8Text(r, limit(0.5))
	case "binary":
		s.Data = binary(r, limit(1.2))
	case "mixed":
		s.Data = mixed(r, limit(1.2), []func(*rand.Rand, int) []byte{
			func(r *rand.Rand, n int) []byte { return fromSet(r, digitSet, n) },
			func(r *rand.Rand, n int) []byte { return fromSet(r, upperSet+" ", n) },
			text,
			printable,
			binary,
		})
	}
}

// spread losuje długość od 1 do max tak, żeby pierwiastek z długości miał rozkład równomierny. Pojemność symboli
// 2D rośnie mniej więcej z kwadratem boku, więc próbki rozkładają się w przybliżeniu równo na wersje i rozmiary
// zamiast skupiać się w największych.
func spread(r *rand.Rand, max int) int {
	u := r.Float64() * math.Sqrt(float64(max))
	n := int(u * u)
	if n < 1 {
		n = 1
	}
	if n > max {
		n = max
	}
	return n
}

func fromSet(r *rand.Rand, set string, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = set[r.IntN(len(set))]
	}
	return b
}

func digits(r *rand.Rand, n int) []byte { return fromSet(r, digitSet, n) }

// printable zwraca n drukowalnych znaków ASCII (0x20–0x7E).
func printable(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(0x20 + r.IntN(0x7F-0x20))
	}
	return b
}

// edifact zwraca n znaków z zakresu kodowania EDIFACT (0x20–0x5E).
func edifact(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(0x20 + r.IntN(0x5F-0x20))
	}
	return b
}

func binary(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.UintN(256))
	}
	return b
}

// kana zwraca n znaków hiragany i katakany w UTF-8. Oba zakresy leżą w JIS X 0208, więc mieszczą się w trybie
// kanji QR; pełną tabelę kanji sprawdzają testy pakietu qr.
func kana(r *rand.Rand, n int) []byte {
	b := make([]byte, 0, 3*n)
	for i := 0; i < n; i++ {
		var c rune
		if r.IntN(2) == 0 {
			c = rune(0x3041 + r.IntN(0x3094-0x3041)) // ぁ–ん
		} else {
			c = rune(0x30A1 + r.IntN(0x30F7-0x30A1)) // ァ–ヶ
		}
		b = append(b, string(c)...)
	}
	return b
}

// utf8Text zwraca około n znaków z kilku pism: łacińskiego ze znakami diakrytycznymi (w tym polskimi spoza
// ISO 8859-1), greckiego, cyrylicy, CJK i emoji spoza płaszczyzny podstawowej.
func utf8Text(r *rand.Rand, n int) []byte {
	ranges := [][2]rune{
		{0x20, 0x7E}, {0xA1, 0xFF}, {0x100, 0x17F}, {0x391, 0x3A1}, {0x3B1, 0x3C9},
		{0x410, 0x44F}, {0x4E00, 0x4FFF}, {0x1F600, 0x1F64F},
	}
	b := make([]byte, 0, 2*n)
	for i := 0; i < n; i++ {
		rg := ranges[r.IntN(len(ranges))]
		b = append(b, string(rg[0]+rune(r.IntN(int(rg[1]-rg[0])+1)))...)
	}
	return b
}

// url zwraca adres podobny do tych z wydruków dokumentów: około 40–90 znaków.
func url(r *rand.Rand) []byte {
	b := []byte("https://")
	b = append(b, fromSet(r, lowerSet, 3+r.IntN(10))...)
	b = append(b, ".example.com"...)
	for seg := 1 + r.IntN(4); seg > 0; seg-- {
		b = append(b, '/')
		b = append(b, fromSet(r, urlSet, 1+r.IntN(12))...)
	}
	if r.IntN(3) == 0 {
		b = append(b, "?v="...)
		b = append(b, fromSet(r, digitSet, 1+r.IntN(4))...)
	}
	return b
}

// mixed składa około n bajtów z odcinków różnych klas, żeby ćwiczyć podział na segmenty i przełączanie kodowań.
func mixed(r *rand.Rand, n int, parts []func(*rand.Rand, int) []byte) []byte {
	var b []byte
	for len(b) < n {
		k := 1 + r.IntN(24)
		if k > n-len(b) {
			k = n - len(b)
		}
		b = append(b, parts[r.IntN(len(parts))](r, k)...)
	}
	return b
}

// CheckDigit liczy cyfrę kontrolną GS1 (mod 10, wagi 3 i 1 od prawej) dla cyfr bez cyfry kontrolnej.
// To niezależna od pakietu gs1 kopia na potrzeby generatora; testy gs1 porównują obie.
func CheckDigit(body []byte) byte {
	sum := 0
	for i := range body {
		d := int(body[len(body)-1-i] - '0')
		if i%2 == 0 {
			sum += 3 * d
		} else {
			sum += d
		}
	}
	return byte('0' + (10-sum%10)%10)
}

func withCheckDigit(body []byte) []byte { return append(body, CheckDigit(body)) }
