package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/gobarcodego/barcode"
	"github.com/polestorm/gobarcodego/internal/gen"
	"github.com/polestorm/gobarcodego/internal/verify"
	"github.com/polestorm/gobarcodego/qr"
)

// Polecenie rivals: porównanie z innymi bibliotekami Go (docs/methodology.md, „Comparison with other Go
// libraries”). Zapisuje surowy raport JSON i tabele docs/comparison.md.

// rivalRead to odczyt symboli jednej biblioteki dla jednej symboliki na wspólnym zakresie korpusu.
type rivalRead struct {
	Library   string        `json:"library"`
	Symbology gen.Symbology `json:"symbology"`
	Samples   int           `json:"samples"` // próbki korpusu we wspólnym zakresie
	Refused   int           `json:"refused"` // jawna odmowa „za dużo danych”
	Errors    int           `json:"errors"`  // inne błędy i paniki kodera
	Encoded   int           `json:"encoded"`
	Read      int           `json:"read"` // odczytane identycznie przez oba dekodery
	// Porównanie rozmiaru z gobarcodego na próbkach odczytanych u obu (QR: wersja; Data Matrix: liczba modułów).
	Compared int       `json:"compared,omitempty"`
	Larger   int       `json:"larger,omitempty"`
	Smaller  int       `json:"smaller,omitempty"`
	Failures []failure `json:"failures,omitempty"`
}

// rivalSpeed to czas kodowania jednego symbolu (bez rysowania).
type rivalSpeed struct {
	Library     string  `json:"library"`
	Case        string  `json:"case"`
	NsPerOp     float64 `json:"nsPerOp"` // mediana z przebiegów
	Runs        []int64 `json:"runsNsPerOp"`
	BytesPerOp  int64   `json:"bytesPerOp"`
	AllocsPerOp int64   `json:"allocsPerOp"`
}

// rivalBuild to rozmiar programu kodującego QR i moduły, od których zależy.
type rivalBuild struct {
	Library      string   `json:"library"`
	Version      string   `json:"version"`
	ProgramBytes int64    `json:"programBytes"`
	AddedBytes   int64    `json:"addedBytes"` // minus program bez biblioteki
	OtherModules []string `json:"otherModules"`
}

type rivalsReport struct {
	Command  string            `json:"command"`
	Date     string            `json:"date"`
	Commit   string            `json:"commit"`
	Host     string            `json:"host"`
	Programs map[string]string `json:"programs"`
	Seed     uint64            `json:"seed"`
	Samples  int               `json:"samplesPerSymbology"`
	Scale    int               `json:"scale"`
	Scope    map[string]int    `json:"scope"` // symbolika → próbki we wspólnym zakresie
	Read     []rivalRead       `json:"read"`
	// QRMasks: biblioteka → maska → liczba symboli QR z tą maską (odczytana z symbolu własnym dekoderem).
	QRMasks map[string]map[string]int `json:"qrMasks"`
	Speed   []rivalSpeed              `json:"speed"`
	Build   []rivalBuild              `json:"build"`
}

const ours = "gobarcodego"

// rivalSymbologies to symboliki porównania, w kolejności tabel.
var rivalSymbologies = []gen.Symbology{gen.QR, gen.DataMatrix, gen.PDF417, gen.Code128, gen.EAN13, gen.EAN8, gen.UPCA, gen.ITF14}

// speedCases to dane pomiaru szybkości: po jednym typowym symbolu na symbolikę.
var speedCases = []gen.Sample{
	{Symbology: gen.QR, Class: "url", Level: "M", Data: []byte("https://example.com/d/F-31/3?rev=7&check=5d41402abc4b2a76b9719d")},
	{Symbology: gen.DataMatrix, Class: "ascii", Data: []byte("LOT 2026-11/A7 EXP 2027-12-31 SN 000417")},
	{Symbology: gen.PDF417, Class: "text", Data: []byte("Shipment 00395212345000000015, 12 cartons, consignee PL-00-950 Warszawa")},
	{Symbology: gen.Code128, Class: "ascii", Data: []byte("EQ-2026-00417")},
	{Symbology: gen.EAN13, Class: "digits", Data: []byte("5901234123457")},
}

