package qr

import (
	"math/bits"
	"sync"

	"github.com/polestorm/gobarcodego/internal/rs"
)

// Wybór maski na wierszach i kolumnach spakowanych w bity. Ocena karna jest ta sama, co w prostym zapisie
// moduł po module (penaltyReference w testach; TestFastPenaltyMatchesReference porównuje oba dla każdej wersji
// i maski), tylko liczona operacjami na słowach: symbol ma najwyżej 177 modułów w wierszu, czyli trzy słowa.

// lineBits to wiersz albo kolumna symbolu: bit i to moduł i, ciemny to 1. Bity od rozmiaru symbolu wzwyż są
// zerami.
type lineBits [3]uint64

func (a lineBits) xor(b lineBits) lineBits { return lineBits{a[0] ^ b[0], a[1] ^ b[1], a[2] ^ b[2]} }
func (a lineBits) or(b lineBits) lineBits  { return lineBits{a[0] | b[0], a[1] | b[1], a[2] | b[2]} }
func (a lineBits) and(b lineBits) lineBits { return lineBits{a[0] & b[0], a[1] & b[1], a[2] & b[2]} }
func (a lineBits) andNot(b lineBits) lineBits {
	return lineBits{a[0] &^ b[0], a[1] &^ b[1], a[2] &^ b[2]}
}
func (a lineBits) count() int {
	return bits.OnesCount64(a[0]) + bits.OnesCount64(a[1]) + bits.OnesCount64(a[2])
}

// shr przesuwa ku niższym numerom modułów o k < 64: bit i wyniku to bit i+k.
func (a lineBits) shr(k uint) lineBits {
	return lineBits{a[0]>>k | a[1]<<(64-k), a[1]>>k | a[2]<<(64-k), a[2] >> k}
}

// shl przesuwa ku wyższym numerom o k < 64: bit i wyniku to bit i−k.
func (a lineBits) shl(k uint) lineBits {
	return lineBits{a[0] << k, a[1]<<k | a[0]>>(64-k), a[2]<<k | a[1]>>(64-k)}
}

func (a *lineBits) set(i int, dark bool) {
	if dark {
		a[i>>6] |= 1 << (i & 63)
	} else {
		a[i>>6] &^= 1 << (i & 63)
	}
}

// lowBits zwraca n najniższych bitów ustawionych.
func lowBits(n int) lineBits {
	var m lineBits
	for w := 0; w < 3 && n > 0; w++ {
		if n >= 64 {
			m[w] = ^uint64(0)
		} else {
			m[w] = 1<<n - 1
		}
		n -= 64
	}
	return m
}

// maskLines to wzory ośmiu masek ograniczone do modułów danych, jako wiersze i kolumny.
type maskLines struct {
	rows, cols [8][]lineBits
}

var (
	maskCache     [41]*maskLines
	maskCacheOnce [41]sync.Once
)

func maskLinesOf(version int, t *template) *maskLines {
	maskCacheOnce[version].Do(func() {
		ml := &maskLines{}
		for m := 0; m < 8; m++ {
			ml.rows[m], ml.cols[m] = make([]lineBits, t.size), make([]lineBits, t.size)
			for y := 0; y < t.size; y++ {
				for x := 0; x < t.size; x++ {
					if !t.function[y*t.size+x] && maskBit(m, x, y) {
						ml.rows[m][y].set(x, true)
						ml.cols[m][x].set(y, true)
					}
				}
			}
		}
		maskCache[version] = ml
	})
	return maskCache[version]
}

// formatPosition zwraca położenia obu kopii bitu i informacji o formacie (i liczone od najstarszego bitu), tak
// jak zapisuje je writeFormat.
func formatPosition(i, size int) (x1, y1, x2, y2 int) {
	switch {
	case i < 6:
		x1, y1 = i, 8
	case i < 8:
		x1, y1 = i+1, 8
	case i == 8:
		x1, y1 = 8, 7
	default:
		x1, y1 = 8, 14-i
	}
	if i < 7 {
		x2, y2 = 8, size-1-i
	} else {
		x2, y2 = size-15+i, 8
	}
	return
}

