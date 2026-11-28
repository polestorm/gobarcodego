package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/polestorm/gobarcodego/internal/gen"
)

// errTooLarge: koder odmówił, bo dane nie mieszczą się w symbolu. To poprawny wynik, liczony osobno od błędów.
var errTooLarge = errors.New("data too large for the symbology")

// encoder zapisuje próbkę jako PNG. Koder biblioteki i kodery odniesienia mają ten sam kształt, więc każdy może
// być kandydatem pomiaru; kandydat inny niż gobarcodego służy do sprawdzenia samego narzędzia.
type encoder struct {
	name     string
	supports func(gen.Sample) bool
	encode   func(s gen.Sample, path string, scale int) error
}

// candidateName to nazwa kodera biblioteki w poleceniach i raportach.
const candidateName = "gobarcodego"

// encoders: koder biblioteki dochodzi tu razem z pierwszą symboliką (etap 2); do tego czasu polecenia z domyślnym
// kandydatem kończą się komunikatem, że symbolika nie ma jeszcze kodera.
var encoders = []encoder{
	{"qrencode", func(s gen.Sample) bool { return s.Symbology == gen.QR && !s.GS1 }, qrencode},
	{"zxing", zxingSupports, zxingWrite},
	{"dmtxwrite", func(s gen.Sample) bool { return s.Symbology == gen.DataMatrix }, dmtxwrite},
}

func encoderByName(name string) *encoder {
	for i := range encoders {
		if encoders[i].name == name {
			return &encoders[i]
		}
	}
	return nil
}

const encodeTimeout = 30 * time.Second

func tooLarge(stderr []byte) bool {
	s := strings.ToLower(string(stderr))
	return strings.Contains(s, "too large") || strings.Contains(s, "too long")
}

func encodeError(name string, err error, stderr []byte) error {
	if tooLarge(stderr) {
		return errTooLarge
	}
	return fmt.Errorf("%s: %v: %s", name, err, firstLine(stderr))
}

func firstLine(b []byte) string {
	line, _, _ := strings.Cut(strings.TrimSpace(string(b)), "\n")
	return line
}

// qrencode: libqrencode z automatycznym wyborem trybów (cyfry, alfanumeryczny, bajty); bez GS1. Dane z bajtem
// zerowym wymagają opcji -8 (całość w trybie bajtowym): bez niej qrencode 4.1.1 ucina dane na pierwszym NUL.
func qrencode(s gen.Sample, path string, scale int) error {
	in := path + ".in"
	if err := os.WriteFile(in, s.Data, 0o600); err != nil {
		return err
	}
	defer os.Remove(in)
	args := []string{"-o", path, "-s", strconv.Itoa(scale), "-l", s.Level, "-r", in}
	if bytes.IndexByte(s.Data, 0) >= 0 {
		args = append(args, "-8")
	}
	_, stderr, err := run(encodeTimeout, nil, "qrencode", args...)
	if err != nil {
		return encodeError("qrencode", err, stderr)
	}
	return nil
}

var zxingFormat = map[gen.Symbology]string{
	gen.QR: "QRCode", gen.DataMatrix: "DataMatrix", gen.Code128: "Code128", gen.GS1128: "Code128",
	gen.EAN13: "EAN13", gen.EAN8: "EAN8", gen.UPCA: "UPCA", gen.ITF14: "ITF14", gen.PDF417: "PDF417",
}

// zxingSupports: Data Matrix zamawiamy w ZXingWriter tylko kwadratowy (opcja forceSquare). Bez niej ZXingWriter
// 3.2.0 wybiera także rozmiary prostokątne spoza ECC 200 (rozszerzenie DMRE, np. 26×40), których nie ma w zakresie
// v1 i których libdmtx nie czyta. Dla prostokątów odniesieniem jest dmtxwrite.
func zxingSupports(s gen.Sample) bool { return !(s.Symbology == gen.DataMatrix && s.Rect) }

// zxingWrite: ZXingWriter. Tekst idzie jako argument; dane, które nie są poprawnym UTF-8 albo zawierają NUL, jako
// plik z opcją -binary. Dane GS1 podajemy w zapisie z nawiasami z opcją gs1.
func zxingWrite(s gen.Sample, path string, scale int) error {
	args := []string{"-scale", strconv.Itoa(scale)}
	var opts []string
	if s.Level != "" {
		opts = append(opts, "ecLevel="+s.Level)
	}
	if s.Symbology == gen.DataMatrix {
		opts = append(opts, "forceSquare")
	}
	if s.Columns > 0 {
		opts = append(opts, "columns="+strconv.Itoa(s.Columns))
	}
	text := string(s.Data)
	if s.GS1 {
		opts = append(opts, "gs1")
		text = s.Elements
	}
	if len(opts) > 0 {
		args = append(args, "-options", strings.Join(opts, ","))
	}
	if !s.GS1 && (!utf8.Valid(s.Data) || bytes.IndexByte(s.Data, 0) >= 0) {
		in := path + ".in"
		if err := os.WriteFile(in, s.Data, 0o600); err != nil {
			return err
		}
		defer os.Remove(in)
		args = append(args, "-binary", zxingFormat[s.Symbology], in, path)
	} else {
		args = append(args, zxingFormat[s.Symbology], text, path)
	}
	_, stderr, err := run(encodeTimeout, nil, "ZXingWriter", args...)
	if err != nil {
		return encodeError("ZXingWriter", err, stderr)
	}
	return nil
}

// dmtxwrite: libdmtx z wyborem kodowania „best”. W trybie GS1 znak GS (29) oznacza FNC1: na początku i między
// elementami.
func dmtxwrite(s gen.Sample, path string, scale int) error {
	shape := "s"
	if s.Rect {
		shape = "r"
	}
	args := []string{"-e", "b", "-d", strconv.Itoa(scale), "-m", strconv.Itoa(4 * scale), "-s", shape, "-o", path}
	data := s.Data
	if s.GS1 {
		args = append(args, "-G", strconv.Itoa(gen.GS))
		data = append([]byte{gen.GS}, data...)
	}
	_, stderr, err := run(encodeTimeout, data, "dmtxwrite", args...)
	if err != nil {
		return encodeError("dmtxwrite", err, stderr)
	}
	return nil
}