// rivalsDocFrom pisze tabele z zapisanego raportu, bez ponownego pomiaru.
func rivalsDocFrom(reportPath, docPath string) {
	b, err := os.ReadFile(reportPath)
	if err != nil {
		fatal(err)
	}
	var rep rivalsReport
	if err := json.Unmarshal(b, &rep); err != nil {
		fatal(err)
	}
	if err := os.WriteFile(docPath, []byte(rivalsDoc(&rep)), 0o644); err != nil {
		fatal(err)
	}
}

func runRivals(seed uint64, n, scale int, outPath, docPath string) {
	progs, err := versions()
	if err != nil {
		fatal(err)
	}
	if progs[pdf417Python] == "" {
		fatal(fmt.Errorf("the comparison needs the second PDF417 decoder (docs/methodology.md)"))
	}
	dir, err := os.MkdirTemp("", "gobarcodego-rivals-")
	if err != nil {
		fatal(err)
	}
	defer os.RemoveAll(dir)
	rep := rivalsReport{
		Command: strings.Join(os.Args[1:], " "), Date: time.Now().Format("2006-01-02"), Commit: commit(),
		Host:     fmt.Sprintf("%s/%s, %d CPU, %s", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.Version()),
		Programs: progs, Seed: seed, Samples: n, Scale: scale, Scope: map[string]int{},
	}
	candidate := &encoder{name: ours, supports: rivalCommon, encode: candidateEncode}
	for _, sym := range rivalSymbologies {
		fmt.Fprintf(os.Stderr, "%s: %s\n", sym, ours)
		base := measureRead(candidate, sym, seed, n, scale, dir, nil)
		rep.Scope[string(sym)] = base.Samples - base.Unsupported
		rep.Read = append(rep.Read, toRivalRead(ours, base, nil))
		for i := range rivals {
			r := &rivals[i]
			if !r.encodes(sym) {
				continue
			}
			fmt.Fprintf(os.Stderr, "%s: %s\n", sym, r.name)
			enc := rivalEncoder(r)
			enc.supports = rivalCommon
			got := measureRead(enc, sym, seed, n, scale, dir, nil)
			rep.Read = append(rep.Read, toRivalRead(r.name, got, &base))
		}
	}
	rep.QRMasks = measureMasks(seed)
	rep.Speed = measureSpeed()
	rep.Build, err = measureBuild(dir, rep.Commit)
	if err != nil {
		fatal(err)
	}
	if outPath != "" {
		b, _ := json.MarshalIndent(rep, "", "  ")
		if err := os.WriteFile(outPath, append(b, '\n'), 0o644); err != nil {
			fatal(err)
		}
	}
	doc := rivalsDoc(&rep)
	if docPath != "" {
		if err := os.WriteFile(docPath, []byte(doc), 0o644); err != nil {
			fatal(err)
		}
	} else {
		fmt.Print(doc)
	}
}

func toRivalRead(name string, r readReport, base *readReport) rivalRead {
	out := rivalRead{
		Library: name, Symbology: r.Symbology, Samples: r.Samples - r.Unsupported, Refused: r.TooLarge,
		Errors: r.EncodeErrors, Encoded: r.Encoded, Read: r.ReadByBoth,
	}
	if len(r.Failures) > 5 {
		r.Failures = r.Failures[:5]
	}
	out.Failures = r.Failures
	if base != nil && (r.Symbology == gen.QR || r.Symbology == gen.DataMatrix) {
		for index, v := range r.readVersion {
			a, b := symbolSize(v), symbolSize(base.readVersion[index])
			if a == 0 || b == 0 {
				continue
			}
			out.Compared++
			switch {
			case a > b:
				out.Larger++
			case a < b:
				out.Smaller++
			}
		}
	}
	return out
}

