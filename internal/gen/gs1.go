package gen

import (
	"fmt"
	"math/rand/v2"
)

// gs1AI opisuje identyfikator zastosowania na potrzeby generatora. To celowo mały wybór z GS1 General
// Specifications (rozdział 3, tabela identyfikatorów): po kilka AI każdego rodzaju. Pełna tabela należy do
// pakietu gs1 i ma własne testy; generator nie może z niej korzystać, bo ma być niezależny od kodu, który
// pomaga sprawdzać.
type gs1AI struct {
	ai string
	// predefined: AI z tabeli długości z góry określonych (GS1 General Specifications, „Element strings with
	// predefined length using GS1 Application Identifiers”); po takim elemencie nie stawia się FNC1.
	predefined bool
	value      func(r *rand.Rand) []byte
}

const gs1AlnumSet = upperSet + lowerSet + digitSet + "-./"

func gs1Digits(n int) func(*rand.Rand) []byte {
	return func(r *rand.Rand) []byte { return digits(r, n) }
}

func gs1Checked(n int) func(*rand.Rand) []byte {
	return func(r *rand.Rand) []byte { return withCheckDigit(digits(r, n-1)) }
}

func gs1Var(set string, max int) func(*rand.Rand) []byte {
	return func(r *rand.Rand) []byte { return fromSet(r, set, 1+r.IntN(max)) }
}

// gs1Date zwraca datę RRMMDD z dniem 01–28, poprawną w każdym miesiącu.
func gs1Date(r *rand.Rand) []byte {
	return []byte(fmt.Sprintf("%02d%02d%02d", r.IntN(100), 1+r.IntN(12), 1+r.IntN(28)))
}

var gs1AIs = []gs1AI{
	{"00", true, gs1Checked(18)},            // SSCC
	{"01", true, gs1Checked(14)},            // GTIN
	{"10", false, gs1Var(gs1AlnumSet, 20)},  // partia
	{"11", true, gs1Date},                   // data produkcji
	{"15", true, gs1Date},                   // najlepiej spożyć przed
	{"17", true, gs1Date},                   // data ważności
	{"21", false, gs1Var(gs1AlnumSet, 20)},  // numer seryjny
	{"240", false, gs1Var(gs1AlnumSet, 30)}, // dodatkowy identyfikator wyrobu
	{"30", false, gs1Var(digitSet, 8)},      // liczba sztuk
	{"3103", true, gs1Digits(6)},            // masa netto w kg, trzy miejsca po przecinku
	{"37", false, gs1Var(digitSet, 8)},      // liczba jednostek handlowych
	{"400", false, gs1Var(gs1AlnumSet, 30)}, // numer zamówienia
	{"414", true, gs1Checked(13)},           // GLN miejsca
	{"7003", false, func(r *rand.Rand) []byte { // data i godzina ważności: stała długość, ale FNC1 wymagany
		return append(gs1Date(r), fmt.Sprintf("%02d%02d", r.IntN(24), r.IntN(60))...)
	}},
}

// gs1Elements losuje elementy GS1 o łącznej długości danych nie większej niż max (zawsze co najmniej jeden)
// i zwraca je w zapisie z nawiasami oraz jako dane symbolu: bez nawiasów, ze znakiem GS po elemencie spoza
// tabeli długości z góry określonych, jeśli nie jest ostatni.
func gs1Elements(r *rand.Rand, max int) (elements string, data []byte) {
	order := r.Perm(len(gs1AIs))
	type element struct {
		gs1AI
		v []byte
	}
	var chosen []element
	total := 0
	for _, i := range order {
		e := element{gs1AIs[i], gs1AIs[i].value(r)}
		n := len(e.ai) + len(e.v) + 1
		if len(chosen) > 0 && total+n > max {
			continue
		}
		chosen = append(chosen, e)
		total += n
		if r.IntN(4) == 0 {
			break
		}
	}
	for i, e := range chosen {
		elements += "(" + e.ai + ")" + string(e.v)
		data = append(data, e.ai...)
		data = append(data, e.v...)
		if !e.predefined && i < len(chosen)-1 {
			data = append(data, GS)
		}
	}
	return elements, data
}
