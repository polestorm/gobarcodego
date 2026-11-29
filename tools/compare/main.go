// Command compare mierzy kryteria K1 (odczyt) i K2 (sprawność) z ADR 0001: koduje powtarzalne losowe dane
// (internal/gen), zapisuje symbole jako PNG i oddaje je programom odniesienia uruchamianym jako czarna skrzynka
// (docs/provenance.md): dekoderom zxing-cpp, zbar i libdmtx oraz koderom libqrencode, zxing-cpp i libdmtx.
//
// Użycie (z katalogu tools/compare):
//
//	go run . tools                                    # programy odniesienia i ich wersje
//	go run . gen  -symbology qr -n 5                  # próbki generatora jako JSON
//	go run . png  -symbology qr -index 7 -out s.png   # obraz jednej próbki, do powtórzenia rozbieżności
//	go run . read -n 100000                           # K1: wszystkie symboliki, kandydat gobarcodego
//	go run . size -n 100000 -symbology qr,datamatrix  # K2
//	go run . read -candidate zxing -n 1000            # sprawdzenie samego narzędzia na koderze odniesienia
//	go run . read -candidate gobarcodego-pdf -gopdfgo P -gopdfgo-fonts D -n 200   # K8
//	go run . rivals -n 2000 -out ../../docs/measurements/rivals.json -doc ../../docs/comparison.md   # inne biblioteki Go
//	go run . sheet -out ../../docs/print-test -gopdfgo P -gopdfgo-fonts D   # K8: arkusz próbny do wydruku: SVG w PDF, raster 300 dpi
//
// Opcja -out zapisuje pełny raport JSON (ziarno, wersje programów, liczniki, pokrycie, lista rozbieżności).
// Kod wyjścia 1 oznacza niespełnione kryterium, 2 błąd użycia albo brak programu odniesienia.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/polestorm/gobarcodego/internal/gen"
)

// report to pełny zapis jednego przebiegu: wystarcza, żeby go powtórzyć i wyprowadzić liczby do tabel.
type report struct {
	Command   string            `json:"command"`
	Date      string            `json:"date"`
	Commit    string            `json:"commit"`
	Host      string            `json:"host"`
	Programs  map[string]string `json:"programs"`
	Candidate string            `json:"candidate"`
	Seed      uint64            `json:"seed"`
	Samples   int               `json:"samplesPerSymbology"`
	Scale     int               `json:"scale"`
	Read      []readReport      `json:"read,omitempty"`
	Size      []sizeReport      `json:"size,omitempty"`
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	symFlag := fs.String("symbology", "all", "comma-separated symbologies, or all")
	n := fs.Int("n", 1000, "samples per symbology")
	seed := fs.Uint64("seed", 1, "generator seed")
	scale := fs.Int("scale", 4, "pixels per module in PNG")
	cand := fs.String("candidate", candidateName, "encoder under test: gobarcodego, or a reference encoder to check the tool itself")
	out := fs.String("out", "", "write the full JSON report to this file")
	from := fs.String("from", "", "rivals: write the tables from this saved report instead of measuring")
	doc := fs.String("doc", "", "rivals: write the comparison tables (Markdown) to this file")
	index := fs.Int("index", -1, "gen, png: only the sample with this index")
	fs.StringVar(&gopdfgoPath, "gopdfgo", gopdfgoPath, "path to the gopdfgo program, for -candidate gobarcodego-pdf (default: $GOPDFGO)")
	fs.StringVar(&gopdfgoFonts, "gopdfgo-fonts", gopdfgoFonts, "font directory for gopdfgo (default: $GOPDFGO_FONTS)")
	fs.StringVar(&pdf417Second, "pdf417-second", pdf417Second, "second PDF417 decoder: pdf417decoder (external, needs tools/compare/.venv) or verify (the module's own matrix decoder, not independent)")
	fs.Parse(os.Args[2:])
	if pdf417Second != "pdf417decoder" && pdf417Second != "verify" {
		fatal(fmt.Errorf("unknown -pdf417-second %q", pdf417Second))
	}

	syms, err := parseSymbologies(*symFlag)
	if err != nil {
		fatal(err)
	}
	switch cmd {
	case "tools":
		v, err := versions()
		for _, p := range programs {
			ver := v[p.name]
			if ver == "" {
				ver = "MISSING"
			}
			fmt.Printf("%-12s %-40s %s\n", p.name, ver, p.role)
		}
		if err != nil {
			fatal(err)
		}
	case "gen":
		enc := json.NewEncoder(os.Stdout)
		for _, sym := range syms {
			if *index >= 0 {
				enc.Encode(gen.One(sym, *seed, *index))
				continue
			}
			for _, s := range gen.Samples(sym, *seed, *n) {
				enc.Encode(s)
			}
		}
	case "png":
		if *out == "" || *index < 0 || len(syms) != 1 {
			fatal(fmt.Errorf("png needs one -symbology, -index and -out with a file name"))
		}
		enc := encoderByName(*cand)
		if enc == nil {
			fatal(fmt.Errorf("unknown encoder %q", *cand))
		}
		if err := enc.encode(gen.One(syms[0], *seed, *index), *out, *scale); err != nil {
			fatal(err)
		}
	case "pdf417table":
		if *out == "" {
			fatal(fmt.Errorf("pdf417table needs -out with a file name"))
		}
		if err := pdf417Table(*out, *seed); err != nil {
			fatal(err)
		}
	case "rivals":
		if *from != "" {
			rivalsDocFrom(*from, *doc)
			break
		}
		runRivals(*seed, *n, *scale, *out, *doc)
	case "sheet":
		if *out == "" {
			fatal(fmt.Errorf("sheet needs -out with a directory"))
		}
		writeSheet(*out)
	case "read", "size":
		measure(cmd, syms, *cand, *seed, *n, *scale, *out)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: compare tools | gen | png | read | size | rivals | sheet [flags]; see the package comment")
	os.Exit(2)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "compare:", err)
	os.Exit(2)
}