// measureMasks odczytuje maskę z symboli QR każdej biblioteki dla pierwszych 400 próbek korpusu (ze wspólnego
// zakresu, do 300 bajtów): biblioteka, która zawsze daje tę samą maskę, nie wybiera jej według oceny karnej.
func measureMasks(seed uint64) map[string]map[string]int {
	out := map[string]map[string]int{}
	count := func(name string, encode func(gen.Sample) (*barcode.Symbol, error)) {
		out[name] = map[string]int{}
		for i := 0; i < 400; i++ {
			s := gen.One(gen.QR, seed, i)
			if !rivalCommon(s) || len(s.Data) > 300 {
				continue
			}
			sym, err := encode(s)
			if err != nil {
				continue
			}
			sym.QuietLeft, sym.QuietRight, sym.QuietTop, sym.QuietBottom = 4, 4, 4, 4
			if got, err := verify.QR(sym); err == nil {
				out[name][strconv.Itoa(got.Mask)]++
			} else {
				out[name]["unread"]++
			}
		}
	}
	count(ours, candidateSymbol)
	for i := range rivals {
		r := &rivals[i]
		count(r.name, func(s gen.Sample) (*barcode.Symbol, error) { return rivalSymbol(r, s) })
	}
	return out
}

// fixedMaskCase to przypadek pomiaru czasu QR ze stałą maską (qr.Options.Mask), tylko dla gobarcodego.
const fixedMaskCase = "qr-fixed-mask"

// measureSpeed mierzy czas zakodowania jednego symbolu: 7 przebiegów testing.Benchmark, mediana.
func measureSpeed() []rivalSpeed {
	testing.Init()
	var out []rivalSpeed
	bench := func(name string, c gen.Sample, f func() error) {
		if err := f(); err != nil {
			fmt.Fprintf(os.Stderr, "speed: %s, %s: %v\n", name, c.Symbology, err)
			return
		}
		s := rivalSpeed{Library: name, Case: string(c.Symbology)}
		for run := 0; run < 7; run++ {
			res := testing.Benchmark(func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					f()
				}
			})
			s.Runs = append(s.Runs, res.NsPerOp())
			s.BytesPerOp, s.AllocsPerOp = res.AllocedBytesPerOp(), res.AllocsPerOp()
		}
		sorted := append([]int64(nil), s.Runs...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
		s.NsPerOp = float64(sorted[len(sorted)/2])
		out = append(out, s)
		fmt.Fprintf(os.Stderr, "speed: %s, %s: %.0f ns\n", name, c.Symbology, s.NsPerOp)
	}
	for _, c := range speedCases {
		c := c
		bench(ours, c, func() error { _, err := candidateSymbol(c); return err })
		if c.Symbology == gen.QR {
			fixed := c
			fixed.Symbology = fixedMaskCase
			bench(ours, fixed, func() error {
				_, err := qr.Encode(c.Data, qr.Options{Level: qrLevel[c.Level], Mask: qr.Mask0})
				return err
			})
		}
		for i := range rivals {
			r := &rivals[i]
			if r.encodes(c.Symbology) {
				bench(r.name, c, func() error { _, err := r.grid(c); return err })
			}
		}
	}
	return out
}

// sizePrograms: katalog programu w sizeprog i moduł biblioteki.
var sizePrograms = []struct{ library, dir, module string }{
	{ours, "gobarcodego", "github.com/polestorm/gobarcodego"},
	{"boombuler/barcode", "boombuler", "github.com/boombuler/barcode"},
	{"makiuchi-d/gozxing", "gozxing", "github.com/makiuchi-d/gozxing"},
	{"skip2/go-qrcode", "skip2", "github.com/skip2/go-qrcode"},
	{"yeqown/go-qrcode", "yeqown", "github.com/yeqown/go-qrcode/v2"},
	{"rsc.io/qr", "rsc", "rsc.io/qr"},
}

