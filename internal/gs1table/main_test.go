package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

// TestGeneratedTableIsCurrent: słownik w repozytorium ma przypiętą sumę kontrolną, a gs1/table_gen.go jest
// dokładnie tym, co wytwarza z niego generator.
func TestGeneratedTableIsCurrent(t *testing.T) {
	sum := sha256.Sum256(dictionary)
	if got := hex.EncodeToString(sum[:]); got != dictionarySHA256 {
		t.Fatalf("dictionary checksum %s, want %s", got, dictionarySHA256)
	}
	want, err := generate(dictionary)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../gs1/table_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("gs1/table_gen.go is out of date: run go run ./internal/gs1table")
	}
}

func TestParseRejectsMalformedLines(t *testing.T) {
	for _, line := range []string{"1 N2", "12345 N2", "10-09 N2", "10 Q2", "10 N", "10 N..0", "10 X..3 N2", "10 [N2] N2", "10", "11 N2\n10 N2"} {
		if _, err := parse([]byte(line)); err == nil {
			t.Errorf("%q: accepted", line)
		}
	}
	e, err := parse([]byte("253  ?  N13,csum,gcppos1 [X..17]  dlpkey  # GDTI\n3100-3105 *? N6 req=01 # NET WEIGHT (kg)"))
	if err != nil || len(e) != 2 || !e[0].fnc1 || e[1].fnc1 || e[1].hi != "3105" || len(e[0].parts) != 2 || !e[0].parts[0].csum || !e[0].parts[1].optional || e[0].title != "GDTI" {
		t.Errorf("parsed %+v, %v", e, err)
	}
}
