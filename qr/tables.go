package qr

import (
	"sync"

	"github.com/polestorm/gobarcodego/internal/qrtab"
	"github.com/polestorm/gobarcodego/internal/rs"
)

// Level is the error correction level of a QR symbol.
type Level int

// Error correction levels, from the lowest (about 7% of codewords can be restored) to the highest (about 30%).
// The zero value of Level selects M.
const (
	L Level = iota + 1
	M
	Q
	H
)

// index zwraca 0…3 dla L, M, Q, H; wartość zerowa Level to M.
func (l Level) index() int {
	if l == 0 {
		return 1
	}
	return int(l) - 1
}

// formatLevelBits: dwa bity poziomu w informacji o formacie (L = 01, M = 00, Q = 11, H = 10).
var formatLevelBits = [4]uint{1, 0, 3, 2}

func sizeOf(version int) int { return qrtab.Size(version) }

// template to niezmienna część symbolu danej wersji: narysowane wzorce funkcyjne (bez informacji o formacie,
// która zależy od poziomu i maski) i mapa modułów zajętych przez wzorce i informacje.
type template struct {
	size      int
	dark      []bool // wzorce funkcyjne
	function  []bool // moduł nie niesie danych
	codewords int    // liczba słów (danych i korekcji) w symbolu
}

var (
	templates    [41]*template
	templateOnce [41]sync.Once
)

func templateOf(version int) *template {
	templateOnce[version].Do(func() { templates[version] = newTemplate(version) })
	return templates[version]
}

func newTemplate(version int) *template {
	size := sizeOf(version)
	t := &template{size: size, dark: make([]bool, size*size), function: make([]bool, size*size)}
	set := func(x, y int, dark bool) {
		if x < 0 || y < 0 || x >= size || y >= size {
			return
		}
		t.dark[y*size+x], t.function[y*size+x] = dark, true
	}
	// Wzorce taktowania: wiersz 6 i kolumna 6, na przemian od ciemnego.
	for i := 0; i < size; i++ {
		set(i, 6, i%2 == 0)
		set(6, i, i%2 == 0)
	}
	// Wzorce wyszukiwania 7×7 z separatorem szerokości jednego modułu.
	for _, c := range [3][2]int{{3, 3}, {size - 4, 3}, {3, size - 4}} {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				d := max(abs(dx), abs(dy))
				set(c[0]+dx, c[1]+dy, d != 2 && d != 4)
			}
		}
	}
	// Wzorce wyrównania 5×5 we wszystkich przecięciach poza trzema rogami ze wzorcami wyszukiwania.
	centers := qrtab.AlignmentCenters(version)
	for i, cy := range centers {
		for j, cx := range centers {
			last := len(centers) - 1
			if i == 0 && j == 0 || i == 0 && j == last || i == last && j == 0 {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					set(cx+dx, cy+dy, max(abs(dx), abs(dy)) != 1)
				}
			}
		}
	}
	// Miejsce na informację o formacie (dwie kopie) i zawsze ciemny moduł nad lewym dolnym wzorcem.
	for i := 0; i < 9; i++ {
		t.function[8*size+i], t.function[i*size+8] = true, true
	}
	for i := 0; i < 8; i++ {
		t.function[8*size+size-1-i], t.function[(size-1-i)*size+8] = true, true
	}
	set(8, size-8, true)
	// Informacja o wersji: dwa bloki 6×3 przy wzorcach wyszukiwania, bit 0 w lewym górnym rogu bloku.
	if version >= 7 {
		bits := rs.VersionBits(version)
		for i := 0; i < 18; i++ {
			dark := bits>>i&1 != 0
			set(i/3, size-11+i%3, dark)
			set(size-11+i%3, i/3, dark)
		}
	}
	free := 0
	for _, f := range t.function {
		if !f {
			free++
		}
	}
	t.codewords = free / 8
	return t
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// blocks opisuje podział słów symbolu na bloki Reeda–Solomona: wszystkie bloki mają tyle samo słów korekcji,
// a słowa danych dzielą się możliwie równo; bloki krótsze o jedno słowo idą pierwsze.
type blocks struct {
	count, ec  int
	shortData  int // liczba słów danych w krótkim bloku
	shortCount int // liczba krótkich bloków
	data       int // łączna liczba słów danych
}

func blocksOf(version int, level Level) blocks {
	total := templateOf(version).codewords
	count := int(qrtab.BlockCount[level.index()][version])
	ec := int(qrtab.ECPerBlock[level.index()][version])
	return blocks{
		count: count, ec: ec,
		shortData:  total/count - ec,
		shortCount: count - total%count,
		data:       total - count*ec,
	}
}