// chooseMask zwraca maskę o najniższej ocenie karnej dla symbolu z rozmieszczonymi danymi, przed maskowaniem;
// przy równej ocenie niższy numer.
func chooseMask(modules []bool, t *template, version int, level Level) int {
	size := t.size
	ml := maskLinesOf(version, t)
	// Cztery tablice linii: wiersze i kolumny symbolu przed maskowaniem oraz po nałożeniu próbowanej maski.
	// Do wersji 11 (61 modułów) mieszczą się na stosie.
	var stack [4 * 64]lineBits
	lines := stack[:]
	if 4*size > len(lines) {
		lines = make([]lineBits, 4*size)
	}
	rows, cols, trialRows, trialCols := lines[:size], lines[size:2*size], lines[2*size:3*size], lines[3*size:4*size]
	for y := 0; y < size; y++ {
		row := modules[y*size : (y+1)*size]
		for x, dark := range row {
			if dark {
				rows[y][x>>6] |= 1 << (x & 63)
				cols[x][y>>6] |= 1 << (y & 63)
			}
		}
	}
	valid := lowBits(size)
	best, bestMask := -1, 0
	for m := 0; m < 8; m++ {
		for i := 0; i < size; i++ {
			trialRows[i] = rows[i].xor(ml.rows[m][i])
			trialCols[i] = cols[i].xor(ml.cols[m][i])
		}
		format := rs.FormatBits(formatLevelBits[level.index()]<<3 | uint(m))
		for i := 0; i < 15; i++ {
			dark := format>>(14-i)&1 != 0
			x1, y1, x2, y2 := formatPosition(i, size)
			trialRows[y1].set(x1, dark)
			trialCols[x1].set(y1, dark)
			trialRows[y2].set(x2, dark)
			trialCols[x2].set(y2, dark)
		}
		p, dark := 0, 0
		if size <= 64 {
			v := valid[0]
			for i := 0; i < size; i++ {
				r := trialRows[i][0]
				p += linePenalty64(r, v) + linePenalty64(trialCols[i][0], v)
				dark += bits.OnesCount64(r)
				if i+1 < size {
					sameBelow := v &^ (r ^ trialRows[i+1][0])
					p += 3 * bits.OnesCount64(v>>1&^(r^r>>1)&sameBelow&(sameBelow>>1))
				}
			}
		}
		for i := 0; i < size && size > 64; i++ {
			p += linePenaltyBits(trialRows[i], size, valid) + linePenaltyBits(trialCols[i], size, valid)
			dark += trialRows[i].count()
			if i+1 < size {
				// Blok 2×2 jednego koloru: moduł równy sąsiadowi z prawej, a wiersz niżej równy temu
				// wierszowi w obu kolumnach.
				r := trialRows[i]
				sameNext := valid.shr(1).andNot(r.xor(r.shr(1)))
				sameBelow := valid.andNot(r.xor(trialRows[i+1]))
				p += 3 * sameNext.and(sameBelow).and(sameBelow.shr(1)).count()
			}
		}
		total := size * size
		p += 10 * (abs(100*dark-50*total) / (5 * total))
		if best < 0 || p < best {
			best, bestMask = p, m
		}
	}
	return bestMask
}

// linePenaltyBits liczy dla jednej linii reguły 1 i 3 oceny karnej.
func linePenaltyBits(x lineBits, size int, valid lineBits) int {
	// Reguła 1: seria r ≥ 5 modułów jednego koloru kosztuje r − 2. same ma bit i, gdy moduł i równa się
	// modułowi i+1; seria r daje r − 1 kolejnych jedynek, a w nich r − 4 okna czterech jedynek. Suma r − 4 po
	// seriach to liczba okien, a do r − 2 brakuje 2 na każdą serię, czyli na każdy początek ciągu okien.
	same := valid.shr(1).andNot(x.xor(x.shr(1)))
	windows := same.and(same.shr(1)).and(same.shr(2)).and(same.shr(3))
	p := windows.count() + 2*windows.andNot(windows.shl(1)).count()

	// Reguła 3: układ ciemny, jasny, trzy ciemne, jasny, ciemny od modułu i, z czterema jasnymi modułami przed
	// nim albo za nim (poza symbolem jest strefa ciszy, czyli jasne); 40 za wystąpienie.
	light := valid.andNot(x)
	finder := x.and(light.shr(1)).and(x.shr(2)).and(x.shr(3)).and(x.shr(4)).and(light.shr(5)).and(x.shr(6))
	if finder == (lineBits{}) {
		return p
	}
	// Moduły i−4 … i−1 jasne: żaden z x przesuniętych w górę o 1 … 4 nie ma bitu i (przed linią jest strefa
	// ciszy, a przesunięcie wprowadza zera). Moduły i+7 … i+10 jasne: tak samo przesunięcia w dół o 7 … 10.
	darkBefore := x.shl(1).or(x.shl(2)).or(x.shl(3)).or(x.shl(4))
	darkAfter := x.shr(7).or(x.shr(8)).or(x.shr(9)).or(x.shr(10))
	return p + 40*finder.andNot(darkBefore.and(darkAfter)).count()
}

// linePenalty64 to linePenaltyBits dla linii najwyżej 64 modułów (wersje 1–11), na jednym słowie.
func linePenalty64(x uint64, valid uint64) int {
	same := valid >> 1 &^ (x ^ x>>1)
	windows := same & (same >> 1) & (same >> 2) & (same >> 3)
	p := bits.OnesCount64(windows) + 2*bits.OnesCount64(windows&^(windows<<1))
	light := valid &^ x
	finder := x & (light >> 1) & (x >> 2) & (x >> 3) & (x >> 4) & (light >> 5) & (x >> 6)
	if finder == 0 {
		return p
	}
	darkBefore := x<<1 | x<<2 | x<<3 | x<<4
	darkAfter := x>>7 | x>>8 | x>>9 | x>>10
	return p + 40*bits.OnesCount64(finder&^(darkBefore&darkAfter))
}
