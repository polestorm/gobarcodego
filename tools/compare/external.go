package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// program to program odniesienia uruchamiany jako czarna skrzynka (docs/provenance.md): znamy tylko jego wiersz
// poleceń i wynik.
type program struct {
	name    string   // nazwa pliku wykonywalnego
	role    string   // do czego służy w pomiarze
	version []string // argumenty, które wypisują wersję
	// optional: brak programu nie przerywa pomiarów, które go nie używają
	optional bool
}

// pdf417Python to interpreter środowiska wirtualnego z pakietem pdf417decoder (docs/methodology.md), względem
// katalogu tools/compare; pdf417Script to nasz skrypt, który woła pakiet.
const (
	pdf417Python = ".venv/bin/python"
	pdf417Script = "pdf417decode.py"
)

var programs = []program{
	{"ZXingReader", "dekoder zxing-cpp (wszystkie symboliki); odczyt wersji i rozmiaru symbolu", []string{"-version"}, false},
	{"ZXingWriter", "koder odniesienia zxing-cpp", []string{"-version"}, false},
	{"zbarimg", "dekoder zbar (QR i symboliki 1D)", []string{"--version"}, false},
	{"dmtxread", "dekoder libdmtx (Data Matrix)", []string{"--version"}, false},
	{"dmtxwrite", "koder odniesienia libdmtx (Data Matrix)", []string{"--version"}, false},
	{"qrencode", "koder odniesienia libqrencode (QR)", []string{"--version"}, false},
	{pdf417Python, "dekoder pdf417decoder (PDF417), pakiet Pythona w środowisku wirtualnym", []string{"-I", pdf417Script, "-version"}, true},
}

// versions zwraca wersję każdego programu odniesienia (pierwsze wiersze jego wyjścia) albo błąd z listą brakujących.
func versions() (map[string]string, error) {
	out := map[string]string{}
	var missing []string
	for _, p := range programs {
		if _, err := exec.LookPath(p.name); err != nil {
			if !p.optional {
				missing = append(missing, p.name)
			}
			continue
		}
		b, _ := exec.Command(p.name, p.version...).CombinedOutput()
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		if len(lines) > 2 {
			lines = lines[:2]
		}
		out[p.name] = strings.Join(lines, "; ")
	}
	if len(missing) > 0 {
		return out, fmt.Errorf("missing reference programs: %s (macOS: brew install zxing-cpp zbar dmtx-utils qrencode)", strings.Join(missing, ", "))
	}
	return out, nil
}

// run uruchamia program z ograniczeniem czasu i zwraca osobno stdout i stderr.
func run(timeout time.Duration, stdin []byte, name string, args ...string) (stdout, stderr []byte, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	err = cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		err = fmt.Errorf("%s: timeout after %s", name, timeout)
	}
	return o.Bytes(), e.Bytes(), err
}
