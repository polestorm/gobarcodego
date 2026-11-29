package pdf417

import "sync"

// Zamiana danych na słowa kodowe (bez długości, wypełnienia i korekcji).
//
// Trzy tryby (Wikipedia, „PDF417”; opis w patencie US 5 243 655):
//   - tekstowy: znaki jako wartości 0–29 w jednym z czterech podtrybów (wielkie litery, małe litery, mieszany,
//     interpunkcja), dwie wartości na słowo (30 · pierwsza + druga); symbol zaczyna się w tym trybie, w podtrybie
//     wielkich liter;
//   - bajtowy (słowo 901 albo 924): sześć bajtów jako pięć słów w systemie o podstawie 900, reszta po jednym
//     bajcie na słowo; 924, gdy liczba bajtów dzieli się przez 6; słowo 913 w trybie tekstowym zapisuje jeden bajt;
//   - liczbowy (słowo 902): do 44 cyfr poprzedzonych cyfrą 1 jako liczba w systemie o podstawie 900.
//
// Słowo 900 wraca do trybu tekstowego (podtryb wielkich liter).
//
// Najkrótszy ciąg słów wybiera programowanie dynamiczne po pozycji w danych i stanie kodera. Koszt liczymy
// w połówkach słowa, bo wartość trybu tekstowego zajmuje pół słowa.

const (
	latchText    = 900
	latchByte    = 901
	latchNumeric = 902
	shiftByte    = 913
	latchByte6   = 924
	padCodeword  = 900
)

// Podtryby tekstowe.
const (
	subAlpha = iota
	subLower
	subMixed
	subPunct
)

// Wartości przełączające podtryb.
const (
	valueLL = 27 // do małych liter (z wielkich i z mieszanego)
	valueAS = 27 // w małych literach: jedna wielka litera
	valueML = 28 // do mieszanego (z wielkich i małych liter)
	valueAL = 28 // w mieszanym: do wielkich liter
	valuePL = 25 // w mieszanym: do interpunkcji
	valuePS = 29 // jedna wartość z interpunkcji (z wielkich, małych, mieszanego)
	valuePA = 29 // w interpunkcji: do wielkich liter
)

const (
	mixedChars = "0123456789&\r\t,:#-.$/+%*=^"
	punctChars = ";<>@[\\]_`~!\r\t,:\n-.$/\"|*()?{}'"
)

// textValue[s][c] to wartość znaku c w podtrybie s albo −1.
var textValue = func() (t [4][256]int8) {
	for s := range t {
		for c := range t[s] {
			t[s][c] = -1
		}
	}
	for i := 0; i < 26; i++ {
		t[subAlpha]['A'+i] = int8(i)
		t[subLower]['a'+i] = int8(i)
	}
	t[subAlpha][' '], t[subLower][' '], t[subMixed][' '] = 26, 26, 26
	for i := 0; i < len(mixedChars); i++ {
		t[subMixed][mixedChars[i]] = int8(i)
	}
	for i := 0; i < len(punctChars); i++ {
		t[subPunct][punctChars[i]] = int8(i)
	}
	return t
}()

// textLatch[a][b] to wartości, które przełączają podtryb a na b (najkrótsza droga); pusta dla a = b.
var textLatch = [4][4][]int8{
	subAlpha: {subLower: {valueLL}, subMixed: {valueML}, subPunct: {valueML, valuePL}},
	subLower: {subAlpha: {valueML, valueAL}, subMixed: {valueML}, subPunct: {valueML, valuePL}},
	subMixed: {subAlpha: {valueAL}, subLower: {valueLL}, subPunct: {valuePL}},
	subPunct: {subAlpha: {valuePA}, subLower: {valuePA, valueLL}, subMixed: {valuePA, valueML}},
}

// Stany kodera: tekst (podtryb × parzystość liczby wartości), bajty (liczba bajtów w bieżącej szóstce), cyfry
// (liczba cyfr w bieżącej grupie do 44).
const (
	stText    = 0          // + 2·podtryb + parzystość
	stByte    = 8          // + 0–5
	stNumeric = stByte + 6 // + 0–44
	// stAlphaAfterPunct: wielkie litery, parzysta liczba wartości, a ostatnią wartością było przejście
	// z interpunkcji (29). Z tego stanu nie zapisujemy bajtu słowem 913: dekoder pdf417decoder pomija wartość
	// 29 stojącą na końcu słowa przed słowem sterującym, także wtedy, gdy w interpunkcji oznacza ona powrót do
	// wielkich liter (pomiar 2026-11-29, docs/adr/0006-pdf417.md), i dalszy tekst czyta w złym podtrybie.
	stAlphaAfterPunct = stNumeric + 45
	numStates         = stAlphaAfterPunct + 1
)

// finalOrder to kolejność, w której wybieramy stan końcowy.
var finalOrder = func() []int {
	order := []int{stText, stAlphaAfterPunct}
	for s := stText + 1; s < stAlphaAfterPunct; s++ {
		order = append(order, s)
	}
	return order
}()

