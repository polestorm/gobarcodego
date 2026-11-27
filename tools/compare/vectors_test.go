package main

import (
	"bytes"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/datamatrix"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/internal/verify"
	"github.com/polestorm/gobarcodego/qr"
)

var updateVectors = flag.Bool("update-vectors", false, "rewrite testdata/vectors/*.matrix from the reference encoders")

// vectorCases to dane, dla których koder odniesienia i biblioteka wybierają ten sam zapis danych (jeden tryb
// QR, samo ASCII w Data Matrix), więc przy ustalonej wersji, poziomie i masce albo rozmiarze symbole muszą być
// jednakowe co do modułu.
var vectorCases = []struct {
	name string
	ref  string // koder odniesienia
	s    gen.Sample
}{
	{"qr-hello-world-m", "zxing", gen.Sample{Symbology: gen.QR, Level: "M", Data: []byte("HELLO WORLD")}},
	{"qr-digits-l", "zxing", gen.Sample{Symbology: gen.QR, Level: "L", Data: []byte("01234567890123456789012345678901234567890123456789")}},
	{"qr-url-q", "zxing", gen.Sample{Symbology: gen.QR, Level: "Q", Data: []byte("https://example.com/d/f-31/3")}},
	{"qr-alnum-h", "zxing", gen.Sample{Symbology: gen.QR, Level: "H", Data: []byte("THE QUICK BROWN FOX JUMPS OVER THE LAZY DOG 0123456789 $%*+-./:")}},
	{"qr-bytes-v7-m", "zxing", gen.Sample{Symbology: gen.QR, Level: "M", Data: bytes.Repeat([]byte("gobarcodego, "), 9)}},
	{"qr-digits-v14-h", "zxing", gen.Sample{Symbology: gen.QR, Level: "H", Data: bytes.Repeat([]byte("31415926535897932384"), 16)}},
	{"qr-bytes-v25-l", "zxing", gen.Sample{Symbology: gen.QR, Level: "L", Data: bytes.Repeat([]byte("Data Matrix and QR Code vectors. "), 36)}},
	{"qr-hello-world-m-qrencode", "qrencode", gen.Sample{Symbology: gen.QR, Level: "M", Data: []byte("HELLO WORLD")}},
	{"qr-digits-v14-h-qrencode", "qrencode", gen.Sample{Symbology: gen.QR, Level: "H", Data: bytes.Repeat([]byte("31415926535897932384"), 16)}},
	{"dm-123456", "dmtxwrite", gen.Sample{Symbology: gen.DataMatrix, Data: []byte("123456")}},
	{"dm-digits-16", "dmtxwrite", gen.Sample{Symbology: gen.DataMatrix, Data: []byte("012345678901234567890123")}},
	{"dm-ascii-22", "dmtxwrite", gen.Sample{Symbology: gen.DataMatrix, Data: []byte("a,b;c:d=e?f!g")}},
	{"dm-rect-8x18", "dmtxwrite", gen.Sample{Symbology: gen.DataMatrix, Rect: true, Data: []byte("1234567890")}},
	{"dm-rect-12x36", "dmtxwrite", gen.Sample{Symbology: gen.DataMatrix, Rect: true, Data: []byte("a,b;c:d=e?f!g#h$i%j&")}},
	{"dm-ascii-52", "dmtxwrite", gen.Sample{Symbology: gen.DataMatrix, Data: bytes.Repeat([]byte("a,b;c:d=e?f!g#h$i%j&"), 9)}},
	{"dm-ascii-144", "dmtxwrite", gen.Sample{Symbology: gen.DataMatrix, Data: bytes.Repeat([]byte("a,b;c:d=e?f!g#h$i%j&"), 77)}},
}

