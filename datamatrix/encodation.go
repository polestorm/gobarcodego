package datamatrix

import "math"

// Kodowania ECC 200. Kolejność jest częścią wyniku: przy równym koszcie wygrywa wcześniejsze.
const (
	modeASCII = iota
	modeC40
	modeText
	modeX12
	modeEdifact
	modeBase256
)

// Słowa kodowe o stałym znaczeniu w kodowaniu ASCII (Wikipedia, „Data Matrix”, tabela słów kodowych).
const (
	cwPad        = 129
	cwLatchC40   = 230
	cwLatchB256  = 231
	cwFNC1       = 232
	cwUpperShift = 235
	cwLatchX12   = 238
	cwLatchText  = 239
	cwLatchEdi   = 240
	cwUnlatch    = 254
)

const gs = 0x1D

// input to dane razem z informacją, czy znak GS oznacza FNC1 (GS1 DataMatrix).
type input struct {
	data []byte
	gs1  bool
}

func (in input) fnc1(i int) bool { return in.gs1 && in.data[i] == gs }

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// oneCodeword: data[from:to] to jeden znak ASCII (nie FNC1) albo para cyfr, czyli jedno słowo ASCII.
func (in input) oneCodeword(from, to int) bool {
	switch to - from {
	case 1:
		return in.data[from] < 128 && !in.fnc1(from)
	case 2:
		return isDigit(in.data[from]) && isDigit(in.data[from+1])
	}
	return false
}

// asciiCost zwraca liczbę słów ASCII dla data[from:to] przy łączeniu cyfr w pary od lewej. Dla samego ASCII
// to liczba najmniejsza: ciąg k cyfr zajmuje zawsze ⌈k/2⌉ słów.
func (in input) asciiCost(from, to int) int {
	n := 0
	for i := from; i < to; i++ {
		switch {
		case in.fnc1(i):
		case in.data[i] >= 128:
			n++
		case isDigit(in.data[i]) && i+1 < to && isDigit(in.data[i+1]):
			i++
		}
		n++
	}
	return n
}

// c40Basic: znak z zestawu podstawowego C40 (wielkie litery) albo Text (małe litery).
func c40Basic(c byte, text bool) bool {
	if c == ' ' || isDigit(c) {
		return true
	}
	if text {
		return c >= 'a' && c <= 'z'
	}
	return c >= 'A' && c <= 'Z'
}

// c40Count zwraca liczbę wartości C40 albo Text potrzebnych na znak: 1 w zestawie podstawowym, 2 z przesunięciem,
// o 2 więcej dla znaków ≥ 128 (przesunięcie 2 i wartość 30, potem znak pomniejszony o 128).
func c40Count(c byte, text bool) int {
	n := 0
	if c >= 128 {
		n, c = 2, c-128
	}
	if c40Basic(c, text) {
		return n + 1
	}
	return n + 2
}

// appendC40 dopisuje wartości C40 albo Text znaku c.
func appendC40(dst []byte, c byte, text bool) []byte {
	if c >= 128 {
		dst, c = append(dst, 1, 30), c-128
	}
	switch {
	case c == ' ':
		return append(dst, 3)
	case isDigit(c):
		return append(dst, c-'0'+4)
	case c40Basic(c, text):
		return append(dst, c&0x1F+13) // 'A' i 'a' mają pięć młodszych bitów równe 1
	case c < 32:
		return append(dst, 0, c)
	case c <= 47:
		return append(dst, 1, c-33)
	case c <= 64:
		return append(dst, 1, c-58+15)
	case c >= 91 && c <= 95:
		return append(dst, 1, c-91+22)
	case text && c >= 'A' && c <= 'Z':
		return append(dst, 2, c-64)
	}
	return append(dst, 2, c-96)
}

// x12Value zwraca wartość znaku w kodowaniu X12; ok jest fałszem dla znaków spoza zestawu.
func x12Value(c byte) (v byte, ok bool) {
	switch {
	case c == '\r':
		return 0, true
	case c == '*':
		return 1, true
	case c == '>':
		return 2, true
	case c == ' ':
		return 3, true
	case isDigit(c):
		return c - '0' + 4, true
	case c >= 'A' && c <= 'Z':
		return c - 'A' + 14, true
	}
	return 0, false
}

func isEdifact(c byte) bool { return c >= 32 && c <= 94 }

