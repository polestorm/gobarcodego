package linear

import (
	"github.com/polestorm/gobarcodego/barcode"
	gs1pkg "github.com/polestorm/gobarcodego/gs1"
)

// code128 to szerokości elementów (kreska, przerwa, …) znaków o wartościach 0–105 i znaku stopu (Wikipedia,
// „Code 128”, tabela wzorów).
var code128 = [107]string{
	"212222", "222122", "222221", "121223", "121322", "131222", "122213", "122312", "132212", "221213",
	"221312", "231212", "112232", "122132", "122231", "113222", "123122", "123221", "223211", "221132",
	"221231", "213212", "223112", "312131", "311222", "321122", "321221", "312212", "322112", "322211",
	"212123", "212321", "232121", "111323", "131123", "131321", "112313", "132113", "132311", "211313",
	"231113", "231311", "112133", "112331", "132131", "113123", "113321", "133121", "313121", "211331",
	"231131", "213113", "213311", "213131", "311123", "311321", "331121", "312113", "312311", "332111",
	"314111", "221411", "431111", "111224", "111422", "121124", "121421", "141122", "141221", "112214",
	"112412", "122114", "122411", "142112", "142211", "241211", "221114", "413111", "241112", "134111",
	"111242", "121142", "121241", "114212", "124112", "124211", "411212", "421112", "421211", "212141",
	"214121", "412121", "111143", "111341", "131141", "114113", "114311", "411113", "411311", "113141",
	"114131", "311141", "411131", "211412", "211214", "211232", "2331112",
}

// Wartości znaków o stałym znaczeniu.
const (
	c128Shift  = 98
	c128CodeC  = 99
	c128CodeB  = 100
	c128CodeA  = 101
	c128FNC1   = 102
	c128StartA = 103
	c128Stop   = 106
)

const (
	setA = iota
	setB
	setC
)

// maxCode128 to największa liczba bajtów danych. Code 128 nie ma granicy w samej symbolice; granica chroni
// przed symbolami, których żaden czytnik nie obejmie, i ogranicza koszt kodowania.
const maxCode128 = 256

const gs = 0x1D

// code128Values wybiera zestawy tak, żeby symbol miał najmniej znaków, i zwraca wartości znaków od startu do
// ostatniego znaku danych (bez znaku kontrolnego i stopu). W trybie GS1 po starcie idzie FNC1, a znak GS
// w danych jest zapisywany jako FNC1.
func code128Values(data []byte, gs1 bool) ([]byte, error) {
	n := len(data)
	for i, c := range data {
		if c >= 128 {
			return nil, failf(barcode.InvalidData, "Code 128 takes ASCII only; byte %d is 0x%02X", i+1, c)
		}
	}
	fnc1 := func(i int) bool { return gs1 && data[i] == gs }
	digit := func(i int) bool { return i < n && data[i] >= '0' && data[i] <= '9' }

	// cost[i][s]: najmniejsza liczba znaków po starcie, którą da się zapisać data[:i] i skończyć w zestawie s.
	// Zestaw w pozycji 0 wybiera znak startu, więc jest darmowy.
	const inf = 1 << 30
	type back struct {
		set  int8
		step int8 // 0: zmiana zestawu w tej samej pozycji; 1 albo 2: liczba zużytych bajtów
	}
	// Krótkie dane (większość etykiet) mieszczą tablice na stosie.
	const short = 48
	var costBuf [short + 1][3]int
	var fromBuf [short + 1][3]back
	cost, from := costBuf[:], fromBuf[:]
	if n > short {
		cost, from = make([][3]int, n+1), make([][3]back, n+1)
	}
	for i := 1; i <= n; i++ {
		cost[i] = [3]int{inf, inf, inf}
	}
	relax := func(i, s, c, ps, step int) {
		if c < cost[i][s] {
			cost[i][s], from[i][s] = c, back{int8(ps), int8(step)}
		}
	}
	for i := 0; i <= n; i++ {
		if i > 0 {
			for s := setA; s <= setC; s++ {
				for t := setA; t <= setC; t++ {
					if t != s && from[i][s].step != 0 {
						relax(i, t, cost[i][s]+1, s, 0)
					}
				}
			}
		}
		if i == n {
			break
		}
		c := data[i]
		for s := setA; s <= setC; s++ {
			k := cost[i][s]
			if k >= inf {
				continue
			}
			switch {
			case fnc1(i):
				relax(i+1, s, k+1, s, 1)
			case s == setC:
				if digit(i) && digit(i+1) {
					relax(i+2, s, k+1, s, 2)
				}
			case s == setA && c < 96, s == setB && c >= 32:
				relax(i+1, s, k+1, s, 1)
			default:
				relax(i+1, s, k+2, s, 1) // Shift i znak z drugiego zestawu
			}
		}
	}
	end := setA
	for s := setB; s <= setC; s++ {
		if cost[n][s] < cost[n][end] {
			end = s
		}
	}
	// Odtworzenie kroków od końca: zmiana zestawu (step 0) albo zapis jednego lub dwóch bajtów w zestawie set.
	// Zestaw, na którym kończy się cofanie, wybiera znak startu.
	type stepAt struct{ pos, set, step int }
	var stepBuf [2*short + 2]stepAt
	steps := stepBuf[:0]
	start := end
	for i := n; i > 0; {
		b := from[i][start]
		steps = append(steps, stepAt{i - int(b.step), start, int(b.step)})
		i, start = i-int(b.step), int(b.set)
	}
	out := make([]byte, 0, n+4)
	out = append(out, byte(c128StartA+start))
	if gs1 {
		out = append(out, c128FNC1)
	}
	cur := start
	for k := len(steps) - 1; k >= 0; k-- {
		st := steps[k]
		if st.step == 0 {
			// Zmiana zestawu; zestaw docelowy to st.set.
			out = append(out, [3]byte{c128CodeA, c128CodeB, c128CodeC}[st.set])
			cur = st.set
			continue
		}
		c := data[st.pos]
		switch {
		case fnc1(st.pos):
			out = append(out, c128FNC1)
		case cur == setC:
			out = append(out, (c-'0')*10+data[st.pos+1]-'0')
		default:
			if cur == setA && c >= 96 || cur == setB && c < 32 {
				out = append(out, c128Shift)
			}
			if c < 32 {
				out = append(out, c+64)
			} else {
				out = append(out, c-32)
			}
		}
	}
	return out, nil
}

