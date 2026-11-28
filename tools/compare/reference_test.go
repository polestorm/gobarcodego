package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/internal/verify"
)

// TestVerifyReadsReferenceDataMatrix: własny dekoder idealnej macierzy odczytuje symbole koderów odniesienia.
// To niezależne potwierdzenie rozmieszczenia słów, podziału na bloki i reguł kodowań w internal/verify (koder
// biblioteki i verify powstały razem; kodery odniesienia nie).
func TestVerifyReadsReferenceDataMatrix(t *testing.T) {
	needPrograms(t)
	dir := t.TempDir()
	const scale = 2
	for _, name := range []string{"dmtxwrite", "zxing"} {
		enc := encoderByName(name)
		read, sizes, modes := 0, map[string]bool{}, map[int]bool{}
		problems := map[string]int{}
		for i := 0; i < 600; i++ {
			s := gen.One(gen.DataMatrix, 6, i)
			if !enc.supports(s) || name == "zxing" && !s.GS1 && !utf8.Valid(s.Data) {
				continue // do danych spoza UTF-8 ZXingWriter dopisuje ECI, którego verify nie czyta
			}
			path := filepath.Join(dir, fmt.Sprintf("%s-%d.png", name, i))
			if err := enc.encode(s, path, scale); err != nil {
				continue
			}
			sym, err := symbolFromPNG(path, scale)
			if err != nil {
				t.Fatalf("%s sample %d: %v", name, i, err)
			}
			got, err := verify.DataMatrix(sym)
			size := fmt.Sprintf("%dx%d", sym.Height, sym.Width)
			switch {
			case err != nil:
				problems[size+": "+err.Error()]++
			case !bytes.Equal(got.Data, s.Data) || got.GS1 != s.GS1:
				problems[size+": different data"]++
				if problems[size+": different data"] == 1 {
					t.Logf("%s sample %d (%s): decoded %q, want %q; codewords %v", name, i, s.Class, clipBytes(got.Data), clipBytes(s.Data), clipBytes(got.Codewords))
				}
			default:
				read++
				sizes[size] = true
				for _, m := range got.Modes {
					modes[m] = true
				}
			}
		}
		t.Logf("%s: %d symbols read, %d sizes, encodations %v, problems %v", name, read, len(sizes), modes, problems)
		if len(problems) > 0 || read < 300 {
			t.Errorf("%s: verify disagrees with the reference encoder", name)
		}
	}
}

func clipBytes(b []byte) []byte {
	if len(b) > 80 {
		return b[:80]
	}
	return b
}
