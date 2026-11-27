// Command evidence składa pakiet dowodów gobarcodego (kryterium K9, ADR 0001): wynik ostatniego przebiegu
// testów, macierz śledzenia wymaganie → testy → wynik, sumy kontrolne danych testowych i surowych wyników
// pomiarów oraz wskazanie, gdzie leżą dowody kryteriów K1–K9.
//
//	go -C tools/evidence run . -root ../..     # pakiet w out/evidence/<data>-<commit>/
//
// Osobny moduł bez zależności: uruchamia go test i git. Nie sięga do sieci, nie uruchamia programów odniesienia
// ani fuzzingu; pomiary K1, K2, K5 i K8 wskazuje w docs/testing.md i docs/measurements.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

type requirement struct {
	id, text, file string
	tests          []string // "pakiet.Test"
}

var (
	reqRow  = regexp.MustCompile(`^\| ([A-Z0-9]{2,5}-\d{3}) \| (.*?) \| [^|]*\|$`)
	reqRef  = regexp.MustCompile(`\b[A-Z0-9]{2,5}-\d{3}\b`)
	funcDef = regexp.MustCompile(`^func (\w+)\(`)
)

func fail(err error) {
	fmt.Fprintln(os.Stderr, "evidence:", err)
	os.Exit(1)
}

func git(root string, args ...string) string {
	out, _ := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	return strings.TrimSpace(string(out))
}

// readRequirements czyta wiersze tabel z requirements/*.md.
func readRequirements(root string) (map[string]*requirement, error) {
	files, err := filepath.Glob(filepath.Join(root, "requirements", "*.md"))
	if err != nil {
		return nil, err
	}
	reqs := map[string]*requirement{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(string(b), "\n") {
			if m := reqRow.FindStringSubmatch(line); m != nil {
				reqs[m[1]] = &requirement{id: m[1], text: m[2], file: filepath.Base(f)}
			}
		}
	}
	return reqs, nil
}

// linkTests przypisuje wymaganiom testy: wiersz „REQ:” dotyczy najbliższej funkcji poniżej. Funkcja pomocnicza
// fuzzingu (nie Test, Fuzz ani Example) liczy się jako FuzzEncode, bo tylko przez niego jest wywoływana.
func linkTests(root string, reqs map[string]*requirement) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "out" || d.Name() == "tools") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		if rel == "." {
			rel = rootPackage
		}
		var pending []string
		for sc := bufio.NewScanner(f); sc.Scan(); {
			line := sc.Text()
			if strings.Contains(line, "REQ:") {
				pending = append(pending, reqRef.FindAllString(line, -1)...)
				continue
			}
			m := funcDef.FindStringSubmatch(line)
			if m == nil || len(pending) == 0 {
				continue
			}
			name := m[1]
			if !strings.HasPrefix(name, "Test") && !strings.HasPrefix(name, "Fuzz") && !strings.HasPrefix(name, "Example") {
				name = "FuzzEncode"
			}
			for _, id := range pending {
				test := filepath.ToSlash(rel) + "." + name
				if r := reqs[id]; r != nil && !contains(r.tests, test) {
					r.tests = append(r.tests, test)
				}
			}
			pending = nil
		}
		return nil
	})
}

// rootPackage to nazwa pakietu głównego w macierzy.
const rootPackage = "gobarcodego"

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

type event struct {
	Action, Package, Test string
	Elapsed               float64
}

// runTests uruchamia go test -json i zwraca surowe wyjście oraz wynik każdego testu ("pakiet.Test" → pass/fail/skip).
func runTests(root, module string) ([]byte, map[string]string, error) {
	cmd := exec.Command("go", "test", "-json", "-count=1", "./...")
	cmd.Dir = root
	raw, err := cmd.Output()
	if len(raw) == 0 {
		return nil, nil, fmt.Errorf("go test produced no output: %v", err)
	}
	results := map[string]string{}
	for _, line := range bytes.Split(raw, []byte("\n")) {
		var e event
		if json.Unmarshal(line, &e) != nil || e.Test == "" || strings.Contains(e.Test, "/") {
			continue
		}
		if e.Action == "pass" || e.Action == "fail" || e.Action == "skip" {
			pkg := strings.TrimPrefix(strings.TrimPrefix(e.Package, module), "/")
			if pkg == "" {
				pkg = rootPackage
			}
			results[pkg+"."+e.Test] = e.Action
		}
	}
	return raw, results, nil
}

