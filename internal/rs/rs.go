// Package rs zawiera arytmetykę wspólną dla symbolik: ciała GF(256) QR i Data Matrix, słowa korekcji
// Reeda–Solomona oraz kody BCH informacji o formacie i wersji QR. Wymagania: requirements/arithmetic.md.
package rs

// Field to ciało GF(256) z elementem pierwotnym α = 2. Elementy to bajty, dodawanie to XOR.
type Field struct {
	// exp ma podwójną długość, żeby suma dwóch logarytmów (najwyżej 508) nie wymagała dzielenia modulo 255.
	exp [510]byte
	log [256]byte
}

// Ciała obu symbolik różnią się tylko wielomianem nierozkładalnym.
var (
	QR         = NewField(0x11D) // x⁸+x⁴+x³+x²+1
	DataMatrix = NewField(0x12D) // x⁸+x⁵+x³+x²+1
)

// NewField buduje tablice potęg i logarytmów dla wielomianu poly (dziewięć bitów, z wyrazem x⁸), dla którego
// α = 2 jest elementem pierwotnym.
func NewField(poly int) *Field {
	f := &Field{}
	x := 1
	for i := 0; i < 255; i++ {
		f.exp[i], f.exp[i+255] = byte(x), byte(x)
		f.log[x] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= poly
		}
	}
	return f
}

// Mul mnoży dwa elementy ciała.
func (f *Field) Mul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return f.exp[int(f.log[a])+int(f.log[b])]
}

// Exp zwraca α^k dla dowolnego całkowitego k.
func (f *Field) Exp(k int) byte {
	k %= 255
	if k < 0 {
		k += 255
	}
	return f.exp[k]
}

// Encoder liczy słowa korekcji Reeda–Solomona dla ustalonej liczby słów. Jest niezmienny po utworzeniu, więc
// można go używać współbieżnie.
type Encoder struct {
	f *Field
	// gen to wielomian generujący, współczynniki od najwyższej potęgi; gen[0] = 1.
	gen []byte
}

// NewEncoder buduje koder dla n słów korekcji (1…254). Wielomian generujący ma pierwiastki α^firstRoot,
// α^(firstRoot+1), …, α^(firstRoot+n−1): firstRoot = 0 dla QR, 1 dla Data Matrix. Wartość n pochodzi z tablic
// symboliki, nie z danych użytkownika, dlatego zła wartość to błąd programu i kończy się paniką.
func NewEncoder(f *Field, n, firstRoot int) *Encoder {
	if n < 1 || n > 254 {
		panic("rs: number of check codewords out of range")
	}
	gen := make([]byte, 1, n+1)
	gen[0] = 1
	for i := 0; i < n; i++ {
		// Mnożenie przez (x + root); w ciele charakterystyki 2 odejmowanie to dodawanie.
		root := f.Exp(firstRoot + i)
		gen = append(gen, 0)
		for j := len(gen) - 1; j > 0; j-- {
			gen[j] ^= f.Mul(gen[j-1], root)
		}
	}
	return &Encoder{f: f, gen: gen}
}

// Len zwraca liczbę słów korekcji.
func (e *Encoder) Len() int { return len(e.gen) - 1 }

// Check zwraca słowa korekcji dla data: resztę z dzielenia data·xⁿ przez wielomian generujący, od najwyższej
// potęgi. Nie zmienia data.
func (e *Encoder) Check(data []byte) []byte {
	n := e.Len()
	rem := make([]byte, n)
	for _, d := range data {
		factor := d ^ rem[0]
		copy(rem, rem[1:])
		rem[n-1] = 0
		if factor == 0 {
			continue
		}
		for i := range rem {
			rem[i] ^= e.f.Mul(e.gen[i+1], factor)
		}
	}
	return rem
}

// FormatBits zwraca 15 bitów informacji o formacie QR dla 5 bitów danych (dwa bity poziomu korekcji i trzy
// bity maski, starsze pierwsze): dane, 10 bitów reszty BCH(15,5) z generatorem 0x537, całość po XOR z maską
// 0x5412. Maska zapewnia, że żaden poprawny wynik nie składa się z samych zer.
func FormatBits(data uint) uint16 {
	d := uint32(data&0x1F) << 10
	return uint16((d | bchRemainder(d, 0x537, 10)) ^ 0x5412)
}

// VersionBits zwraca 18 bitów informacji o wersji QR (wersje 7–40): 6 bitów numeru wersji i 12 bitów reszty
// BCH(18,6) z generatorem 0x1F25.
func VersionBits(version int) uint32 {
	d := uint32(version&0x3F) << 12
	return d | bchRemainder(d, 0x1F25, 12)
}

// bchRemainder zwraca resztę z dzielenia v przez wielomian gen stopnia degree nad GF(2).
func bchRemainder(v, gen uint32, degree int) uint32 {
	for i := 31; i >= degree; i-- {
		if v>>i&1 != 0 {
			v ^= gen << (i - degree)
		}
	}
	return v
}
