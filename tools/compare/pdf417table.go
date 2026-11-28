package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Polecenie pdf417table ustala pomiarem tablicę wzorców słów kodowych PDF417: 929 wartości w trzech klastrach
// (ADR 0006). Tablicy nie ma w źródłach publicznych, z których piszemy, a norma ISO/IEC 15438 jest płatna, więc
// odczytujemy ją z symboli kodera odniesienia uruchamianego jako czarna skrzynka (ZXingWriter):
//
//  1. dla losowych danych bajtowych (bajty ≥ 0x80, żeby koder nie miał wyboru trybu) liczymy sami ciąg słów
//     kodowych: długość, przełącznik trybu bajtowego, grupy po 6 bajtów jako 5 słów w systemie o podstawie 900,
//     wypełnienie i słowa korekcji Reed–Solomona nad GF(929);
//  2. z obrazu symbolu odczytujemy szerokości kresek i przerw każdego słowa;
//  3. parze (klaster, wartość) przypisujemy odczytany wzorzec.
//
// Pomiar sam się sprawdza: każda para musi dać zawsze ten sam wzorzec, żaden wzorzec nie może mieć dwóch par,
// a każdy wzorzec musi spełniać wzór klastra (b1 − b2 + b3 − b4 + 9) mod 9 = 3 · (wiersz mod 3). Jedna
// niezgodność w naszym ciągu słów albo w odczycie przerywa polecenie.

const pdf417Mod = 929

// pdf417ByteCodewords zamienia bajty na słowa trybu bajtowego razem z przełącznikiem trybu.
func pdf417ByteCodewords(data []byte) []int {
	out := []int{901}
	if len(data)%6 == 0 {
		out[0] = 924
	}
	for len(data) >= 6 {
		var v uint64
		for _, b := range data[:6] {
			v = v<<8 | uint64(b)
		}
		var g [5]int
		for i := 4; i >= 0; i-- {
			g[i] = int(v % 900)
			v /= 900
		}
		out = append(out, g[:]...)
		data = data[6:]
	}
	for _, b := range data {
		out = append(out, int(b))
	}
	return out
}

// pdf417Check zwraca k słów korekcji: przeciwne współczynniki reszty z dzielenia d(x)·x^k przez
// g(x) = (x − 3)(x − 3²)…(x − 3^k) nad GF(929), od najwyższej potęgi.
func pdf417Check(data []int, k int) []int {
	g := []int{1} // współczynniki od najwyższej potęgi
	root := 1
	for i := 0; i < k; i++ {
		root = root * 3 % pdf417Mod
		next := make([]int, len(g)+1)
		for j, c := range g {
			next[j] = (next[j] + c) % pdf417Mod
			next[j+1] = (next[j+1] + pdf417Mod - c*root%pdf417Mod) % pdf417Mod
		}
		g = next
	}
	rem := make([]int, k)
	for _, d := range data {
		t := (d + rem[0]) % pdf417Mod
		copy(rem, rem[1:])
		rem[k-1] = 0
		for j := 0; j < k; j++ {
			rem[j] = (rem[j] + pdf417Mod - t*g[j+1]%pdf417Mod) % pdf417Mod
		}
	}
	for j := range rem {
		rem[j] = (pdf417Mod - rem[j]) % pdf417Mod
	}
	return rem
}

// pdf417Rows czyta obraz symbolu w skali 1 bez strefy ciszy: zwraca wiersze symbolu jako ciągi modułów.
func pdf417Rows(path string) ([][]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	var rows [][]bool
	var prev []bool
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := make([]bool, b.Dx())
		for x := range row {
			r, g, bl, _ := img.At(b.Min.X+x, y).RGBA()
			row[x] = r+g+bl < 3*0x7FFF
		}
		if prev == nil || !equalBools(prev, row) {
			rows = append(rows, row)
		}
		prev = row
	}
	return rows, nil
}

func equalBools(a, b []bool) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return len(a) == len(b)
}

// pdf417Widths zamienia n modułów zaczynających się kreską na szerokości kolejnych kresek i przerw.
func pdf417Widths(m []bool) string {
	var sb strings.Builder
	run := 1
	for i := 1; i <= len(m); i++ {
		if i < len(m) && m[i] == m[i-1] {
			run++
			continue
		}
		fmt.Fprintf(&sb, "%d", run)
		run = 1
	}
	return sb.String()
}

const (
	pdf417Start = "81111113"
	pdf417Stop  = "711311121"
)

type pdf417Key struct{ cluster, value int }

