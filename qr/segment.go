package qr

import "github.com/polestorm/gobarcodego/internal/qrtab"

// Tryby zapisu danych. Kolejność jest też kolejnością rozstrzygania remisów przy podziale na segmenty.
const (
	modeNumeric = iota
	modeAlnum
	modeByte
	modeKanji
	modeCount
)

// modeIndicator to czterobitowe wskaźniki trybów; 0111 zapowiada ECI, 0101 to FNC1 na pierwszej pozycji (GS1),
// 0000 kończy dane.
var modeIndicator = [modeCount]uint{0b0001, 0b0010, 0b0100, 0b1000}

const (
	indicatorECI  = 0b0111
	indicatorFNC1 = 0b0101
)

// gs to separator elementów GS1 w danych wejściowych (FNC1 w roli separatora).
const gs = 0x1D

const alnumChars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:"

// alnumValue: wartość znaku w trybie alfanumerycznym albo −1.
var alnumValue = func() (t [256]int8) {
	for i := range t {
		t[i] = -1
	}
	for i := 0; i < len(alnumChars); i++ {
		t[alnumChars[i]] = int8(i)
	}
	return
}()

const alnumPercent = 38

// token to niepodzielna jednostka danych: bajt albo dwubajtowy znak Shift JIS. Koszty trybów są w szóstych
// częściach bitu, bo cyfra kosztuje 10/3 bitu, a znak alfanumeryczny 11/2; zero oznacza „tryb niedostępny”.
type token struct {
	pos   int32
	bytes uint8
	alnum uint8 // liczba znaków w trybie alfanumerycznym: 0, 1 albo 2 („%%” dla znaku % w GS1)
	digit bool
	kanji bool
}

func (t token) cost(mode int) int {
	switch mode {
	case modeNumeric:
		if t.digit {
			return 20
		}
	case modeAlnum:
		return 33 * int(t.alnum)
	case modeByte:
		return 48 * int(t.bytes)
	case modeKanji:
		if t.kanji {
			return 78
		}
	}
	return 0
}

// tokenize dzieli dane na tokeny. Z opcją ShiftJIS para bajtów tworząca znak dwubajtowy jest jednym tokenem:
// nie wolno jej rozdzielić między segmenty ani zapisać jej drugiego bajta jako litery.
func tokenize(data []byte, gs1, shiftJIS bool) []token {
	tokens := make([]token, 0, len(data))
	for i := 0; i < len(data); i++ {
		b := data[i]
		t := token{pos: int32(i), bytes: 1}
		switch {
		case shiftJIS && sjisLead(b) && i+1 < len(data) && sjisTrail(data[i+1]):
			t.bytes = 2
			v := int(b)<<8 | int(data[i+1])
			t.kanji = v >= 0x8140 && v <= 0x9FFC || v >= 0xE040 && v <= 0xEBBF
			i++
		case gs1 && b == gs:
			t.alnum = 1 // „%” oznacza w GS1 QR znak FNC1
		case gs1 && b == '%':
			t.alnum = 2
		case alnumValue[b] >= 0:
			t.alnum = 1
			t.digit = b >= '0' && b <= '9'
		}
		tokens = append(tokens, t)
	}
	return tokens
}

func sjisLead(b byte) bool  { return b >= 0x81 && b <= 0x9F || b >= 0xE0 && b <= 0xFC }
func sjisTrail(b byte) bool { return b >= 0x40 && b <= 0xFC && b != 0x7F }

// segment to ciąg tokenów zapisanych w jednym trybie.
type segment struct {
	mode       int
	start, end int // indeksy tokenów
}