// textState rozkłada stan trybu tekstowego na podtryb i parzystość.
func textState(st int) (sub, parity int, ok bool) {
	switch {
	case st < stByte:
		return st / 2, st % 2, true
	case st == stAlphaAfterPunct:
		return subAlpha, 0, true
	}
	return 0, 0, false
}

// Rodzaje kroków planu.
const (
	opNone      = iota
	opValue     // jedna wartość tekstowa a
	opValues    // dwie wartości tekstowe a, b (przełączenie na jeden znak i znak; dwuwartościowa zmiana podtrybu)
	opLatchText // słowo 900
	opLatchByte // słowo 901 albo 924, zależnie od długości ciągu bajtów
	opLatchNum  // słowo 902
	opShiftByte // słowo 913 i bajt a
	opByte      // bajt a w trybie bajtowym
	opDigit     // cyfra a w trybie liczbowym
)

type step struct {
	prev     uint8 // stan poprzedni
	op       uint8
	a, b     uint8
	consumed bool // krok zużył znak danych (poprzedni stan leży na poprzedniej pozycji)
}

const infinite = int32(1) << 30

var stepPool = sync.Pool{New: func() any { return new([][numStates]step) }}

// plan liczy najkrótszy zapis danych i zwraca słowa kodowe.
func plan(data []byte) []int {
	n := len(data)
	// Koszty są potrzebne tylko dla bieżącej i następnej pozycji; kroki dla wszystkich, do odtworzenia planu.
	// Tablica kroków wraca do puli, żeby kodowanie wielu symboli nie zajmowało za każdym razem nowej pamięci.
	var cost [2][numStates]int32
	buf := stepPool.Get().(*[][numStates]step)
	defer stepPool.Put(buf)
	if cap(*buf) < n+1 {
		*buf = make([][numStates]step, n+1)
	}
	steps := (*buf)[:n+1]
	for s := range cost[0] {
		cost[0][s] = infinite
	}
	cost[0][stText] = 0
	for s := range steps[0] {
		steps[0][s] = step{}
	}
	// relax poprawia koszt stanu to na pozycji i; pozycja i ma koszty w cost[i%2].
	relax := func(i int, to int, c int32, st step) bool {
		if c < cost[i%2][to] {
			cost[i%2][to], steps[i][to] = c, st
			return true
		}
		return false
	}
	for i := 0; i <= n; i++ {
		cur := &cost[i%2]
		if i < n {
			for s := range cost[(i+1)%2] {
				cost[(i+1)%2][s] = infinite
			}
			for s := range steps[i+1] {
				steps[i+1][s] = step{}
			}
		}
		// Przejścia bez zużycia znaku: zmiany podtrybu i trybu. Powtarzamy, aż nic się nie poprawi.
		for changed := true; changed; {
			changed = false
			for from := 0; from < numStates; from++ {
				c := cur[from]
				if c == infinite {
					continue
				}
				sub, parity, isText := textState(from)
				switch {
				case isText:
					for to := 0; to < 4; to++ {
						l := textLatch[sub][to]
						switch len(l) {
						case 1:
							target := stText + 2*to + 1 - parity
							if sub == subPunct && to == subAlpha && parity == 1 {
								target = stAlphaAfterPunct
							}
							changed = relax(i, target, c+1, step{prev: uint8(from), op: opValue, a: uint8(l[0])}) || changed
						case 2:
							changed = relax(i, stText+2*to+parity, c+2, step{prev: uint8(from), op: opValues, a: uint8(l[0]), b: uint8(l[1])}) || changed
						}
					}
					if parity == 0 {
						changed = relax(i, stByte, c+2, step{prev: uint8(from), op: opLatchByte}) || changed
						changed = relax(i, stNumeric, c+2, step{prev: uint8(from), op: opLatchNum}) || changed
					}
				case from < stNumeric:
					changed = relax(i, stText, c+2, step{prev: uint8(from), op: opLatchText}) || changed
					changed = relax(i, stNumeric, c+2, step{prev: uint8(from), op: opLatchNum}) || changed
				default:
					changed = relax(i, stText, c+2, step{prev: uint8(from), op: opLatchText}) || changed
					changed = relax(i, stByte, c+2, step{prev: uint8(from), op: opLatchByte}) || changed
				}
			}
		}
		if i == n {
			break
		}
		ch := data[i]
		for from := 0; from < numStates; from++ {
			c := cur[from]
			if c == infinite {
				continue
			}
			sub, parity, isText := textState(from)
			switch {
			case isText:
				same := stText + 2*sub + parity // ten sam podtryb i parzystość, ale ostatnia wartość to już nie 29
				if v := textValue[sub][ch]; v >= 0 {
					relax(i+1, same^1, c+1, step{prev: uint8(from), op: opValue, a: uint8(v), consumed: true})
				}
				if v := textValue[subPunct][ch]; v >= 0 && sub != subPunct {
					relax(i+1, same, c+2, step{prev: uint8(from), op: opValues, a: valuePS, b: uint8(v), consumed: true})
				}
				if v := textValue[subAlpha][ch]; v >= 0 && sub == subLower {
					relax(i+1, same, c+2, step{prev: uint8(from), op: opValues, a: valueAS, b: uint8(v), consumed: true})
				}
				if parity == 0 && from != stAlphaAfterPunct {
					relax(i+1, same, c+4, step{prev: uint8(from), op: opShiftByte, a: ch, consumed: true})
				}
			case from < stNumeric:
				k := from - stByte
				add := int32(2)
				if k == 5 {
					add = 0 // szósty bajt: sześć bajtów zajmuje pięć słów
				}
				relax(i+1, stByte+(k+1)%6, c+add, step{prev: uint8(from), op: opByte, a: ch, consumed: true})
			default:
				if ch < '0' || ch > '9' {
					continue
				}
				d := from - stNumeric + 1
				if d == 45 {
					d = 1
				}
				add := int32(0)
				if d == 1 || d%3 == 0 { // grupa d cyfr zajmuje d div 3 + 1 słów
					add = 2
				}
				relax(i+1, stNumeric+d, c+add, step{prev: uint8(from), op: opDigit, a: ch, consumed: true})
			}
		}
	}
	// Koniec: tryb tekstowy musi mieć parzystą liczbę wartości (zmiana podtrybu służy za wypełnienie).
	// Przy równym koszcie wygrywa stan o najniższym numerze; stAlphaAfterPunct liczy się jak wielkie litery.
	best := -1
	for _, s := range finalOrder {
		if s < stByte && s%2 == 1 {
			continue
		}
		if cost[n%2][s] < infinite && (best < 0 || cost[n%2][s] < cost[n%2][best]) {
			best = s
		}
	}
	var path []step
	for i, s := n, best; steps[i][s].op != opNone; {
		st := steps[i][s]
		path = append(path, st)
		if st.consumed {
			i--
		}
		s = int(st.prev)
	}
	return emit(path)
}