func code128Symbol(data []byte, opt Options, gs1 bool, name string) (*barcode.Symbol, error) {
	h, err := opt.height(64)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, failf(barcode.InvalidData, "%s needs at least one character", name)
	}
	if len(data) > maxCode128 {
		return nil, failf(barcode.TooLarge, "%d bytes of data; %s takes at most %d", len(data), name, maxCode128)
	}
	values, err := code128Values(data, gs1)
	if err != nil {
		return nil, err
	}
	// Znak kontrolny: wartość startu i suma wartości ważonych pozycją, modulo 103.
	sum := int(values[0])
	for i, v := range values[1:] {
		sum += (i + 1) * int(v)
	}
	values = append(values, byte(sum%103), c128Stop)
	row := make(bars, 0, 11*len(values)+2)
	for _, v := range values {
		for i, w := range []byte(code128[v]) {
			row = row.add(i%2 == 0, int(w-'0'))
		}
	}
	hri := ""
	if gs1 {
		// Napis do wydruku to zapis z nawiasami; dane, które nie są poprawnym ciągiem elementów, zostają bez
		// napisu (koder nie ocenia danych GS1, robi to pakiet gs1).
		hri, _ = gs1pkg.Format(data)
	} else {
		b := make([]byte, len(data))
		for i, c := range data {
			if c < 32 || c == 127 {
				c = ' '
			}
			b[i] = c
		}
		hri = string(b)
	}
	return symbol(row, h, 0, 10, 10, hri), nil
}

// Code128 returns the Code 128 symbol for ASCII data, switching between code sets A, B and C so that the symbol
// is as short as possible. Bytes above 127 are rejected with code barcode.InvalidData. The quiet zone is 10
// modules on each side.
func Code128(data []byte, opt Options) (*barcode.Symbol, error) {
	return code128Symbol(data, opt, false, "Code 128")
}

// GS1128 returns the GS1-128 symbol: Code 128 with FNC1 after the start character. The data is the element
// string as produced by package gs1: no parentheses, with the separator character GS (0x1D) after
// variable-length elements; each separator is written as FNC1. The symbol's Text is the element string in
// bracketed notation, or empty when the data is not a valid GS1 element string; the encoder itself does not
// reject such data.
func GS1128(data []byte, opt Options) (*barcode.Symbol, error) {
	return code128Symbol(data, opt, true, "GS1-128")
}