// Stany przeglądu kodowań. Dla C40, Text i X12 stan niesie liczbę wartości czekających na pełną trójkę, dla
// EDIFACT liczbę wartości w niepełnej czwórce. stBase256 to ciąg Base 256 z dwubajtową długością; ciągi do 249
// bajtów są krawędziami z ASCII do ASCII (viaBase256).
const (
	stASCII   = 0
	stC40     = 1
	stText    = 4
	stX12     = 7
	stEdifact = 10
	stBase256 = 14
	numStates = 15

	viaBase256 = numStates // znacznik poprzednika: krótki ciąg Base 256 zakończony w ASCII
)

const inf = math.MaxInt32 / 2

// maxShortBase256 to największa długość Base 256 zapisywana w jednym słowie.
const maxShortBase256 = 249

type back struct {
	state int8
	pos   int32
}

// run to ciąg znaków data[start:end] w jednym kodowaniu.
type run struct {
	mode, start, end int
}

// plan to wynik przeglądu kodowań: dla każdej pozycji i stanu najmniejsza liczba słów, którą da się tam dojść.
type plan struct {
	in   input
	cost [][numStates]int32
	from [][numStates]back
}

func stateMode(s int) int {
	switch {
	case s == stASCII:
		return modeASCII
	case s < stText:
		return modeC40
	case s < stX12:
		return modeText
	case s < stEdifact:
		return modeX12
	case s < stBase256:
		return modeEdifact
	}
	return modeBase256
}

// newPlan liczy najtańsze dojście do każdego stanu programowaniem dynamicznym po pozycjach. Koszt to liczba
// pełnych słów: w C40, Text i X12 dwa słowa dolicza się, gdy trójka wartości się zamyka, w EDIFACT słowo
// dolicza każda z pierwszych trzech wartości czwórki.
func newPlan(in input) *plan {
	n := len(in.data)
	p := &plan{in: in, cost: make([][numStates]int32, n+1), from: make([][numStates]back, n+1)}
	for i := range p.cost {
		for s := range p.cost[i] {
			p.cost[i][s] = inf
		}
	}
	if in.gs1 {
		p.cost[0][stASCII] = 1 // FNC1 na pierwszej pozycji
	} else {
		p.cost[0][stASCII] = 0
	}
	relax := func(i, s int, c int32, ps, pi int) {
		if c < p.cost[i][s] {
			p.cost[i][s] = c
			p.from[i][s] = back{int8(ps), int32(pi)}
		}
	}
	for i := 0; i <= n; i++ {
		cur := &p.cost[i]
		// Powroty do ASCII w tej samej pozycji.
		for _, s := range [3]int{stC40, stText, stX12} {
			if cur[s] < inf {
				relax(i, stASCII, cur[s]+1, s, i)
			}
		}
		for ph := 0; ph < 4; ph++ {
			if c := cur[stEdifact+ph]; c < inf {
				if ph < 3 {
					c++
				}
				relax(i, stASCII, c, stEdifact+ph, i)
			}
		}
		if cur[stBase256] < inf {
			relax(i, stASCII, cur[stBase256], stBase256, i)
		}
		if i == n {
			break
		}
		// Przełączenia z ASCII.
		if a := cur[stASCII]; a < inf {
			relax(i, stC40, a+1, stASCII, i)
			relax(i, stText, a+1, stASCII, i)
			relax(i, stX12, a+1, stASCII, i)
			relax(i, stEdifact, a+1, stASCII, i)
			relax(i, stBase256, a+3, stASCII, i)
		}
		c, f := in.data[i], in.fnc1(i)
		if a := cur[stASCII]; a < inf {
			switch {
			case f || c < 128:
				relax(i+1, stASCII, a+1, stASCII, i)
			default:
				relax(i+1, stASCII, a+2, stASCII, i)
			}
			if isDigit(c) && i+1 < n && isDigit(in.data[i+1]) {
				relax(i+2, stASCII, a+1, stASCII, i)
			}
			for j := i + 1; j <= n && j-i <= maxShortBase256 && !in.fnc1(j-1); j++ {
				relax(j, stASCII, a+2+int32(j-i), viaBase256, i)
			}
		}
		for _, base := range [2]int{stC40, stText} {
			v := 2 // FNC1: przesunięcie 2 i wartość 27
			if !f {
				v = c40Count(c, base == stText)
			}
			for ph := 0; ph < 3; ph++ {
				if k := cur[base+ph]; k < inf {
					relax(i+1, base+(ph+v)%3, k+int32(2*((ph+v)/3)), base+ph, i)
				}
			}
		}
		if _, ok := x12Value(c); ok && !f {
			for ph := 0; ph < 3; ph++ {
				if k := cur[stX12+ph]; k < inf {
					relax(i+1, stX12+(ph+1)%3, k+int32(2*((ph+1)/3)), stX12+ph, i)
				}
			}
		}
		if isEdifact(c) && !f {
			for ph := 0; ph < 4; ph++ {
				if k := cur[stEdifact+ph]; k < inf {
					if ph < 3 {
						k++
					}
					relax(i+1, stEdifact+(ph+1)%4, k, stEdifact+ph, i)
				}
			}
		}
		if k := cur[stBase256]; k < inf && !f {
			relax(i+1, stBase256, k+1, stBase256, i)
		}
	}
	return p
}

