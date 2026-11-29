package project

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/polestorm/gobarcodego/internal/gen"
)

// TestCorpusFiles: pliki testdata/corpus to pierwsze 50 próbek każdej symboliki dla ziarna 1, w tym samym
// zapisie, który wypisuje `go run . gen` w tools/compare. Test pilnuje, że generator się nie zmienił (pomiary
// podają tylko ziarno i liczbę próbek) i że plików nie poprawiono ręcznie.
func TestCorpusFiles(t *testing.T) {
	const seed, count = 1, 50
	for _, sym := range gen.Symbologies {
		var want bytes.Buffer
		enc := json.NewEncoder(&want)
		for _, s := range gen.Samples(sym, seed, count) {
			if err := enc.Encode(s); err != nil {
				t.Fatal(err)
			}
		}
		path := filepath.Join("testdata", "corpus", string(sym)+".jsonl")
		got, err := os.ReadFile(path)
		if err != nil {
			t.Error(err)
			continue
		}
		if !bytes.Equal(got, want.Bytes()) {
			t.Errorf("%s differs from samples 0–%d of the generator with seed %d", path, count-1, seed)
		}
	}
}
