package rs

import (
	"bytes"
	"math/bits"
	"math/rand/v2"
	"testing"
)

// slowMul mnoży w GF(256) bit po bicie, bez tablic. To niezależna od kodu pakietu wyrocznia testów.
func slowMul(a, b byte, poly int) byte {
	x, y, p := int(a), int(b), 0
	for y != 0 {
		if y&1 != 0 {
			p ^= x
		}
		x <<= 1
		if x&0x100 != 0 {
			x ^= poly
		}
		y >>= 1
	}
	return byte(p)
}

// slowPow zwraca α^k dla α = 2.
func slowPow(k, poly int) byte {
	p := byte(1)
	for i := 0; i < k; i++ {
		p = slowMul(p, 2, poly)
	}
	return p
}

// slowEval liczy wartość wielomianu (współczynniki od najwyższej potęgi) w punkcie x schematem Hornera.
func slowEval(coef []byte, x byte, poly int) byte {
	var v byte
	for _, c := range coef {
		v = slowMul(v, x, poly) ^ c
	}
	return v
}

var fields = []struct {
	name      string
	f         *Field
	poly      int
	firstRoot int
}{
	{"qr", QR, 0x11D, 0},
	{"datamatrix", DataMatrix, 0x12D, 1},
}

// REQ: RS-001 RS-002
func TestField(t *testing.T) {
	for _, tc := range fields {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.f
			for a := 0; a < 256; a++ {
				inverses := 0
				for b := 0; b < 256; b++ {
					got := f.Mul(byte(a), byte(b))
					if want := slowMul(byte(a), byte(b), tc.poly); got != want {
						t.Fatalf("Mul(%d, %d) = %d, want %d", a, b, got, want)
					}
					if got != f.Mul(byte(b), byte(a)) {
						t.Fatalf("Mul(%d, %d) is not commutative", a, b)
					}
					if got == 1 {
						inverses++
					}
				}
				if want := min(a, 1); inverses != want {
					t.Fatalf("%d has %d inverses, want %d", a, inverses, want)
				}
			}
			r := rand.New(rand.NewPCG(1, 2))
			for i := 0; i < 20000; i++ {
				a, b, c := byte(r.IntN(256)), byte(r.IntN(256)), byte(r.IntN(256))
				if f.Mul(a, f.Mul(b, c)) != f.Mul(f.Mul(a, b), c) {
					t.Fatalf("Mul is not associative for %d, %d, %d", a, b, c)
				}
				if f.Mul(a, b^c) != f.Mul(a, b)^f.Mul(a, c) {
					t.Fatalf("Mul does not distribute over addition for %d, %d, %d", a, b, c)
				}
			}
			// α ma rząd 255: potęgi 0…254 są różne, a α^255 = 1.
			seen := map[byte]bool{}
			for k := 0; k < 255; k++ {
				e := f.Exp(k)
				if e == 0 || seen[e] {
					t.Fatalf("Exp(%d) = %d repeats or is zero", k, e)
				}
				seen[e] = true
			}
			for _, k := range []int{-255, -1, 0, 1, 8, 254, 255, 256, 1000} {
				if got, want := f.Exp(k), slowPow(((k%255)+255)%255, tc.poly); got != want {
					t.Errorf("Exp(%d) = %d, want %d", k, got, want)
				}
			}
		})
	}
}

// REQ: RS-003
func TestGenerator(t *testing.T) {
	for _, tc := range fields {
		for n := 1; n <= 68; n++ {
			gen := NewEncoder(tc.f, n, tc.firstRoot).gen
			if len(gen) != n+1 || gen[0] != 1 {
				t.Fatalf("%s n=%d: generator %v is not monic of degree n", tc.name, n, gen)
			}
			// Wielomian unormowany stopnia n z n różnymi pierwiastkami jest wyznaczony jednoznacznie.
			for i := 0; i < n; i++ {
				if v := slowEval(gen, slowPow(tc.firstRoot+i, tc.poly), tc.poly); v != 0 {
					t.Fatalf("%s n=%d: generator is %d at root %d, want 0", tc.name, n, v, tc.firstRoot+i)
				}
			}
		}
	}
	// Publiczna tabela wielomianów generujących QR podaje współczynniki jako wykładniki α
	// (https://www.thonky.com/qr-code-tutorial/generator-polynomial-tool).
	public := map[int][]int{
		7:  {0, 87, 229, 146, 149, 238, 102, 21},
		10: {0, 251, 67, 46, 61, 118, 70, 64, 94, 32, 45},
	}
	for n, exps := range public {
		want := make([]byte, len(exps))
		for i, e := range exps {
			want[i] = slowPow(e, 0x11D)
		}
		if got := NewEncoder(QR, n, 0).gen; !bytes.Equal(got, want) {
			t.Errorf("QR generator for %d codewords = %v, want %v", n, got, want)
		}
	}
}