func parseSymbologies(list string) ([]gen.Symbology, error) {
	if list == "all" {
		return gen.Symbologies, nil
	}
	var out []gen.Symbology
	for _, name := range strings.Split(list, ",") {
		found := false
		for _, s := range gen.Symbologies {
			if string(s) == name {
				out, found = append(out, s), true
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown symbology %q (known: %v)", name, gen.Symbologies)
		}
	}
	return out, nil
}

// commit zwraca skrót bieżącego commita z dopiskiem "+dirty", gdy drzewo robocze ma zmiany.
func commit() string {
	b, err := exec.Command("git", "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return "none"
	}
	c := strings.TrimSpace(string(b))
	if s, _ := exec.Command("git", "status", "--porcelain").Output(); len(s) > 0 {
		c += "+dirty"
	}
	return c
}

func measure(cmd string, syms []gen.Symbology, candName string, seed uint64, n, scale int, outPath string) {
	progs, err := versions()
	if err != nil {
		fatal(err)
	}
	for _, sym := range syms {
		if cmd == "read" && sym == gen.PDF417 && pdf417Second == "pdf417decoder" && progs[pdf417Python] == "" {
			fatal(fmt.Errorf("the second PDF417 decoder is missing: python3 -m venv .venv && .venv/bin/pip install pdf417decoder==1.0.8 pillow (in tools/compare), or use -pdf417-second verify"))
		}
	}
	cand := encoderByName(candName)
	if cand == nil {
		if candName == candidateName {
			fatal(fmt.Errorf("gobarcodego has no encoder yet (docs/roadmap.md, stage 2); use -candidate with a reference encoder to check the tool"))
		}
		fatal(fmt.Errorf("unknown encoder %q", candName))
	}
	dir, err := os.MkdirTemp("", "gobarcodego-compare-")
	if err != nil {
		fatal(err)
	}
	defer os.RemoveAll(dir)

	rep := report{
		Command: strings.Join(os.Args[1:], " "), Date: time.Now().Format("2006-01-02"), Commit: commit(),
		Host:     fmt.Sprintf("%s/%s, %d CPU, %s", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.Version()),
		Programs: progs, Candidate: candName, Seed: seed, Samples: n, Scale: scale,
	}
	progress := func(sym gen.Symbology) func(int) {
		return func(done int) { fmt.Fprintf(os.Stderr, "\r%-10s %d/%d", sym, done, n) }
	}
	failed := false
	for _, sym := range syms {
		if cmd == "size" && sym != gen.QR && sym != gen.DataMatrix && sym != gen.PDF417 {
			continue // K2 dotyczy wersji QR i rozmiaru Data Matrix
		}
		start := time.Now()
		if cmd == "read" {
			r := measureRead(cand, sym, seed, n, scale, dir, progress(sym))
			rep.Read = append(rep.Read, r)
			fmt.Fprintf(os.Stderr, "\r")
			fmt.Printf("%-10s encoded %d of %d (unsupported %d, too large %d, errors %d); read identically: %s %d, %s %d, both %d; %d size(s); %s\n",
				sym, r.Encoded, r.Samples, r.Unsupported, r.TooLarge, r.EncodeErrors,
				r.Decoders[0], r.ReadBy[r.Decoders[0]], r.Decoders[1], r.ReadBy[r.Decoders[1]], r.ReadByBoth, len(r.Sizes), time.Since(start).Round(time.Second))
			if len(r.Retried) > 0 {
				fmt.Printf("    read only on a repeated attempt with other decoder settings: %s %d, %s %d\n",
					r.Decoders[0], r.Retried[r.Decoders[0]], r.Decoders[1], r.Retried[r.Decoders[1]])
			}
			for _, f := range r.Failures[:min(5, len(r.Failures))] {
				fmt.Printf("    #%d %s len %d %s: %s\n", f.Index, f.Class, f.Length, f.Level, f.Detail)
			}
			if r.Encoded > 0 && !r.ok() || r.Encoded == 0 && r.Unsupported < r.Samples {
				failed = true
			}
		} else {
			r := measureSize(cand, sym, seed, n, scale, dir, progress(sym))
			rep.Size = append(rep.Size, r)
			fmt.Fprintf(os.Stderr, "\r")
			fmt.Printf("%-10s vs %v: compared %d of %d (unsupported %d); smaller %d, equal %d, larger %d; not larger %.2f%%; no reference %d, unreadable %d; %s\n",
				sym, r.References, r.Compared, r.Samples, r.Unsupported, r.Smaller, r.Equal, r.Larger, 100*r.notLargerShare(), r.NoReference, r.Unreadable, time.Since(start).Round(time.Second))
			if t := r.SameBytes; t.Compared > 0 {
				fmt.Printf("    vs references carrying the same bytes: compared %d; smaller %d, equal %d, larger %d; not larger %.2f%%\n",
					t.Compared, t.Smaller, t.Equal, t.Larger, 100*float64(t.Smaller+t.Equal)/float64(t.Compared))
			}
			classes := r.LargerByClass
			if len(classes) > 0 {
				keys := make([]string, 0, len(classes))
				for k := range classes {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				fmt.Printf("    larger by class:")
				for _, k := range keys {
					fmt.Printf(" %s %d", k, classes[k])
				}
				fmt.Println()
			}
			// K2 liczy się wobec symboli odniesienia niosących te same bajty (ADR 0001).
			if t := r.SameBytes; t.Compared > 0 && 100*(t.Smaller+t.Equal) < 99*t.Compared {
				failed = true
			}
		}
	}
	if outPath != "" {
		b, _ := json.MarshalIndent(rep, "", "  ")
		if err := os.WriteFile(outPath, append(b, '\n'), 0o644); err != nil {
			fatal(err)
		}
	}
	if failed {
		os.RemoveAll(dir)
		os.Exit(1)
	}
}