func checksums(root string, dirs ...string) ([]string, error) {
	var out []string
	for _, dir := range dirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if os.IsNotExist(err) {
					return filepath.SkipAll
				}
				return err
			}
			if d.IsDir() {
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(b)
			rel, _ := filepath.Rel(root, path)
			out = append(out, hex.EncodeToString(sum[:])+"  "+filepath.ToSlash(rel))
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// criteria: gdzie leży dowód każdego kryterium. Liczby są w docs/testing.md; pakiet ich nie powtarza, żeby
// nie powstało drugie źródło.
const criteria = `| # | Kryterium | Dowód |
|---|---|---|
| K1 | odczyt przez dwa niezależne dekodery | docs/testing.md (tabela pomiarów), surowe wyniki w docs/measurements |
| K2 | sprawność wobec koderów odniesienia | docs/testing.md, docs/measurements, docs/differences.md |
| K3 | wektory publiczne | TestVectors (testdata/vectors), TestMatrixVectors w tools/compare |
| K4 | każde wymaganie ma test | TestRequirementsCovered i traceability.md w tym pakiecie |
| K5 | fuzzing co najmniej 24 h | docs/testing.md (host, sprzęt, czas), dziennik kampanii |
| K6 | umowa SVG i powtarzalność | TestSVGContract, TestDeterministic w wyniku przebiegu |
| K7 | wydajność | BenchmarkEncode, docs/testing.md |
| K8 | odbiorca: PDF przez gopdfgo, wydruk i skan | docs/testing.md, docs/print-test |
| K9 | pakiet dowodów | ten katalog |
`

func main() {
	rootFlag := flag.String("root", ".", "gobarcodego repository root")
	outFlag := flag.String("out", "", "directory for packages (default <root>/out/evidence)")
	flag.Parse()
	root, err := filepath.Abs(*rootFlag)
	if err != nil {
		fail(err)
	}
	commit := git(root, "rev-parse", "--short", "HEAD")
	dirty := git(root, "status", "--porcelain") != ""
	module := "github.com/polestorm/gobarcodego"

	reqs, err := readRequirements(root)
	if err != nil {
		fail(err)
	}
	if err := linkTests(root, reqs); err != nil {
		fail(err)
	}
	raw, results, err := runTests(root, module)
	if err != nil {
		fail(err)
	}

	name := time.Now().Format("2006-01-02") + "-" + commit
	if dirty {
		name += "-dirty"
	}
	base := *outFlag
	if base == "" {
		base = filepath.Join(root, "out", "evidence")
	}
	dir := filepath.Join(base, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(err)
	}

	ids := make([]string, 0, len(reqs))
	for id := range reqs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var t strings.Builder
	t.WriteString("# Macierz śledzenia: wymaganie → testy → wynik\n\n| Wymaganie | Treść | Testy | Wynik |\n|---|---|---|---|\n")
	passed, failed, untested := 0, 0, 0
	for _, id := range ids {
		r := reqs[id]
		sort.Strings(r.tests)
		verdict := "pass"
		if len(r.tests) == 0 {
			verdict = "BRAK TESTU"
			untested++
		}
		for _, test := range r.tests {
			if results[test] != "pass" {
				verdict = "FAIL (" + test + ": " + results[test] + ")"
			}
		}
		switch {
		case verdict == "pass":
			passed++
		case len(r.tests) > 0:
			failed++
		}
		fmt.Fprintf(&t, "| %s | %s | %s | %s |\n", id, r.text, strings.Join(r.tests, "<br>"), verdict)
	}
	total, testsFailed := 0, 0
	for _, res := range results {
		total++
		if res == "fail" {
			testsFailed++
		}
	}
	sums, err := checksums(root, "testdata", "docs/measurements", "internal/gs1table")
	if err != nil {
		fail(err)
	}
	var s strings.Builder
	fmt.Fprintf(&s, "# Pakiet dowodów gobarcodego\n\n- data: %s\n- commit: %s", time.Now().Format("2006-01-02 15:04"), commit)
	if dirty {
		s.WriteString(" (drzewo robocze ze zmianami)")
	}
	fmt.Fprintf(&s, "\n- środowisko: %s/%s, %s\n- testy: %d, nieudane: %d\n- wymagania: %d, z testami, które przeszły: %d, z nieudanym testem: %d, bez testu: %d\n\n",
		runtime.GOOS, runtime.GOARCH, runtime.Version(), total, testsFailed, len(ids), passed, failed, untested)
	s.WriteString("Pliki: `traceability.md` (macierz śledzenia), `go-test.json` (surowy wynik `go test -json ./...`), `checksums.txt` " +
		"(SHA-256 danych testowych, surowych wyników pomiarów i słownika GS1).\n\n## Kryteria gotowości (ADR 0001)\n\n" + criteria)
	files := map[string][]byte{
		"README.md": []byte(s.String()), "traceability.md": []byte(t.String()), "go-test.json": raw,
		"checksums.txt": []byte(strings.Join(sums, "\n") + "\n"),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil {
			fail(err)
		}
	}
	fmt.Printf("%s: %d tests (%d failed), %d requirements (%d pass, %d fail, %d untested)\n", dir, total, testsFailed, len(ids), passed, failed, untested)
	if testsFailed > 0 || failed > 0 || untested > 0 {
		os.Exit(1)
	}
}
