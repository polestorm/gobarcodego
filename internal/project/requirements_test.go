package project

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// prefixRow to wiersz tabeli prefiksów w requirements/README.md, np. "| `QR` | `qr.md` | ...".
var prefixRow = regexp.MustCompile("^\\| `([A-Z0-9]{2,5})` \\| `([a-z0-9]+\\.md)` \\|")

// checkRequirements sprawdza pokrycie wymagań w obie strony (kryterium K4). readme to treść requirements/README.md
// z tabelą prefiksów, docs to pliki wymagań (nazwa → treść), sources to pliki z odwołaniami „REQ:” (testy i wektory).
// Wymaganie definiuje wiersz tabeli zaczynający się od "| PREFIKS-nnn |" w pliku przypisanym do prefiksu.
func checkRequirements(readme string, docs, sources map[string]string) (problems []string, defined, used map[string]bool) {
	bad := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	fileOf := map[string]string{}
	var prefixes []string
	for _, line := range strings.Split(readme, "\n") {
		if m := prefixRow.FindStringSubmatch(line); m != nil {
			prefixes = append(prefixes, m[1])
			fileOf[m[1]] = m[2]
		}
	}
	defined, used = map[string]bool{}, map[string]bool{}
	if len(prefixes) == 0 {
		bad("no prefixes in requirements/README.md")
		return
	}
	ref := regexp.MustCompile(`\b(` + strings.Join(prefixes, "|") + `)-\d{3}\b`)
	row := regexp.MustCompile(`^\| ((` + strings.Join(prefixes, "|") + `)-\d{3}) \|`)
	for _, name := range sortedKeys(docs) {
		for _, line := range strings.Split(docs[name], "\n") {
			m := row.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			id, prefix := m[1], m[2]
			if defined[id] {
				bad("requirement %s is defined twice", id)
			}
			defined[id] = true
			if fileOf[prefix] != name {
				bad("requirement %s is defined in %s, prefix %s belongs to %s", id, name, prefix, fileOf[prefix])
			}
		}
	}
	for _, name := range sortedKeys(sources) {
		for _, line := range strings.Split(sources[name], "\n") {
			if !strings.Contains(line, "REQ:") {
				continue
			}
			ids := ref.FindAllString(line, -1)
			if len(ids) == 0 {
				bad("%s: a REQ: line names no requirement: %s", name, strings.TrimSpace(line))
			}
			for _, id := range ids {
				used[id] = true
				if !defined[id] {
					bad("%s refers to unknown requirement %s", name, id)
				}
			}
		}
	}
	for _, id := range sortedKeys(defined) {
		if !used[id] {
			bad("requirement %s has no test", id)
		}
	}
	return
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// TestRequirementsCovered mierzy kryterium K4: każde wymaganie z requirements/ ma test albo wektor, a każde
// odwołanie „REQ:” wskazuje istniejące wymaganie. Odwołań szuka w plikach *_test.go całego repozytorium (także
// w modułach narzędzi) i w testdata/vectors.
func TestRequirementsCovered(t *testing.T) {
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	docs := map[string]string{}
	paths, _ := filepath.Glob("requirements/*.md")
	for _, p := range paths {
		if filepath.Base(p) != "README.md" {
			docs[filepath.Base(p)] = read(p)
		}
	}
	sources := map[string]string{}
	skip := map[string]bool{".git": true, "out": true, "ref": true, "testdata/fetched": true, "tools/compare/.venv": true}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skip[filepath.ToSlash(path)] {
				return filepath.SkipDir
			}
			return nil
		}
		inVectors := strings.HasPrefix(filepath.ToSlash(path), "testdata/vectors/")
		// Ten plik zawiera przykładowe odwołania w teście samego sprawdzianu, więc nie jest źródłem.
		if (strings.HasSuffix(path, "_test.go") && filepath.ToSlash(path) != "internal/project/requirements_test.go") || inVectors {
			sources[filepath.ToSlash(path)] = read(path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	problems, defined, used := checkRequirements(read("requirements/README.md"), docs, sources)
	for _, p := range problems {
		t.Error(p)
	}
	t.Logf("%d requirement(s) in %d file(s), %d referenced from %d source file(s)", len(defined), len(docs), len(used), len(sources))
}

func TestCheckRequirements(t *testing.T) {
	readme := "| Prefiks | Plik | Zakres |\n|---|---|---|\n| `QR` | `qr.md` | QR |\n| `OUT` | `output.md` | zapis |\n"
	docs := map[string]string{
		"qr.md":     "| Id | Wymaganie |\n|---|---|\n| QR-001 | pierwsze |\n| QR-002 | drugie, zob. QR-001 |\n",
		"output.md": "| OUT-001 | zapis |\n",
	}
	sources := map[string]string{
		"qr/qr_test.go":      "// REQ: QR-001, QR-002\n",
		"render/out_test.go": "// REQ: OUT-001\n",
	}
	if problems, defined, used := checkRequirements(readme, docs, sources); len(problems) != 0 || len(defined) != 3 || len(used) != 3 {
		t.Errorf("clean set: problems %q, %d defined, %d used", problems, len(defined), len(used))
	}
	with := func(m map[string]string, name, text string) map[string]string {
		out := map[string]string{name: text}
		for k, v := range m {
			if k != name {
				out[k] = v
			}
		}
		return out
	}
	for name, tc := range map[string]struct {
		readme        string
		docs, sources map[string]string
		want          string
	}{
		"uncovered":      {readme, docs, with(sources, "render/out_test.go", ""), "requirement OUT-001 has no test"},
		"unknown":        {readme, docs, with(sources, "x_test.go", "// REQ: QR-009\n"), "x_test.go refers to unknown requirement QR-009"},
		"duplicate":      {readme, with(docs, "output.md", "| OUT-001 | a |\n| OUT-001 | b |\n"), sources, "requirement OUT-001 is defined twice"},
		"wrong file":     {readme, with(docs, "output.md", "| OUT-001 | a |\n| QR-003 | b |\n"), with(sources, "x_test.go", "// REQ: QR-003\n"), "QR-003 is defined in output.md, prefix QR belongs to qr.md"},
		"empty REQ":      {readme, docs, with(sources, "x_test.go", "// REQ: see above\n"), "a REQ: line names no requirement"},
		"no prefixes":    {"# Wymagania\n", docs, sources, "no prefixes"},
		"mention only":   {readme, docs, with(sources, "render/out_test.go", "// OUT-001 without the marker\n"), "requirement OUT-001 has no test"},
		"unknown prefix": {readme, with(docs, "gs1.md", "| GS1-001 | a |\n"), with(sources, "x_test.go", "// REQ: GS1-001\n"), "a REQ: line names no requirement"},
	} {
		problems, _, _ := checkRequirements(tc.readme, tc.docs, tc.sources)
		if !strings.Contains(strings.Join(problems, "\n"), tc.want) {
			t.Errorf("%s: problems %q, want one containing %q", name, problems, tc.want)
		}
	}
}