// runs odtwarza ciągi kodowań najtańszego dojścia do stanu s w pozycji i; resztę danych data[i:] dopisuje
// jako ciąg ASCII (zakończenia z domyślnym powrotem do ASCII).
func (p *plan) runs(s, i int) []run {
	var rev []run
	if i < len(p.in.data) {
		rev = append(rev, run{modeASCII, i, len(p.in.data)})
	}
	joined := false // ostatni dopisany ciąg może jeszcze rosnąć w lewo
	for !(s == stASCII && i == 0) {
		b := p.from[i][s]
		ps, pi := int(b.state), int(b.pos)
		switch {
		case ps == viaBase256:
			rev = append(rev, run{modeBase256, pi, i})
			ps, joined = stASCII, false
		case pi == i:
			joined = false
		default:
			mode := stateMode(s)
			if joined && rev[len(rev)-1].mode == mode {
				rev[len(rev)-1].start = pi
			} else {
				rev = append(rev, run{mode, pi, i})
			}
			joined = true
		}
		s, i = ps, pi
	}
	out := make([]run, len(rev))
	for k := range rev {
		out[len(rev)-1-k] = rev[k]
	}
	return out
}

// ending to kandydat na zakończenie: stan i pozycja, od której reszta danych idzie w ASCII bez słowa powrotu.
type ending struct {
	state, pos int
}

// endings zwraca zakończenia, które według kosztów mogą zmieścić się w symbolu o capacity słowach danych,
// w kolejności prób: najpierw zwykłe (dojście do ASCII na końcu danych), potem korzystające z reguł końca
// symbolu. Koszt jest tylko warunkiem koniecznym; rozstrzyga emit, który zna liczbę słów do końca symbolu.
func (p *plan) endings(capacity int) []ending {
	n := len(p.in.data)
	limit := int32(capacity)
	var out []ending
	if p.cost[n][stASCII] <= limit {
		out = append(out, ending{stASCII, n})
	}
	for _, m := range [3]int{stC40, stText, stX12} {
		if p.cost[n][m] == limit {
			out = append(out, ending{m, n})
		}
	}
	for _, m := range [2]int{stC40, stText} {
		if p.cost[n][m+2]+2 == limit {
			out = append(out, ending{m + 2, n})
		}
	}
	for k := 1; k <= 2 && k <= n; k++ {
		if !p.in.oneCodeword(n-k, n) {
			continue
		}
		for _, m := range [3]int{stC40, stText, stX12} {
			if p.cost[n-k][m]+1 == limit {
				out = append(out, ending{m, n - k})
			}
		}
	}
	for k := 0; k <= 4 && k <= n; k++ {
		rest := limit - p.cost[n-k][stEdifact]
		if k == 0 && rest == 0 || (rest == 1 || rest == 2) && int32(p.in.asciiCost(n-k, n)) <= rest {
			out = append(out, ending{stEdifact, n - k})
		}
	}
	if p.cost[n][stBase256]-1 == limit {
		out = append(out, ending{stBase256, n})
	}
	return out
}