// emit zamienia kroki planu (od ostatniego do pierwszego) na słowa kodowe.
func emit(path []step) []int {
	var (
		out    []int
		half   = -1 // pierwsza wartość niepełnej pary tekstowej
		bytes  []byte
		digits []byte
		mode   = opLatchText
	)
	value := func(v uint8) {
		if half < 0 {
			half = int(v)
			return
		}
		out = append(out, 30*half+int(v))
		half = -1
	}
	flush := func() {
		switch mode {
		case opLatchByte:
			if len(bytes)%6 == 0 {
				out = append(out, latchByte6)
			} else {
				out = append(out, latchByte)
			}
			for len(bytes) >= 6 {
				var v uint64
				for _, b := range bytes[:6] {
					v = v<<8 | uint64(b)
				}
				var g [5]int
				for i := 4; i >= 0; i-- {
					g[i] = int(v % 900)
					v /= 900
				}
				out = append(out, g[:]...)
				bytes = bytes[6:]
			}
			for _, b := range bytes {
				out = append(out, int(b))
			}
			bytes = bytes[:0]
		case opLatchNum:
			out = append(out, latchNumeric)
			for len(digits) > 0 {
				n := min(len(digits), 44)
				out = appendNumeric(out, digits[:n])
				digits = digits[n:]
			}
		}
	}
	for i := len(path) - 1; i >= 0; i-- {
		st := path[i]
		switch st.op {
		case opValue:
			value(st.a)
		case opValues:
			value(st.a)
			value(st.b)
		case opShiftByte:
			out = append(out, shiftByte, int(st.a))
		case opByte:
			bytes = append(bytes, st.a)
		case opDigit:
			digits = append(digits, st.a)
		case opLatchText:
			flush()
			out = append(out, latchText)
			mode = opLatchText
		case opLatchByte, opLatchNum:
			flush()
			mode = int(st.op)
		}
	}
	flush()
	return out
}

// appendNumeric dopisuje grupę najwyżej 44 cyfr: liczbę „1” + cyfry w systemie o podstawie 900, od
// najstarszego słowa; grupa d cyfr daje d div 3 + 1 słów.
func appendNumeric(out []int, digits []byte) []int {
	// Liczba dziesiętna w tablicy cyfr; dzielimy ją wielokrotnie przez 900.
	num := make([]int, 0, len(digits)+1)
	num = append(num, 1)
	for _, d := range digits {
		num = append(num, int(d-'0'))
	}
	count := len(digits)/3 + 1
	start := len(out)
	out = append(out, make([]int, count)...)
	for k := count - 1; k >= 0; k-- {
		rem := 0
		for i, d := range num {
			cur := rem*10 + d
			num[i], rem = cur/900, cur%900
		}
		out[start+k] = rem
	}
	return out
}
