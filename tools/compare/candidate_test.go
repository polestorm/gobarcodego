package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/qr"
	"github.com/polestorm/gobarcodego/render"
)

func needPrograms(t *testing.T) {
	for _, p := range programs {
		if _, err := exec.LookPath(p.name); err != nil {
			t.Skipf("%s not installed", p.name)
		}
	}
}

// TestCandidateQR: mała próbka K1 i K2 dla kodera biblioteki; pełny pomiar robi polecenie read i size.
func TestCandidateQR(t *testing.T) {
	needPrograms(t)
	dir := t.TempDir()
	r := measureRead(encoderByName(candidateName), gen.QR, 4, 180, 4, dir, nil)
	if !r.ok() || r.Encoded == 0 {
		t.Errorf("read: %d encoded, %d read by both, %d encode error(s): %+v", r.Encoded, r.ReadByBoth, r.EncodeErrors, r.Failures)
	}
	s := measureSize(encoderByName(candidateName), gen.QR, 4, 90, 4, dir, nil)
	if s.SameBytes.Compared == 0 || s.SameBytes.Larger*20 > s.SameBytes.Compared {
		t.Errorf("size against references carrying the same bytes: %+v", s.SameBytes)
	}
}

// TestCandidateDataMatrix: mała próbka K1 i K2 dla kodera Data Matrix (wszystkie klasy, kwadraty i prostokąty).
func TestCandidateDataMatrix(t *testing.T) {
	needPrograms(t)
	dir := t.TempDir()
	r := measureRead(encoderByName(candidateName), gen.DataMatrix, 4, 180, 4, dir, nil)
	if !r.ok() || r.Encoded == 0 {
		t.Errorf("read: %d encoded, %d read by both, %d encode error(s): %+v", r.Encoded, r.ReadByBoth, r.EncodeErrors, r.Failures)
	}
	s := measureSize(encoderByName(candidateName), gen.DataMatrix, 4, 90, 4, dir, nil)
	if s.SameBytes.Compared == 0 || s.SameBytes.Larger*100 > s.SameBytes.Compared {
		t.Errorf("size against references carrying the same bytes: %+v", s.SameBytes)
	}
}

// TestCandidateLinear: mała próbka K1 dla symbolik 1D.
func TestCandidateLinear(t *testing.T) {
	needPrograms(t)
	dir := t.TempDir()
	for _, sym := range []gen.Symbology{gen.Code128, gen.GS1128, gen.EAN13, gen.EAN8, gen.UPCA, gen.ITF14} {
		r := measureRead(encoderByName(candidateName), sym, 4, 100, 4, dir, nil)
		if !r.ok() || r.Encoded != 100 {
			t.Errorf("%s: %d encoded, %d read by both, %d encode error(s): %+v", sym, r.Encoded, r.ReadByBoth, r.EncodeErrors, r.Failures)
		}
	}
}

// TestCandidatePDF417: mała próbka odczytu i sprawności PDF417. Odczyt: zxing-cpp i pakiet pdf417decoder, a gdy
// środowiska wirtualnego z pakietem nie ma, własny dekoder macierzy.
// Sprawność: własny dekoder czyta przy okazji każdy symbol kodera odniesienia, czyli potwierdza budowę symbolu
// i tablicę wzorców w drugą stronę.
func TestCandidatePDF417(t *testing.T) {
	needPrograms(t)
	if v, _ := versions(); v[pdf417Python] == "" {
		t.Log("pdf417decoder is not installed; the second decoder is the module's own")
		defer func(old string) { pdf417Second = old }(pdf417Second)
		pdf417Second = "verify"
	}
	dir := t.TempDir()
	r := measureRead(encoderByName(candidateName), gen.PDF417, 4, 140, 4, dir, nil)
	if !r.ok() || r.Encoded < 100 {
		t.Errorf("%d encoded, %d read by both, %d encode error(s): %+v", r.Encoded, r.ReadByBoth, r.EncodeErrors, r.Failures)
	}
	s := measureSize(encoderByName(candidateName), gen.PDF417, 4, 140, 4, dir, nil)
	if s.Unreadable > 0 || s.SameBytes.Larger > 0 || s.SameBytes.Compared < 100 {
		t.Errorf("size: %+v", s)
	}
}

// TestQRInfoCopies sprawdza niezależnie każdą kopię informacji o formacie i wersji: po wymazaniu jednej kopii
// dekodery muszą odczytać symbol z drugiej. Błąd położenia jednej kopii nie wyszedłby w zwykłym odczycie, bo
// dekoderom wystarcza jedna.
func TestQRInfoCopies(t *testing.T) {
	needPrograms(t)
	dir := t.TempDir()
	data := []byte("F-31/3")
	for _, version := range []int{1, 7, 22, 40} {
		for _, level := range []qr.Level{qr.L, qr.H} {
			for mask := qr.Mask0; mask <= qr.Mask7; mask += 3 {
				for wipe := 0; wipe < 4; wipe++ {
					if wipe >= 2 && version < 7 {
						continue
					}
					sym, err := qr.Encode(data, qr.Options{Version: version, Level: level, Mask: mask})
					if err != nil {
						t.Fatal(err)
					}
					size := sym.Width
					clear := func(x0, y0, x1, y1 int) {
						for y := y0; y <= y1; y++ {
							for x := x0; x <= x1; x++ {
								if x != 6 && y != 6 {
									sym.Modules[y*size+x] = false
								}
							}
						}
					}
					switch wipe {
					case 0: // format przy lewym górnym wzorcu
						clear(0, 8, 8, 8)
						clear(8, 0, 8, 8)
					case 1: // format przy prawym górnym i lewym dolnym (ciemny moduł zostaje)
						clear(size-8, 8, size-1, 8)
						clear(8, size-7, 8, size-1)
					case 2: // wersja przy lewym dolnym
						clear(0, size-11, 5, size-9)
					case 3: // wersja przy prawym górnym
						clear(size-11, 0, size-9, 5)
					}
					png, err := render.PNG(sym, 4)
					if err != nil {
						t.Fatal(err)
					}
					path := filepath.Join(dir, fmt.Sprintf("v%d-%d-%d-%d.png", version, level, mask, wipe))
					if err := os.WriteFile(path, png, 0o600); err != nil {
						t.Fatal(err)
					}
					for name, got := range map[string]reading{"zxing": zxingRead([]string{path}, "")[path], "zbar": zbarRead(gen.QR, path)} {
						if !got.Found || string(got.Bytes) != string(data) {
							t.Errorf("version %d level %d mask %d, copy %d wiped: %s read %q (%s)", version, level, mask-1, wipe, name, got.Bytes, got.Err)
						}
					}
				}
			}
		}
	}
}