// emit zapisuje ciągi jako słowa danych symbolu o capacity słowach i dopełnia je wypełnieniem. Stosuje reguły
// końca symbolu (requirements/datamatrix.md, DM-009), które zależą od liczby słów pozostałych do końca. Zwraca
// fałsz, gdy ciągów nie da się poprawnie zapisać w tym symbolu.
func emit(in input, runs []run, capacity int) ([]byte, bool) {
	cw := make([]byte, 0, capacity)
	if in.gs1 {
		cw = append(cw, cwFNC1)
	}
	var vals []byte
	for idx, r := range runs {
		last := idx == len(runs)-1
		// asciiTail: po tym ciągu zostaje już tylko jeden ciąg ASCII.
		asciiTail := idx == len(runs)-2 && runs[idx+1].mode == modeASCII
		switch r.mode {
		case modeASCII:
			for i := r.start; i < r.end; i++ {
				c := in.data[i]
				switch {
				case in.fnc1(i):
					cw = append(cw, cwFNC1)
				case c >= 128:
					cw = append(cw, cwUpperShift, c-127)
				case isDigit(c) && i+1 < r.end && isDigit(in.data[i+1]):
					cw = append(cw, 130+(c-'0')*10+in.data[i+1]-'0')
					i++
				default:
					cw = append(cw, c+1)
				}
			}
		case modeC40, modeText, modeX12:
			vals = vals[:0]
			for i := r.start; i < r.end; i++ {
				switch {
				case r.mode == modeX12:
					v, ok := x12Value(in.data[i])
					if !ok || in.fnc1(i) {
						return nil, false
					}
					vals = append(vals, v)
				case in.fnc1(i):
					vals = append(vals, 1, 27)
				default:
					vals = appendC40(vals, in.data[i], r.mode == modeText)
				}
			}
			cw = append(cw, [...]byte{modeC40: cwLatchC40, modeText: cwLatchText, modeX12: cwLatchX12}[r.mode])
			padded := false
			switch len(vals) % 3 {
			case 1:
				return nil, false
			case 2:
				// Dwie ostatnie wartości i dokładnie dwa słowa do końca symbolu: trzecią wartością jest
				// przesunięcie 0.
				if !last || r.mode == modeX12 || len(cw)+2*(len(vals)/3)+2 != capacity {
					return nil, false
				}
				vals, padded = append(vals, 0), true
			}
			for k := 0; k < len(vals); k += 3 {
				v := 1600*int(vals[k]) + 40*int(vals[k+1]) + int(vals[k+2]) + 1
				cw = append(cw, byte(v>>8), byte(v))
			}
			rest := capacity - len(cw)
			switch {
			case rest < 0:
				return nil, false
			case padded || last && rest == 0:
				// Kodowanie kończy się równo z symbolem.
			case asciiTail && rest == 1 && in.oneCodeword(runs[idx+1].start, runs[idx+1].end):
				// Ostatni znak albo para cyfr w ostatnim słowie symbolu: ASCII bez słowa powrotu.
			default:
				cw = append(cw, cwUnlatch)
			}
		case modeEdifact:
			vals = vals[:0]
			for i := r.start; i < r.end; i++ {
				if !isEdifact(in.data[i]) || in.fnc1(i) {
					return nil, false
				}
				vals = append(vals, in.data[i]&0x3F)
			}
			cw = append(cw, cwLatchEdi)
			// Po pełnych czwórkach, gdy do końca symbolu zostają najwyżej dwa słowa, dekoder sam wraca do
			// ASCII: wartości kończącej się nie pisze.
			implied := false
			if len(vals)%4 == 0 && (last || asciiTail) {
				rest := capacity - len(cw) - 3*len(vals)/4
				if rest < 0 {
					return nil, false
				}
				implied = rest <= 2
			}
			if !implied {
				vals = append(vals, 31)
			}
			for k := 0; k < len(vals); k += 4 {
				// Z tego samego powodu czwórka nie może zaczynać się, gdy zostały mniej niż trzy słowa.
				if capacity-len(cw) < 3 {
					return nil, false
				}
				var q [4]byte
				m := copy(q[:], vals[k:])
				cw = append(cw, q[0]<<2|q[1]>>4, q[1]<<4|q[2]>>2, q[2]<<6|q[3])[:len(cw)+(6*m+7)/8]
			}
		case modeBase256:
			first := len(cw) + 1
			cw = append(cw, cwLatchB256)
			switch n := r.end - r.start; {
			case n <= maxShortBase256:
				cw = append(cw, byte(n))
			case last && len(cw)+1+n == capacity:
				cw = append(cw, 0) // długość 0: do końca symbolu
			default:
				cw = append(cw, byte(n/250+249), byte(n%250))
			}
			for i := r.start; i < r.end; i++ {
				if in.fnc1(i) {
					return nil, false
				}
				cw = append(cw, in.data[i])
			}
			for k := first; k < len(cw); k++ {
				cw[k] += byte(149*(k+1)%255 + 1) // maskowanie według pozycji liczonej od 1; dodawanie modulo 256
			}
		}
	}
	if len(cw) > capacity {
		return nil, false
	}
	if len(cw) < capacity {
		cw = append(cw, cwPad)
	}
	for len(cw) < capacity {
		v := cwPad + 149*(len(cw)+1)%253 + 1
		if v > 254 {
			v -= 254
		}
		cw = append(cw, byte(v))
	}
	return cw, true
}
