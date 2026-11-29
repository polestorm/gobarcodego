package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/verify"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/polestorm/gobarcodego/internal/gen"
)

// reading to wynik jednego dekodera dla jednego obrazu.
type reading struct {
	Found      bool
	Bytes      []byte // surowe bajty symbolu
	Text       []byte // treść po zamianie na UTF-8 przez dekoder; nil, gdy dekoder jej nie podał
	Format     string // nazwa symboliki według dekodera (tylko zxing)
	Identifier string // identyfikator symboliki, np. "]d2" (tylko zxing)
	Version    string // wersja QR albo rozmiar Data Matrix "RxC" (tylko zxing)
	Level      string // poziom korekcji QR (tylko zxing)
	Err        string
}

const decodeTimeout = 60 * time.Second

// zxingRecord to pola wiersza JSON z ZXingReader, z których korzystamy.
type zxingRecord struct {
	FilePath   string
	Text       string
	Bytes      string
	Identifier string
	Format     string
	Version    string
	ECLevel    string
}

var zxingField = regexp.MustCompile(`"(FilePath|Bytes|Identifier|Format|Version|ECLevel)":"([^"]*)"`)

// parseZXing czyta wyjście `ZXingReader -json`: jeden obiekt na wiersz i symbol. Gdy wiersz nie jest poprawnym
// JSON-em (treść binarna w polu Text), pola bez znaków specjalnych wyciąga wyrażenie regularne, a Text zostaje
// pusty.
func parseZXing(out []byte) map[string]reading {
	res := map[string]reading{}
	for _, line := range bytes.Split(out, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var rec zxingRecord
		hasText := true
		if err := json.Unmarshal(line, &rec); err != nil {
			hasText = false
			rec = zxingRecord{}
			for _, m := range zxingField.FindAllSubmatch(line, -1) {
				v := string(m[2])
				switch string(m[1]) {
				case "FilePath":
					rec.FilePath = v
				case "Bytes":
					rec.Bytes = v
				case "Identifier":
					rec.Identifier = v
				case "Format":
					rec.Format = v
				case "Version":
					rec.Version = v
				case "ECLevel":
					rec.ECLevel = v
				}
			}
		}
		if rec.FilePath == "" {
			continue
		}
		if _, dup := res[rec.FilePath]; dup {
			continue // pierwszy symbol z obrazu; obrazy pomiaru mają jeden
		}
		b, err := hex.DecodeString(strings.ReplaceAll(rec.Bytes, " ", ""))
		r := reading{Found: err == nil, Bytes: b, Format: rec.Format, Identifier: rec.Identifier, Version: rec.Version, Level: rec.ECLevel}
		if err != nil {
			r.Err = "bad Bytes field: " + err.Error()
		}
		if hasText {
			r.Text = []byte(rec.Text)
		}
		res[rec.FilePath] = r
	}
	return res
}

// zxingRead czyta wiele obrazów jednym uruchomieniem ZXingReader. Niepusty format ogranicza szukanie do jednej
// symboliki (opcja -formats); pusty szuka wszystkich.
func zxingRead(paths []string, format string) map[string]reading {
	res := map[string]reading{}
	args := []string{"-json"}
	if format != "" {
		args = append(args, "-formats", format)
	}
	const chunk = 100
	for start := 0; start < len(paths); start += chunk {
		end := min(start+chunk, len(paths))
		out, stderr, err := run(decodeTimeout*time.Duration(end-start), nil, "ZXingReader", append(args[:len(args):len(args)], paths[start:end]...)...)
		got := parseZXing(out)
		for _, p := range paths[start:end] {
			r, ok := got[p]
			if !ok {
				r.Err = "no symbol found"
				if err != nil {
					r.Err = err.Error() + ": " + firstLine(stderr)
				}
			}
			res[p] = r
		}
	}
	return res
}

// verifyRead czyta obraz PDF417 własnym dekoderem idealnej macierzy (internal/verify). To nie jest dekoder
// niezależny w rozumieniu K1: służy do pomiaru sprawności (liczba słów danych) i zastępuje drugi dekoder
// zewnętrzny, gdy pakietu pdf417decoder nie ma (opcja -pdf417-second verify).
func verifyRead(path string, scale int) reading {
	var got *verify.PDF417Result
	sym, err := symbolFromPNG(path, scale)
	if err == nil {
		sym.QuietLeft, sym.QuietRight, sym.QuietTop, sym.QuietBottom = 2, 2, 2, 2 // obraz ma strefę ciszy; ramka ciemnych pikseli jej nie niesie
		got, err = verify.PDF417(sym)
	}
	if err != nil {
		// Obraz ze strony PDF: moduł nie ma całkowitej liczby pikseli.
		first := err
		_, err = pdf417FromRaster(path, func(s *barcode.Symbol) bool {
			r, e := verify.PDF417(s)
			if e == nil {
				got = r
			}
			return e == nil
		})
		if err != nil {
			return reading{Err: first.Error() + "; " + err.Error()}
		}
	}
	return reading{Found: true, Bytes: got.Data, Version: strconv.Itoa(got.DataCodewords)}
}