func pdf417Table(outPath string, seed uint64) error {
	dir, err := os.MkdirTemp("", "gobarcodego-pdf417-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	rng := rand.New(rand.NewPCG(seed, 417))
	table := map[pdf417Key]string{}
	owner := map[string]pdf417Key{}
	put := func(k pdf417Key, w string, where string) error {
		if len(w) != 8 {
			return fmt.Errorf("%s: pattern %q does not have 4 bars and 4 spaces", where, w)
		}
		if c := (int(w[0]-'0') - int(w[2]-'0') + int(w[4]-'0') - int(w[6]-'0') + 9) % 9; c != 3*k.cluster {
			return fmt.Errorf("%s: pattern %s belongs to cluster %d, row uses cluster %d", where, w, c, 3*k.cluster)
		}
		if old, ok := table[k]; ok && old != w {
			return fmt.Errorf("%s: cluster %d value %d read as %s, earlier as %s", where, 3*k.cluster, k.value, w, old)
		}
		if o, ok := owner[w]; ok && o != k {
			return fmt.Errorf("%s: pattern %s read for value %d, earlier for value %d", where, w, k.value, o.value)
		}
		table[k], owner[w] = w, k
		return nil
	}
	symbols := 0
	for len(table) < 3*pdf417Mod {
		if symbols >= 20000 {
			return fmt.Errorf("after %d symbols only %d of %d patterns seen", symbols, len(table), 3*pdf417Mod)
		}
		level := rng.IntN(9)
		data := make([]byte, 1+rng.IntN(400))
		for i := range data {
			data[i] = 0x80 + byte(rng.IntN(0x80))
		}
		in, png := filepath.Join(dir, "in.bin"), filepath.Join(dir, "s.png")
		if err := os.WriteFile(in, data, 0o600); err != nil {
			return err
		}
		opts := fmt.Sprintf("ecLevel=%d", level)
		if _, stderr, err := run(decodeTimeout, nil, "ZXingWriter", "-options", opts, "-scale", "1", "-noqz", "-binary", "PDF417", in, png); err != nil {
			return fmt.Errorf("ZXingWriter: %v: %s", err, firstLine(stderr))
		}
		rows, err := pdf417Rows(png)
		if err != nil {
			return err
		}
		symbols++
		where := fmt.Sprintf("symbol %d (%d bytes, level %d)", symbols, len(data), level)
		width := len(rows[0])
		cols := (width-17-18)/17 - 2
		if cols < 1 || (width-17-18)%17 != 0 {
			return fmt.Errorf("%s: width %d is not a PDF417 row", where, width)
		}
		k := 2 << level
		n := len(rows)*cols - k
		// ZXingWriter z opcją -binary zaczyna dane od znacznika ECI 899 (dane binarne): słowa 927 i 899.
		words := append([]int{927, 899}, pdf417ByteCodewords(data)...)
		if 1+len(words) > n {
			return fmt.Errorf("%s: %d × %d symbol has room for %d data codewords, expected at least %d", where, len(rows), cols, n, 1+len(words))
		}
		all := append([]int{n}, words...)
		for len(all) < n {
			all = append(all, 900)
		}
		all = append(all, pdf417Check(all, k)...)
		for r, row := range rows {
			if got := pdf417Widths(row[:17]); got != pdf417Start {
				return fmt.Errorf("%s row %d: start pattern %s", where, r, got)
			}
			if got := pdf417Widths(row[width-18:]); got != pdf417Stop {
				return fmt.Errorf("%s row %d: stop pattern %s", where, r, got)
			}
			cluster := r % 3
			// Słowa wskaźników wiersza: 30 · (wiersz div 3) + składnik zależny od klastra.
			a, b, c := (len(rows)-1)/3, 3*level+(len(rows)-1)%3, cols-1
			left, right := [3]int{a, b, c}[cluster], [3]int{c, a, b}[cluster]
			expect := append(append([]int{30*(r/3) + left}, all[r*cols:(r+1)*cols]...), 30*(r/3)+right)
			for i, v := range expect {
				w := pdf417Widths(row[17+17*i : 34+17*i])
				if err := put(pdf417Key{cluster, v}, w, fmt.Sprintf("%s row %d codeword %d", where, r, i)); err != nil {
					return err
				}
			}
		}
	}
	keys := make([]pdf417Key, 0, len(table))
	for k := range table {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].cluster != keys[j].cluster {
			return keys[i].cluster < keys[j].cluster
		}
		return keys[i].value < keys[j].value
	})
	var out bytes.Buffer
	out.WriteString("# PDF417 codeword patterns: cluster (0, 3, 6), codeword value, widths of 4 bars and 4 spaces in modules.\n")
	out.WriteString("# Written by `go run . pdf417table` in tools/compare; see internal/pdf417table/README.md.\n")
	for _, k := range keys {
		fmt.Fprintf(&out, "%d %d %s\n", 3*k.cluster, k.value, table[k])
	}
	fmt.Fprintf(os.Stderr, "%d patterns from %d reference symbols\n", len(table), symbols)
	return os.WriteFile(outPath, out.Bytes(), 0o644)
}