// REQ: RS-004
func TestCheckSyndromes(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for _, tc := range fields {
		for n := 1; n <= 68; n++ {
			enc := NewEncoder(tc.f, n, tc.firstRoot)
			if enc.Len() != n {
				t.Fatalf("Len() = %d, want %d", enc.Len(), n)
			}
			for _, size := range []int{1, 2, 1 + r.IntN(255-n), 255 - n} {
				data := make([]byte, size)
				for i := range data {
					data[i] = byte(r.IntN(256))
				}
				if size == 2 {
					data[0] = 0 // zero na początku nie może zmienić długości wyniku
				}
				before := bytes.Clone(data)
				check := enc.Check(data)
				if !bytes.Equal(data, before) {
					t.Fatalf("%s n=%d: Check changed its input", tc.name, n)
				}
				if len(check) != n {
					t.Fatalf("%s n=%d: %d check codewords", tc.name, n, len(check))
				}
				word := append(bytes.Clone(data), check...)
				for i := 0; i < n; i++ {
					if s := slowEval(word, slowPow(tc.firstRoot+i, tc.poly), tc.poly); s != 0 {
						t.Fatalf("%s n=%d size=%d: syndrome %d is %d, want 0", tc.name, n, size, i, s)
					}
				}
				// Sprawdzian ma zęby: jeden zmieniony bajt daje niezerowy syndrom.
				word[r.IntN(len(word))] ^= byte(1 + r.IntN(255))
				zero := true
				for i := 0; i < n; i++ {
					zero = zero && slowEval(word, slowPow(tc.firstRoot+i, tc.poly), tc.poly) == 0
				}
				if zero {
					t.Fatalf("%s n=%d: a corrupted codeword still has zero syndromes", tc.name, n)
				}
			}
		}
	}
}

// REQ: RS-005
func TestPublicVectors(t *testing.T) {
	// QR 1-M, „HELLO WORLD” (https://www.thonky.com/qr-code-tutorial/error-correction-coding).
	data := []byte{32, 91, 11, 120, 209, 114, 220, 77, 67, 64, 236, 17, 236, 17, 236, 17}
	want := []byte{196, 35, 39, 119, 235, 215, 231, 226, 93, 23}
	if got := NewEncoder(QR, 10, 0).Check(data); !bytes.Equal(got, want) {
		t.Errorf("QR 1-M: %v, want %v", got, want)
	}
	// Data Matrix 10x10, „123456” (https://en.wikipedia.org/wiki/Data_Matrix).
	data = []byte{142, 164, 186}
	want = []byte{114, 25, 5, 88, 102}
	if got := NewEncoder(DataMatrix, 5, 1).Check(data); !bytes.Equal(got, want) {
		t.Errorf("Data Matrix 123456: %v, want %v", got, want)
	}
}

// polyMod zwraca resztę z dzielenia wielomianu v przez gen nad GF(2).
func polyMod(v, gen uint32) uint32 {
	for bits.Len32(v) >= bits.Len32(gen) {
		v ^= gen << (bits.Len32(v) - bits.Len32(gen))
	}
	return v
}

// REQ: RS-006
func TestFormatBits(t *testing.T) {
	// Publiczna tabela napisów formatu (https://www.thonky.com/qr-code-tutorial/format-version-tables):
	// poziom L to bity 01, M 00, Q 11, H 10; tu maska 0.
	public := map[uint]uint16{
		0b01000: 0b111011111000100,
		0b00000: 0b101010000010010,
		0b11000: 0b011010101011111,
		0b10000: 0b001011010001001,
		0b01101: 0b110001100011000, // L, maska 5
	}
	for data, want := range public {
		if got := FormatBits(data); got != want {
			t.Errorf("FormatBits(%05b) = %015b, want %015b", data, got, want)
		}
	}
	var words []uint32
	for data := uint(0); data < 32; data++ {
		w := uint32(FormatBits(data))
		if w>>15 != 0 {
			t.Fatalf("FormatBits(%d) has more than 15 bits", data)
		}
		plain := w ^ 0x5412
		if plain>>10 != uint32(data) {
			t.Errorf("FormatBits(%d): data bits are %05b", data, plain>>10)
		}
		if polyMod(plain, 0x537) != 0 {
			t.Errorf("FormatBits(%d) is not a multiple of the generator", data)
		}
		words = append(words, w)
	}
	if d := minDistance(words); d < 7 {
		t.Errorf("minimum distance %d, want at least 7", d)
	}
}

// REQ: RS-007
func TestVersionBits(t *testing.T) {
	// https://www.thonky.com/qr-code-tutorial/format-version-tables
	public := map[int]uint32{
		7:  0b000111110010010100,
		8:  0b001000010110111100,
		40: 0b101000110001101001,
	}
	for v, want := range public {
		if got := VersionBits(v); got != want {
			t.Errorf("VersionBits(%d) = %018b, want %018b", v, got, want)
		}
	}
	var words []uint32
	for v := 7; v <= 40; v++ {
		w := VersionBits(v)
		if w>>12 != uint32(v) {
			t.Errorf("VersionBits(%d): data bits are %d", v, w>>12)
		}
		if polyMod(w, 0x1F25) != 0 {
			t.Errorf("VersionBits(%d) is not a multiple of the generator", v)
		}
		words = append(words, w)
	}
	if d := minDistance(words); d < 8 {
		t.Errorf("minimum distance %d, want at least 8", d)
	}
}

func minDistance(words []uint32) int {
	best := 32
	for i := range words {
		for j := i + 1; j < len(words); j++ {
			best = min(best, bits.OnesCount32(words[i]^words[j]))
		}
	}
	return best
}

func BenchmarkCheck(b *testing.B) {
	enc := NewEncoder(QR, 30, 0)
	data := make([]byte, 116)
	for i := range data {
		data[i] = byte(i * 7)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		enc.Check(data)
	}
}
