package gobarcodego

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/datamatrix"
	"github.com/polestorm/gobarcodego/gs1"
	"github.com/polestorm/gobarcodego/internal/verify"
	"github.com/polestorm/gobarcodego/linear"
	"github.com/polestorm/gobarcodego/qr"
)

// matrixVector to symbol kodera odniesienia zapisany w testdata/vectors/*.matrix (format: testdata/README.md).
type matrixVector struct {
	file    string
	fields  map[string]string
	options map[string]int
	data    []byte
	rows    []string
}

func readMatrixVectors(t *testing.T) []matrixVector {
	t.Helper()
	files, err := filepath.Glob("testdata/vectors/*.matrix")
	if err != nil || len(files) == 0 {
		t.Fatalf("no matrix vectors: %v", err)
	}
	var out []matrixVector
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		v := matrixVector{file: file, fields: map[string]string{}, options: map[string]int{}}
		for _, line := range strings.Split(string(b), "\n") {
			key, value, isField := strings.Cut(line, ": ")
			switch {
			case line == "" || strings.HasPrefix(line, "# "):
			case isField:
				v.fields[key] = value
			default:
				v.rows = append(v.rows, line)
			}
		}
		if v.data, err = hex.DecodeString(v.fields["data"]); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for _, kv := range strings.Fields(v.fields["options"]) {
			k, val, _ := strings.Cut(kv, "=")
			if v.options[k], err = strconv.Atoi(val); err != nil {
				t.Fatalf("%s: option %q", file, kv)
			}
		}
		out = append(out, v)
	}
	return out
}

func matrixRows(sym *barcode.Symbol) []string {
	rows := make([]string, sym.Height)
	for y := range rows {
		b := make([]byte, sym.Width)
		for x := range b {
			b[x] = '.'
			if sym.Dark(x, y) {
				b[x] = '#'
			}
		}
		rows[y] = string(b)
	}
	return rows
}

// TestVectors mierzy kryterium K3. Część pierwsza: ciągi elementów z GS1 General Specifications dają dane
// z separatorami w miejscach podanych w pliku wektorów i wracają z każdego symbolu GS1. Część druga: przy
// ustalonej wersji, poziomie i masce (QR) albo rozmiarze (Data Matrix) symbol jest co do modułu taki sam jak
// symbol kodera odniesienia zapisany w testdata/vectors (pliki wytwarza i sprawdza tools/compare).
//
// REQ: GS1-003 GS1-005 QR-008 QR-010 DM-003 DM-012
func TestVectors(t *testing.T) {
	f, err := os.Open("testdata/vectors/gs1.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 0
	for sc := bufio.NewScanner(f); sc.Scan(); {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 3 {
			t.Fatalf("gs1.txt: %q does not have three columns", line)
		}
		count++
		want := []byte(strings.ReplaceAll(cols[1], "<GS>", "\x1d"))
		data, err := gs1.Parse(cols[0])
		if err != nil || !bytes.Equal(data, want) {
			t.Errorf("%s (%s): Parse gives %q, %v; want %q", cols[0], cols[2], data, err, want)
			continue
		}
		if text, err := gs1.Format(data); err != nil || text != cols[0] {
			t.Errorf("%s: Format gives %q, %v", cols[0], text, err)
		}
		dm, err := datamatrix.Encode(data, datamatrix.Options{GS1: true})
		if err != nil {
			t.Fatal(err)
		}
		if got, err := verify.DataMatrix(dm); err != nil || !got.GS1 || !bytes.Equal(got.Data, data) {
			t.Errorf("%s: GS1 DataMatrix reads %+v, %v", cols[0], got, err)
		}
		q, err := qr.Encode(data, qr.Options{GS1: true})
		if err != nil {
			t.Fatal(err)
		}
		if got, err := verify.QR(q); err != nil || !got.GS1 || !bytes.Equal(got.Data, data) {
			t.Errorf("%s: GS1 QR reads %+v, %v", cols[0], got, err)
		}
		bar, err := linear.GS1128(data, linear.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if got, err := verify.Code128(bar); err != nil || !got.GS1 || !bytes.Equal(got.Data, data) || bar.Text != cols[0] {
			t.Errorf("%s: GS1-128 reads %+v, %v; text %q", cols[0], got, err, bar.Text)
		}
	}
	if count < 10 {
		t.Errorf("only %d GS1 vectors", count)
	}

	kinds := map[string]int{}
	for _, v := range readMatrixVectors(t) {
		var sym *barcode.Symbol
		var err error
		switch v.fields["symbology"] {
		case "qr":
			sym, err = qr.Encode(v.data, qr.Options{
				Version: v.options["version"], Level: qr.Level(v.options["level"] + 1), Mask: qr.Mask(v.options["mask"] + 1), ECI: qr.ECINone,
			})
		case "datamatrix":
			sym, err = datamatrix.Encode(v.data, datamatrix.Options{Rows: v.options["rows"], Columns: v.options["columns"]})
		default:
			t.Fatalf("%s: unknown symbology %q", v.file, v.fields["symbology"])
		}
		if err != nil {
			t.Errorf("%s: %v", v.file, err)
			continue
		}
		kinds[v.fields["symbology"]]++
		if got := matrixRows(sym); strings.Join(got, "\n") != strings.Join(v.rows, "\n") {
			t.Errorf("%s (%s): symbol differs from the reference symbol:\n%s", v.file, v.fields["source"], strings.Join(got, "\n"))
		}
	}
	if kinds["qr"] < 6 || kinds["datamatrix"] < 6 {
		t.Errorf("matrix vectors: %v, want at least 6 per symbology", kinds)
	}
}
