package main

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/polestorm/gobarcodego/internal/gen"
)

// pdf417Second to drugi dekoder PDF417: "pdf417decoder" albo "verify" (opcja -pdf417-second).
var pdf417Second = "pdf417decoder"

// decodersFor zwraca dwa niezależne dekodery wymagane przez K1 dla symboliki.
func decodersFor(sym gen.Symbology) [2]string {
	if sym == gen.DataMatrix {
		return [2]string{"zxing", "dmtx"}
	}
	if sym == gen.PDF417 {
		// Drugi dekoder zewnętrzny to pakiet pdf417decoder (decyzja właściciela z 2026-11-29, pytanie 9);
		// "verify" to własny dekoder macierzy, który K1 nie spełnia.
		return [2]string{"zxing", pdf417Second}
	}
	return [2]string{"zxing", "zbar"}
}

// zxingFormatName to nazwa, którą ZXingReader podaje w polu Format. UPC-A zgłasza jako EAN-13 z zerem na początku.
var zxingFormatName = map[gen.Symbology]string{
	gen.QR: "QR Code", gen.DataMatrix: "Data Matrix", gen.Code128: "Code 128", gen.GS1128: "Code 128",
	gen.EAN13: "EAN-13", gen.EAN8: "EAN-8", gen.UPCA: "EAN-13", gen.ITF14: "ITF", gen.PDF417: "PDF417",
}

// gs1Identifier to identyfikator symboliki, którym dekoder potwierdza dane GS1 (FNC1 na pierwszej pozycji).
var gs1Identifier = map[gen.Symbology]string{gen.QR: "]Q3", gen.DataMatrix: "]d2", gen.GS1128: "]C1"}

// match rozstrzyga, czy odczyt r dekodera dec jest identyczny z danymi próbki. Zwraca sposób zgodności
// ("bytes" albo "text") albo opis rozbieżności.
//
// Reguły poza równością bajtów:
//   - UPC-A: zxing-cpp i zbar zgłaszają symbol jako EAN-13, czyli z zerem na początku;
//   - GS1 w dmtxread: znak GS stoi także w miejscu początkowego FNC1;
//   - GS1 w zxing-cpp: identyfikator symboliki musi wskazywać GS1;
//   - dane tekstowe: wystarcza równość treści po zamianie na UTF-8 przez dekoder (symbol może nieść tekst
//     w innym kodowaniu, np. kanji w Shift JIS); dla klasy "binary" liczą się tylko bajty.
func match(s gen.Sample, dec string, r reading) (how string, diff string) {
	if !r.Found {
		return "", "not read: " + r.Err
	}
	if dec == "zxing" {
		if want := zxingFormatName[s.Symbology]; r.Format != want {
			return "", fmt.Sprintf("format %q, want %q", r.Format, want)
		}
		if s.GS1 && r.Identifier != gs1Identifier[s.Symbology] {
			return "", fmt.Sprintf("symbology identifier %q, want %q (GS1)", r.Identifier, gs1Identifier[s.Symbology])
		}
		if !s.GS1 && isGS1Identifier(r.Identifier) {
			return "", fmt.Sprintf("symbology identifier %q marks GS1 data, sample is not GS1", r.Identifier)
		}
	}
	want := s.Data
	switch {
	case s.Symbology == gen.UPCA:
		want = append([]byte{'0'}, want...)
	case s.GS1 && dec == "dmtx":
		want = append([]byte{gen.GS}, want...)
	}
	if bytes.Equal(r.Bytes, want) {
		return "bytes", ""
	}
	if s.Class != "binary" && r.Text != nil && bytes.Equal(r.Text, want) {
		return "text", ""
	}
	return "", fmt.Sprintf("read %d byte(s) %s, want %d byte(s) %s", len(r.Bytes), preview(r.Bytes), len(want), preview(want))
}

func isGS1Identifier(id string) bool {
	for _, v := range gs1Identifier {
		if id == v {
			return true
		}
	}
	return false
}

func preview(b []byte) string {
	if len(b) > 24 {
		return strconv.Quote(string(b[:24])) + "…"
	}
	return strconv.Quote(string(b))
}

// symbolSize zamienia pole Version z ZXingReader na miarę do porównań K2: numer wersji QR albo liczbę modułów
// Data Matrix (wiersze × kolumny). Zwraca 0, gdy pola nie da się odczytać.
func symbolSize(version string) int {
	if r, c, ok := strings.Cut(version, "x"); ok {
		rows, err1 := strconv.Atoi(r)
		cols, err2 := strconv.Atoi(c)
		if err1 != nil || err2 != nil {
			return 0
		}
		return rows * cols
	}
	n, err := strconv.Atoi(version)
	if err != nil {
		return 0
	}
	return n
}