// pdf417DecoderRead czyta obraz pakietem pdf417decoder przez skrypt pdf417decode.py.
func pdf417DecoderRead(path string) reading {
	out, stderr, err := run(decodeTimeout, nil, pdf417Python, "-I", pdf417Script, path)
	if err != nil {
		return reading{Err: err.Error() + ": " + firstLine(stderr)}
	}
	fields := strings.Split(strings.TrimSpace(string(out)), "\t")
	if len(fields) < 2 || fields[0] != path {
		return reading{Err: "unexpected output: " + firstLine(out)}
	}
	if fields[1] == "-" {
		return reading{Err: strings.Join(fields[2:], " ")}
	}
	b, err := hex.DecodeString(fields[1])
	if err != nil {
		return reading{Err: "bad hex: " + err.Error()}
	}
	return reading{Found: true, Bytes: b}
}

// zbarSymbology to nazwa symboliki w ustawieniach zbar. UPC-A zbar zgłasza jako EAN-13.
var zbarSymbology = map[gen.Symbology]string{
	gen.QR: "qrcode", gen.Code128: "code128", gen.GS1128: "code128", gen.EAN13: "ean13", gen.EAN8: "ean8",
	gen.UPCA: "ean13", gen.ITF14: "i25",
}

// zbarArgs włącza w zbar tylko oczekiwaną symbolikę. Z domyślnymi ustawieniami zbar 0.23.95 szuka wszystkich
// symbolik naraz i w gęstym symbolu QR znajduje czasem dodatkowy, fałszywy kod 1D, który dopisuje do wyniku
// (pomiar 2026-11-27: 5 z 17 349 symboli QR, wszystkie z danymi binarnymi).
func zbarArgs(sym gen.Symbology, path string, more ...string) []string {
	args := []string{"-q", "--raw", "--oneshot", "-Sdisable", "-S" + zbarSymbology[sym] + ".enable"}
	return append(append(args, more...), path)
}

// zbarRead czyta jeden obraz: najpierw surowe bajty; treść po zamianie zestawu znaków dociąga zbarText.
func zbarRead(sym gen.Symbology, path string) reading {
	out, stderr, err := run(decodeTimeout, nil, "zbarimg", zbarArgs(sym, path, "-Sbinary")...)
	if err != nil {
		return reading{Err: "no symbol found: " + firstLine(stderr)}
	}
	return reading{Found: true, Bytes: out}
}

// zbarText czyta ten sam obraz bez trybu binarnego: zbar zamienia wtedy treść na UTF-8.
func zbarText(sym gen.Symbology, path string) []byte {
	out, _, err := run(decodeTimeout, nil, "zbarimg", zbarArgs(sym, path)...)
	if err != nil {
		return nil
	}
	return out
}

// dmtxRead czyta jeden obraz Data Matrix. W trybie GS1 dmtxread wypisuje znak GS w miejscu każdego FNC1 (także
// początkowego); bez tego trybu FNC1 znika z wyniku.
//
// Lokalizator dmtxread 0.7.5 z domyślnymi ustawieniami myli się w skali 4 na części symboli prostokątnych: nie
// znajduje symbolu (pomiar z 2026-11-27 na symbolach z własnego kodera libdmtx: 3 z 2000, wszystkie 8×32; potem
// 1 z 6000, 16×36) albo bierze fragment symbolu za mały symbol i zwraca kilka przypadkowych bajtów (pomiar
// z 2026-11-28: 1 ze 100 000, 16×48). Te same obrazy czyta z innym ustawieniem szukania: węższą tolerancją kąta
// narożników (-q 10) albo pomniejszeniem obrazu (-S 2). Dlatego odczyt, którego accept nie przyjmuje, powtarzamy
// z tymi opcjami: obraz i dekoder są te same, zmienia się tylko sposób szukania symbolu. retried mówi, że
// przyjęty odczyt pochodzi z powtórki. Czy to wystarcza dla K1, rozstrzyga pytanie 6 w
// docs/adr/open-questions.md.
func dmtxRead(path string, s gen.Sample, accept func(reading) bool) (r reading, retried bool) {
	args := []string{"-N1", "-m", strconv.Itoa(int(decodeTimeout.Milliseconds()) / 2)}
	if s.GS1 {
		args = append(args, "-G", strconv.Itoa(gen.GS))
	}
	var first reading
	for n, extra := range [][]string{nil, {"-q", "10"}, {"-S", "2"}} {
		out, stderr, err := run(decodeTimeout, nil, "dmtxread", append(append(args[:len(args):len(args)], extra...), path)...)
		r := reading{Found: true, Bytes: out}
		if err != nil || len(out) == 0 {
			r = reading{Err: "no symbol found: " + firstLine(stderr)}
		}
		if accept(r) {
			return r, n > 0
		}
		if n == 0 {
			first = r
		}
	}
	return first, false // rozbieżność opisuje odczyt z ustawieniami domyślnymi
}