// measureBuild buduje program kodujący QR każdą biblioteką (-trimpath -ldflags "-s -w") i odejmuje rozmiar
// programu bez biblioteki; moduły zależne czyta z go list -deps.
func measureBuild(dir, commit string) ([]rivalBuild, error) {
	build := func(name string) (int64, error) {
		out := filepath.Join(dir, "size-"+name)
		cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", out, "./sizeprog/"+name)
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if b, err := cmd.CombinedOutput(); err != nil {
			return 0, fmt.Errorf("go build %s: %v: %s", name, err, firstLine(b))
		}
		st, err := os.Stat(out)
		if err != nil {
			return 0, err
		}
		return st.Size(), nil
	}
	base, err := build("baseline")
	if err != nil {
		return nil, err
	}
	var res []rivalBuild
	for _, p := range sizePrograms {
		size, err := build(p.dir)
		if err != nil {
			return nil, err
		}
		b := rivalBuild{Library: p.library, ProgramBytes: size, AddedBytes: size - base, OtherModules: []string{}}
		if v, err := exec.Command("go", "list", "-m", "-f", "{{.Version}}", p.module).Output(); err == nil {
			b.Version = strings.TrimSpace(string(v))
		}
		if p.library == ours {
			b.Version = commit
		}
		deps, err := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{.Path}}{{end}}", "./sizeprog/"+p.dir).Output()
		if err != nil {
			return nil, err
		}
		seen := map[string]bool{p.module: true, "github.com/polestorm/gobarcodego/tools/compare": true, "": true}
		for _, m := range strings.Split(string(deps), "\n") {
			if !seen[m] {
				seen[m] = true
				b.OtherModules = append(b.OtherModules, m)
			}
		}
		sort.Strings(b.OtherModules)
		res = append(res, b)
	}
	return res, nil
}

const medal = " 🥇"

