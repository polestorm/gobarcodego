package qr

// Prosty zapis oceny karnej, moduł po module: wzorzec dla szybkiego zapisu na bitach w mask.go.

// penalty liczy ocenę karną zamaskowanego symbolu: serie jednego koloru, bloki 2×2, układy podobne do wzorca
// wyszukiwania i odchylenie udziału ciemnych modułów od połowy.
func penalty(modules []bool, size int) int {
	p := 0
	line := make([]bool, size)
	for i := 0; i < size; i++ {
		copy(line, modules[i*size:(i+1)*size])
		p += linePenalty(line)
		for y := 0; y < size; y++ {
			line[y] = modules[y*size+i]
		}
		p += linePenalty(line)
	}
	dark := 0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			c := modules[y*size+x]
			if c {
				dark++
			}
			if x+1 < size && y+1 < size && c == modules[y*size+x+1] && c == modules[(y+1)*size+x] && c == modules[(y+1)*size+x+1] {
				p += 3
			}
		}
	}
	total := size * size
	return p + 10*(abs(100*dark-50*total)/(5*total))
}

// finderLike to układ ciemny, jasny, trzy ciemne, jasny, ciemny (1:1:3:1:1), taki jak przekrój wzorca
// wyszukiwania.
var finderLike = [7]bool{true, false, true, true, true, false, true}

func linePenalty(line []bool) int {
	p, run := 0, 1
	for i := 1; i <= len(line); i++ {
		if i < len(line) && line[i] == line[i-1] {
			run++
			continue
		}
		if run >= 5 {
			p += run - 2
		}
		run = 1
	}
	// Reguła 3: układ 1:1:3:1:1 z czterema jasnymi modułami przed nim albo za nim kosztuje 40, raz na
	// wystąpienie. Poza krawędzią symbolu jest strefa ciszy, więc brakujące moduły liczą się jako jasne. Ten
	// odczyt reguły odtwarza wybór maski kodera odniesienia zxing-cpp (ADR 0002, pkt 10).
	light := func(from, to int) bool {
		for k := max(from, 0); k < min(to, len(line)); k++ {
			if line[k] {
				return false
			}
		}
		return true
	}
	for i := 0; i+7 <= len(line); i++ {
		match := true
		for k := 0; k < 7 && match; k++ {
			match = line[i+k] == finderLike[k]
		}
		if match && (light(i-4, i) || light(i+7, i+11)) {
			p += 40
		}
	}
	return p
}

// penaltyOf liczy prostym zapisem ocenę symbolu po nałożeniu maski i zapisaniu informacji o formacie.
func penaltyOf(modules []bool, t *template, level Level, mask int) int {
	trial := append([]bool(nil), modules...)
	applyMask(trial, t, mask)
	writeFormat(trial, t.size, level, mask)
	return penalty(trial, t.size)
}
