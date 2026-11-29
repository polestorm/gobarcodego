package qr

import (
	"math/rand/v2"
	"testing"
)

// REQ: QR-016
func TestFastPenaltyMatchesReference(t *testing.T) {
	rng := rand.New(rand.NewPCG(16, 1))
	// Linie: reguły 1 i 3 dla każdej długości linii symbolu i różnych gęstości, także linie z długimi seriami
	// i z układami 1:1:3:1:1 przy krawędziach.
	for version := 1; version <= 40; version++ {
		size := sizeOf(version)
		valid := lowBits(size)
		for trial := 0; trial < 400; trial++ {
			line := make([]bool, size)
			switch trial % 4 {
			case 0:
				for i := range line {
					line[i] = rng.IntN(2) == 0
				}
			case 1: // długie serie
				c := false
				for i := 0; i < size; {
					for n := 1 + rng.IntN(9); n > 0 && i < size; n, i = n-1, i+1 {
						line[i] = c
					}
					c = !c
				}
			case 2: // układy podobne do wzorca wyszukiwania w losowych miejscach, także przy krawędziach
				for k := 0; k < 3; k++ {
					at := rng.IntN(size+6) - 3
					for j, d := range finderLike {
						if at+j >= 0 && at+j < size {
							line[at+j] = d
						}
					}
				}
			default:
				for i := range line {
					line[i] = rng.IntN(5) == 0
				}
			}
			var packed lineBits
			for i, d := range line {
				packed.set(i, d)
			}
			if got, want := linePenaltyBits(packed, size, valid), linePenalty(line); got != want {
				t.Fatalf("version %d, line %v: %d, reference %d", version, line, got, want)
			}
		}
	}
	// Cały wybór: dla każdej wersji i poziomu losowe moduły danych; wybrana maska ma najniższą ocenę wzorca,
	// a przy remisie najniższy numer.
	for version := 1; version <= 40; version++ {
		tpl := templateOf(version)
		for _, level := range []Level{L, M, Q, H} {
			for trial := 0; trial < 6; trial++ {
				modules := append([]bool(nil), tpl.dark...)
				for i := range modules {
					if !tpl.function[i] {
						switch trial {
						case 0:
							modules[i] = false
						case 1:
							modules[i] = true
						default:
							modules[i] = rng.IntN(2) == 0
						}
					}
				}
				before := append([]bool(nil), modules...)
				best, want := -1, 0
				for m := 0; m < 8; m++ {
					if p := penaltyOf(modules, tpl, level, m); best < 0 || p < best {
						best, want = p, m
					}
				}
				if got := chooseMask(modules, tpl, version, level); got != want {
					t.Fatalf("version %d, level %v, trial %d: mask %d, reference %d", version, level, trial, got, want)
				}
				for i := range modules {
					if modules[i] != before[i] {
						t.Fatal("chooseMask changed the modules")
					}
				}
			}
		}
	}
}
