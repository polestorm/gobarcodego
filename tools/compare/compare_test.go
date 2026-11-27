package main

import (
	"os/exec"
	"testing"

	"github.com/polestorm/gobarcodego/internal/gen"
)

func TestMatch(t *testing.T) {
	gs1 := gen.Sample{Symbology: gen.DataMatrix, Class: "gs1", GS1: true, Data: []byte("10AB\x1d2112")}
	tests := []struct {
		name string
		s    gen.Sample
		dec  string
		r    reading
		how  string
	}{
		{"bytes", gen.Sample{Symbology: gen.QR, Class: "ascii", Data: []byte("abc")}, "zbar", reading{Found: true, Bytes: []byte("abc")}, "bytes"},
		{"not found", gen.Sample{Symbology: gen.QR, Data: []byte("abc")}, "zbar", reading{}, ""},
		{"different", gen.Sample{Symbology: gen.QR, Class: "ascii", Data: []byte("abc")}, "zbar", reading{Found: true, Bytes: []byte("abd")}, ""},
		{"truncated", gen.Sample{Symbology: gen.QR, Class: "binary", Data: []byte("a\x00b")}, "zbar", reading{Found: true, Bytes: []byte("a")}, ""},
		{"text in another charset", gen.Sample{Symbology: gen.QR, Class: "kana", Data: []byte("こ")}, "zxing",
			reading{Found: true, Format: "QR Code", Bytes: []byte{0x82, 0xB1}, Text: []byte("こ")}, "text"},
		{"binary ignores text", gen.Sample{Symbology: gen.QR, Class: "binary", Data: []byte("こ")}, "zxing",
			reading{Found: true, Format: "QR Code", Bytes: []byte{0x82, 0xB1}, Text: []byte("こ")}, ""},
		{"wrong format", gen.Sample{Symbology: gen.EAN8, Data: []byte("59012344")}, "zxing",
			reading{Found: true, Format: "Code 128", Bytes: []byte("59012344")}, ""},
		{"UPC-A as EAN-13", gen.Sample{Symbology: gen.UPCA, Data: []byte("036000291452")}, "zxing",
			reading{Found: true, Format: "EAN-13", Bytes: []byte("0036000291452")}, "bytes"},
		{"UPC-A without the zero", gen.Sample{Symbology: gen.UPCA, Data: []byte("036000291452")}, "zbar",
			reading{Found: true, Bytes: []byte("036000291452")}, ""},
		{"GS1 zxing", gs1, "zxing", reading{Found: true, Format: "Data Matrix", Identifier: "]d2", Bytes: gs1.Data}, "bytes"},
		{"GS1 without FNC1", gs1, "zxing", reading{Found: true, Format: "Data Matrix", Identifier: "]d1", Bytes: gs1.Data}, ""},
		{"GS1 dmtx", gs1, "dmtx", reading{Found: true, Bytes: append([]byte{gen.GS}, gs1.Data...)}, "bytes"},
		{"GS1 dmtx without leading FNC1", gs1, "dmtx", reading{Found: true, Bytes: gs1.Data}, ""},
		{"unexpected GS1", gen.Sample{Symbology: gen.Code128, Data: []byte("10AB")}, "zxing",
			reading{Found: true, Format: "Code 128", Identifier: "]C1", Bytes: []byte("10AB")}, ""},
	}
	for _, tc := range tests {
		how, diff := match(tc.s, tc.dec, tc.r)
		if how != tc.how || (how == "") == (diff == "") {
			t.Errorf("%s: match = %q, %q; want %q", tc.name, how, diff, tc.how)
		}
	}
}

func TestParseZXing(t *testing.T) {
	out := []byte(`Failed to read image: x.png (Unable to open file)
{"FilePath":"a.png","Text":"hi","Bytes":"68 69","Identifier":"]Q1","Format":"QR Code","Version":"3","ECLevel":"M"}
{"FilePath":"b.png","Text":"bad ` + "\x01\xff" + ` escape \q","Bytes":"00 FF","Identifier":"]d1","Format":"Data Matrix","Version":"12x26"}
{"FilePath":"a.png","Text":"second symbol","Bytes":"00"}
`)
	got := parseZXing(out)
	a := got["a.png"]
	if !a.Found || string(a.Bytes) != "hi" || string(a.Text) != "hi" || a.Version != "3" || a.Level != "M" || a.Format != "QR Code" || a.Identifier != "]Q1" {
		t.Errorf("a.png = %+v", a)
	}
	b := got["b.png"]
	if !b.Found || string(b.Bytes) != "\x00\xff" || b.Text != nil || b.Version != "12x26" || b.Format != "Data Matrix" {
		t.Errorf("b.png = %+v", b)
	}
	if len(got) != 2 {
		t.Errorf("got %d readings, want 2", len(got))
	}
}

func TestSymbolSize(t *testing.T) {
	for in, want := range map[string]int{"1": 1, "40": 40, "10x10": 100, "8x32": 256, "": 0, "x": 0, "M2": 0} {
		if got := symbolSize(in); got != want {
			t.Errorf("symbolSize(%q) = %d, want %d", in, got, want)
		}
	}
}

// TestReferenceRoundTrip sprawdza samo narzędzie na programach odniesienia: symbol z kodera odniesienia muszą
// odczytać identycznie oba dekodery. Kandydatami są tu kodery, o których wiemy z pomiaru, że nie dodają do danych
// niczego, czego drugi dekoder nie rozumie (docs/testing.md, „Programy odniesienia”). Bez programów odniesienia
// test jest pomijany.
func TestReferenceRoundTrip(t *testing.T) {
	for _, p := range programs {
		if _, err := exec.LookPath(p.name); err != nil {
			t.Skipf("%s not installed", p.name)
		}
	}
	dir := t.TempDir()
	for _, tc := range []struct {
		enc string
		sym gen.Symbology
	}{
		{"qrencode", gen.QR}, {"dmtxwrite", gen.DataMatrix}, {"zxing", gen.Code128}, {"zxing", gen.GS1128},
		{"zxing", gen.EAN13}, {"zxing", gen.EAN8}, {"zxing", gen.UPCA}, {"zxing", gen.ITF14},
	} {
		r := measureRead(encoderByName(tc.enc), tc.sym, 1, 45, 4, dir, nil)
		if !r.ok() {
			t.Errorf("%s by %s: %d encoded, %d read by both, %d encode error(s): %+v", tc.sym, tc.enc, r.Encoded, r.ReadByBoth, r.EncodeErrors, r.Failures)
		}
	}
	s := measureSize(encoderByName("dmtxwrite"), gen.DataMatrix, 1, 45, 4, dir, nil)
	if s.Compared == 0 || s.Smaller+s.Equal+s.Larger != s.Compared {
		t.Errorf("size: %+v", s)
	}
}