// split dzieli tokeny na segmenty tak, żeby łączna liczba bitów była najmniejsza dla danej grupy wersji (od niej
// zależy długość pól długości). To programowanie dynamiczne po parach (token, tryb): koszt w szóstych częściach
// bitu rośnie z każdym tokenem, a zmiana trybu zaokrągla go do pełnego bitu i dolicza nagłówek segmentu.
// Zaokrąglenie jest monotoniczne, więc najtańsza droga do pary pozostaje najtańsza po zaokrągleniu.
func split(tokens []token, group int) (segments []segment, bits int) {
	if len(tokens) == 0 {
		return nil, 0
	}
	const inf = 1 << 60
	header := func(mode int) int { return 6 * (4 + qrtab.CountBits[group][mode]) }
	roundUp := func(c int) int { return (c + 5) / 6 * 6 }
	cost := [modeCount]int{inf, inf, inf, inf}
	// from[i][m]: tryb poprzedniego tokenu na najtańszej drodze do (i, m).
	from := make([][modeCount]int8, len(tokens))
	for i, t := range tokens {
		var next [modeCount]int
		for m := 0; m < modeCount; m++ {
			next[m] = inf
			c := t.cost(m)
			if c == 0 {
				continue
			}
			if i == 0 {
				next[m] = header(m) + c
				continue
			}
			best, bestFrom := cost[m], m
			for p := 0; p < modeCount; p++ {
				if p != m && cost[p] < inf {
					if v := roundUp(cost[p]) + header(m); v < best {
						best, bestFrom = v, p
					}
				}
			}
			if best < inf {
				next[m], from[i][m] = best+c, int8(bestFrom)
			}
		}
		cost = next
	}
	mode, total := 0, inf
	for m := 0; m < modeCount; m++ {
		if cost[m] < inf && roundUp(cost[m]) < total {
			mode, total = m, roundUp(cost[m])
		}
	}
	end := len(tokens)
	for i := len(tokens) - 1; i >= 0; i-- {
		prev := mode
		if i > 0 {
			prev = int(from[i][mode])
		}
		if i == 0 || prev != mode {
			segments = append(segments, segment{mode, i, end})
			end = i
		}
		mode = prev
	}
	for i, j := 0, len(segments)-1; i < j; i, j = i+1, j-1 {
		segments[i], segments[j] = segments[j], segments[i]
	}
	return segments, total / 6
}

// bitBuffer zbiera bity od najstarszego.
type bitBuffer struct {
	bytes []byte
	n     int
}

func (b *bitBuffer) put(value uint, bits int) {
	for i := bits - 1; i >= 0; i-- {
		if b.n%8 == 0 {
			b.bytes = append(b.bytes, 0)
		}
		if value>>i&1 != 0 {
			b.bytes[b.n/8] |= 0x80 >> (b.n % 8)
		}
		b.n++
	}
}

// write zapisuje segment: wskaźnik trybu, liczbę znaków i dane.
func (s segment) write(b *bitBuffer, data []byte, tokens []token, group int) {
	part := tokens[s.start:s.end]
	b.put(modeIndicator[s.mode], 4)
	switch s.mode {
	case modeNumeric:
		b.put(uint(len(part)), qrtab.CountBits[group][s.mode])
		for i := 0; i < len(part); i += 3 {
			n := min(3, len(part)-i)
			v := uint(0)
			for _, t := range part[i : i+n] {
				v = v*10 + uint(data[t.pos]-'0')
			}
			b.put(v, 1+3*n) // 4, 7 albo 10 bitów
		}
	case modeAlnum:
		values := make([]uint, 0, len(part))
		for _, t := range part {
			v := uint(alnumPercent)
			if c := data[t.pos]; c != gs {
				v = uint(alnumValue[c])
			}
			for k := uint8(0); k < t.alnum; k++ {
				values = append(values, v)
			}
		}
		b.put(uint(len(values)), qrtab.CountBits[group][s.mode])
		for i := 0; i+1 < len(values); i += 2 {
			b.put(values[i]*45+values[i+1], 11)
		}
		if len(values)%2 == 1 {
			b.put(values[len(values)-1], 6)
		}
	case modeByte:
		first := int(part[0].pos)
		last := int(part[len(part)-1].pos) + int(part[len(part)-1].bytes)
		b.put(uint(last-first), qrtab.CountBits[group][s.mode])
		for _, c := range data[first:last] {
			b.put(uint(c), 8)
		}
	case modeKanji:
		b.put(uint(len(part)), qrtab.CountBits[group][s.mode])
		for _, t := range part {
			v := uint(data[t.pos])<<8 | uint(data[t.pos+1])
			if v >= 0xE040 {
				v -= 0xC140
			} else {
				v -= 0x8140
			}
			b.put((v>>8)*0xC0+(v&0xFF), 13)
		}
	}
}