// rivalsDoc składa docs/comparison.md.
func rivalsDoc(rep *rivalsReport) string {
	libs := []string{ours}
	for _, r := range rivals {
		libs = append(libs, r.name)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Comparison with other Go barcode libraries\n\n")
	fmt.Fprintf(&b, "Written by `go run . rivals` in `tools/compare` on %s at commit `%s` (%s); do not edit by hand. Method, corpus\n", rep.Date, rep.Commit, rep.Host)
	fmt.Fprintf(&b, "and settings: [methodology.md](methodology.md). Raw result: [measurements/rivals.json](measurements/rivals.json).\n")
	fmt.Fprintf(&b, "🥇 marks the best value in a row.\n\n")
	header := func(first string) {
		fmt.Fprintf(&b, "| %s |", first)
		for _, l := range libs {
			fmt.Fprintf(&b, " %s |", l)
		}
		fmt.Fprintf(&b, "\n|---|")
		for range libs {
			fmt.Fprintf(&b, ":---:|")
		}
		fmt.Fprintln(&b)
	}
	row := func(first string, cells []string) {
		fmt.Fprintf(&b, "| %s |", first)
		for _, c := range cells {
			fmt.Fprintf(&b, " %s |", c)
		}
		fmt.Fprintln(&b)
	}
	read := map[string]rivalRead{}
	for _, r := range rep.Read {
		read[r.Library+"|"+string(r.Symbology)] = r
	}

	fmt.Fprintf(&b, "## Versions\n\n")
	header("")
	var cells []string
	for _, l := range libs {
		for _, x := range rep.Build {
			if x.Library == l {
				cells = append(cells, "`"+x.Version+"`")
			}
		}
	}
	row("Version measured", cells)

	fmt.Fprintf(&b, "\n## Symbols read back\n\n")
	fmt.Fprintf(&b, "Of the corpus samples every library can be given (text without GS1 options; the count is in the first column),\n")
	fmt.Fprintf(&b, "the number for which the library produced a symbol that two independent decoders read back as exactly the input.\n")
	fmt.Fprintf(&b, "A dash means the library does not encode the symbology.\n\n")
	header("Symbology (samples)")
	for _, sym := range rivalSymbologies {
		best := -1
		for _, l := range libs {
			if r, ok := read[l+"|"+string(sym)]; ok && r.Read > best {
				best = r.Read
			}
		}
		cells = cells[:0]
		for _, l := range libs {
			r, ok := read[l+"|"+string(sym)]
			switch {
			case !ok:
				cells = append(cells, "–")
			case r.Read == best:
				cells = append(cells, fmt.Sprintf("%d%s", r.Read, medal))
			default:
				cells = append(cells, fmt.Sprintf("%d", r.Read))
			}
		}
		row(fmt.Sprintf("%s (%d)", symbologyTitle[sym], rep.Scope[string(sym)]), cells)
	}

	fmt.Fprintf(&b, "\n## Why a sample was not read back\n\n")
	fmt.Fprintf(&b, "\"Refused\" is an error that says the data does not fit; \"error\" is any other error or a panic; \"unreadable\" is a\n")
	fmt.Fprintf(&b, "symbol that was produced but that at least one of the two decoders did not read back as the input.\n\n")
	fmt.Fprintf(&b, "| Symbology | Library | Samples | Refused | Error | Unreadable | Example |\n|---|---|---:|---:|---:|---:|---|\n")
	for _, sym := range rivalSymbologies {
		for _, l := range libs {
			r, ok := read[l+"|"+string(sym)]
			if !ok {
				continue
			}
			example := ""
			if len(r.Failures) > 0 {
				f := r.Failures[0]
				example = fmt.Sprintf("sample %d (%s, %d bytes): %s", f.Index, f.Class, f.Length, strings.ReplaceAll(clipText(f.Detail, 110), "|", "\\|"))
			}
			fmt.Fprintf(&b, "| %s | %s | %d | %d | %d | %d | %s |\n", symbologyTitle[sym], l, r.Samples, r.Refused, r.Errors, r.Encoded-r.Read, example)
		}
	}

	fmt.Fprintf(&b, "\n## Symbol size against gobarcodego\n\n")
	fmt.Fprintf(&b, "On the samples both libraries encoded readably: how often the other library's symbol is larger or smaller than\n")
	fmt.Fprintf(&b, "gobarcodego's (QR: version; Data Matrix: number of modules), for the same data and error correction level.\n\n")
	fmt.Fprintf(&b, "| Symbology | Library | Compared | Larger than gobarcodego | Smaller than gobarcodego |\n|---|---|---:|---:|---:|\n")
	for _, sym := range []gen.Symbology{gen.QR, gen.DataMatrix} {
		for _, l := range libs[1:] {
			if r, ok := read[l+"|"+string(sym)]; ok && r.Compared > 0 {
				fmt.Fprintf(&b, "| %s | %s | %d | %d (%.1f%%) | %d (%.1f%%) |\n", symbologyTitle[sym], l, r.Compared,
					r.Larger, 100*float64(r.Larger)/float64(r.Compared), r.Smaller, 100*float64(r.Smaller)/float64(r.Compared))
			}
		}
	}

	fmt.Fprintf(&b, "\n## QR mask patterns\n\n")
	fmt.Fprintf(&b, "The mask pattern read from the QR symbols of each library for the same inputs (the first 400 samples of the common\n")
	fmt.Fprintf(&b, "scope, up to 300 bytes). A QR encoder is expected to try the eight patterns and keep the one with the lowest\n")
	fmt.Fprintf(&b, "penalty score, so that the symbol has no large blank areas or shapes a reader takes for a finder pattern; a\n")
	fmt.Fprintf(&b, "library that always uses one pattern skips that step.\n\n")
	header("")
	cells = cells[:0]
	for _, l := range libs {
		m := rep.QRMasks[l]
		var keys []string
		total := 0
		for k, v := range m {
			if k != "unread" {
				keys = append(keys, k)
			}
			total += v
		}
		sort.Strings(keys)
		if len(keys) == 1 {
			cells = append(cells, fmt.Sprintf("always pattern %s", keys[0]))
		} else {
			cells = append(cells, fmt.Sprintf("%d different", len(keys)))
		}
	}
	row("Mask patterns used", cells)

	fmt.Fprintf(&b, "\n## Time to encode one symbol\n\n")
	fmt.Fprintf(&b, "Median of 7 runs, encoding only (no image). Memory is what one call allocates.\n\n")
	speed := map[string]rivalSpeed{}
	for _, s := range rep.Speed {
		speed[s.Library+"|"+s.Case] = s
	}
	header("")
	for _, c := range speedCases {
		sym := string(c.Symbology)
		bestT, bestM := 0.0, int64(-1)
		for _, l := range libs {
			if s, ok := speed[l+"|"+sym]; ok {
				if bestT == 0 || s.NsPerOp < bestT {
					bestT = s.NsPerOp
				}
				if bestM < 0 || s.BytesPerOp < bestM {
					bestM = s.BytesPerOp
				}
			}
		}
		var times, mem []string
		for _, l := range libs {
			s, ok := speed[l+"|"+sym]
			if !ok {
				times, mem = append(times, "–"), append(mem, "–")
				continue
			}
			t := fmt.Sprintf("%.1f µs", s.NsPerOp/1000)
			if s.NsPerOp == bestT {
				t += medal
			}
			m := fmt.Sprintf("%.1f kB in %d", float64(s.BytesPerOp)/1000, s.AllocsPerOp)
			if s.BytesPerOp == bestM {
				m += medal
			}
			times, mem = append(times, t), append(mem, m)
		}
		row(fmt.Sprintf("%s, %d characters: time", symbologyTitle[c.Symbology], len(c.Data)), times)
		row("memory, allocations", mem)
		if s, ok := speed[ours+"|"+fixedMaskCase]; ok && c.Symbology == gen.QR {
			fixed := []string{fmt.Sprintf("%.1f µs", s.NsPerOp/1000)}
			for range libs[1:] {
				fixed = append(fixed, "")
			}
			row("QR Code with the mask fixed by the caller (`qr.Options.Mask`), no mask selection: time", fixed)
		}
	}

	fmt.Fprintf(&b, "\n## Size and dependencies\n\n")
	fmt.Fprintf(&b, "A program that encodes one QR Code with the library, minus the same program without it\n(`go build -trimpath -ldflags=\"-s -w\"`, cgo off); modules outside the standard library that the program pulls in.\n\n")
	header("")
	bestSize, bestMods := int64(-1), -1
	for _, x := range rep.Build {
		if bestSize < 0 || x.AddedBytes < bestSize {
			bestSize = x.AddedBytes
		}
		if bestMods < 0 || len(x.OtherModules) < bestMods {
			bestMods = len(x.OtherModules)
		}
	}
	var sizes, mods []string
	for _, l := range libs {
		for _, x := range rep.Build {
			if x.Library != l {
				continue
			}
			s := fmt.Sprintf("%d kB", (x.AddedBytes+500)/1000)
			if x.AddedBytes == bestSize {
				s += medal
			}
			m := fmt.Sprintf("%d", len(x.OtherModules))
			if len(x.OtherModules) == bestMods {
				m += medal
			}
			sizes, mods = append(sizes, s), append(mods, m)
		}
	}
	row("Added to a program (QR only)", sizes)
	row("Other modules required", mods)
	return b.String()
}

var symbologyTitle = map[gen.Symbology]string{
	gen.QR: "QR Code", gen.DataMatrix: "Data Matrix", gen.PDF417: "PDF417", gen.Code128: "Code 128",
	gen.EAN13: "EAN-13", gen.EAN8: "EAN-8", gen.UPCA: "UPC-A", gen.ITF14: "ITF-14",
}

func clipText(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}