func rowsOf(sym *barcode.Symbol) string {
	var b strings.Builder
	for y := 0; y < sym.Height; y++ {
		for x := 0; x < sym.Width; x++ {
			if sym.Dark(x, y) {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// TestMatrixVectors (kryterium K3): symbol kodera odniesienia odczytany z jego obrazu jest co do modułu równy
// symbolowi biblioteki przy tych samych wyborach (wersja, poziom i maska QR; rozmiar Data Matrix). Te same
// macierze leżą w testdata/vectors, gdzie sprawdza je TestVectors modułu głównego bez programów odniesienia;
// -update-vectors zapisuje je na nowo.
func TestMatrixVectors(t *testing.T) {
	needPrograms(t)
	progs, err := versions()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	const scale = 2
	for _, vc := range vectorCases {
		name, options := vc.ref, ""
		path := filepath.Join(dir, vc.name+".png")
		if err := encoderByName(name).encode(vc.s, path, scale); err != nil {
			t.Fatalf("%s: %v", vc.name, err)
		}
		ref, err := symbolFromPNG(path, scale)
		if err != nil {
			t.Fatalf("%s: %v", vc.name, err)
		}
		var ours *barcode.Symbol
		if vc.s.Symbology == gen.QR {
			ref.QuietLeft, ref.QuietRight, ref.QuietTop, ref.QuietBottom = 4, 4, 4, 4
			got, err := verify.QR(ref)
			if err != nil || !bytes.Equal(got.Data, vc.s.Data) || len(got.Modes) != 1 {
				t.Fatalf("%s: reference symbol reads %+v, %v", vc.name, got, err)
			}
			options = fmt.Sprintf("version=%d level=%d mask=%d", got.Version, got.Level, got.Mask)
			ours, err = qr.Encode(vc.s.Data, qr.Options{Version: got.Version, Level: qr.Level(got.Level + 1), Mask: qr.Mask(got.Mask + 1), ECI: qr.ECINone})
			if err != nil {
				t.Fatal(err)
			}
			// Bez wymuszenia biblioteka wybiera tę samą wersję i maskę co ZXingWriter (libqrencode ocenia
			// maski inaczej, ADR 0002).
			auto, _ := qr.Encode(vc.s.Data, qr.Options{Level: qr.Level(got.Level + 1), ECI: qr.ECINone})
			if name == "zxing" && rowsOf(auto) != rowsOf(ours) {
				t.Errorf("%s: the library's own choice of version and mask differs from the reference", vc.name)
			}
		} else {
			got, err := verify.DataMatrix(ref)
			if err != nil || !bytes.Equal(got.Data, vc.s.Data) {
				t.Fatalf("%s: reference symbol reads %+v, %v", vc.name, got, err)
			}
			options = fmt.Sprintf("rows=%d columns=%d", got.Rows, got.Cols)
			ours, err = datamatrix.Encode(vc.s.Data, datamatrix.Options{Rows: got.Rows, Columns: got.Cols})
			if err != nil {
				t.Fatal(err)
			}
		}
		if rowsOf(ours) != rowsOf(ref) {
			t.Errorf("%s (%s): the library's symbol differs from the reference symbol", vc.name, options)
			continue
		}
		content := fmt.Sprintf("# Symbol kodera odniesienia odczytany z jego obrazu; wytwarza go TestMatrixVectors w tools/compare.\n"+
			"symbology: %s\nsource: %s (%s)\noptions: %s\ndata: %s\n%s",
			vc.s.Symbology, name, progs[name], options, hex.EncodeToString(vc.s.Data), rowsOf(ref))
		file := filepath.Join("..", "..", "testdata", "vectors", vc.name+".matrix")
		if *updateVectors {
			if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if have, err := os.ReadFile(file); err != nil || string(have) != content {
			t.Errorf("%s is missing or differs from the reference encoder's symbol (run go test -run TestMatrixVectors -update-vectors): %v", file, err)
		}
	}
}

// TestMaskMatchesZXing: bez wymuszenia biblioteka wybiera tę samą maskę co ZXingWriter (ta sama wersja i ten sam
// zapis danych: klasy numeric i alnum). Pilnuje odczytu reguły 3 oceny masek (ADR 0002, pkt 10).
func TestMaskMatchesZXing(t *testing.T) {
	needPrograms(t)
	dir := t.TempDir()
	compared := 0
	for i := 0; compared < 60 && i < 2000; i++ {
		s := gen.One(gen.QR, 2, i)
		if s.Class != "numeric" && s.Class != "alnum" || len(s.Data) > 300 {
			continue
		}
		path := filepath.Join(dir, fmt.Sprintf("%d.png", i))
		if err := zxingWrite(s, path, 2); err != nil {
			continue // ZXingWriter 3.2.0 odrzuca część danych podanych jako argument
		}
		ref, err := symbolFromPNG(path, 2)
		if err != nil {
			t.Fatal(err)
		}
		ref.QuietLeft, ref.QuietRight, ref.QuietTop, ref.QuietBottom = 4, 4, 4, 4
		want, err := verify.QR(ref)
		if err != nil {
			t.Fatalf("sample %d: %v", i, err)
		}
		ours, err := qr.Encode(s.Data, qr.Options{Level: qrLevel[s.Level]})
		if err != nil {
			t.Fatal(err)
		}
		compared++
		if rowsOf(ours) != rowsOf(ref) {
			got, _ := verify.QR(ours)
			t.Errorf("sample %d: version %d mask %d, ZXingWriter has version %d mask %d", i, got.Version, got.Mask, want.Version, want.Mask)
		}
	}
	if compared < 60 {
		t.Errorf("only %d samples compared", compared)
	}
}
