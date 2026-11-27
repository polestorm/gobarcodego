package datamatrix

// layout to rozmieszczenie słów w macierzy danych nrow × ncol: bits[8·k + b] to indeks modułu (wiersz·ncol +
// kolumna) bitu b słowa k, bit 0 jest najstarszy. fixed mówi, że cztery moduły w prawym dolnym rogu nie należą
// do żadnego słowa i niosą stały wzorzec (ciemny, jasny / jasny, ciemny).
//
// Słowa układają się po przekątnych: kształt podstawowy to kwadrat 3×3 bez prawego górnego modułu, z najmłodszym
// bitem w prawym dolnym rogu; kształty wystające poza macierz zawijają się na przeciwległą krawędź, a cztery
// układy narożne obsługują miejsca, gdzie zawinięcie nie wystarcza (Wikipedia, „Data Matrix”: opis układu
// i „corner pattern”). Poprawność sprawdza test pokrycia modułów oraz odczyt dekoderami zewnętrznymi.
type layout struct {
	nrow, ncol int
	bits       []int32
	used       []bool
	fixed      bool
}

func newLayout(nrow, ncol int) *layout {
	l := &layout{nrow: nrow, ncol: ncol, bits: make([]int32, 0, nrow*ncol), used: make([]bool, nrow*ncol)}
	row, col := 4, 0
	for {
		// Układy narożne zaczynają się w ustalonych punktach przekątnych.
		if row == nrow && col == 0 {
			l.corner([8][2]int{{nrow - 1, 0}, {nrow - 1, 1}, {nrow - 1, 2}, {0, ncol - 2}, {0, ncol - 1}, {1, ncol - 1}, {2, ncol - 1}, {3, ncol - 1}})
		}
		if row == nrow-2 && col == 0 && ncol%4 != 0 {
			l.corner([8][2]int{{nrow - 3, 0}, {nrow - 2, 0}, {nrow - 1, 0}, {0, ncol - 4}, {0, ncol - 3}, {0, ncol - 2}, {0, ncol - 1}, {1, ncol - 1}})
		}
		if row == nrow-2 && col == 0 && ncol%8 == 4 {
			l.corner([8][2]int{{nrow - 3, 0}, {nrow - 2, 0}, {nrow - 1, 0}, {0, ncol - 2}, {0, ncol - 1}, {1, ncol - 1}, {2, ncol - 1}, {3, ncol - 1}})
		}
		if row == nrow+4 && col == 2 && ncol%8 == 0 {
			l.corner([8][2]int{{nrow - 1, 0}, {nrow - 1, ncol - 1}, {0, ncol - 3}, {0, ncol - 2}, {0, ncol - 1}, {1, ncol - 3}, {1, ncol - 2}, {1, ncol - 1}})
		}
		// Przekątna w górę i w prawo.
		for {
			if row < nrow && col >= 0 && !l.used[row*ncol+col] {
				l.shape(row, col)
			}
			row, col = row-2, col+2
			if row < 0 || col >= ncol {
				break
			}
		}
		row, col = row+1, col+3
		// Przekątna w dół i w lewo.
		for {
			if row >= 0 && col < ncol && !l.used[row*ncol+col] {
				l.shape(row, col)
			}
			row, col = row+2, col-2
			if row >= nrow || col < 0 {
				break
			}
		}
		row, col = row+3, col+1
		if row >= nrow && col >= ncol {
			break
		}
	}
	l.fixed = !l.used[nrow*ncol-1]
	return l
}

// module przypisuje kolejny bit modułowi (row, col); położenia poza górną albo lewą krawędzią zawijają się.
func (l *layout) module(row, col int) {
	if row < 0 {
		row += l.nrow
		col += 4 - (l.nrow+4)%8
	}
	if col < 0 {
		col += l.ncol
		row += 4 - (l.ncol+4)%8
	}
	l.used[row*l.ncol+col] = true
	l.bits = append(l.bits, int32(row*l.ncol+col))
}

// shape układa słowo w kształcie podstawowym z prawym dolnym modułem w (row, col).
func (l *layout) shape(row, col int) {
	for _, d := range [8][2]int{{-2, -2}, {-2, -1}, {-1, -2}, {-1, -1}, {-1, 0}, {0, -2}, {0, -1}, {0, 0}} {
		l.module(row+d[0], col+d[1])
	}
}

func (l *layout) corner(at [8][2]int) {
	for _, p := range at {
		l.module(p[0], p[1])
	}
}
