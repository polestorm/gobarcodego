package main

import (
	"bytes"
	"os"
	"testing"
)

// TestGeneratedTableIsCurrent: internal/pdf417tab/table_gen.go jest dokładnie tym, co generator wytwarza
// z patterns.txt, a sam plik przechodzi kontrole budowy wzorców.
// REQ: PDF-001
func TestGeneratedTableIsCurrent(t *testing.T) {
	want, err := generate(patterns)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../pdf417tab/table_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("internal/pdf417tab/table_gen.go is out of date: run go run ./internal/pdf417table")
	}
}

func TestParseRejectsMalformedTables(t *testing.T) {
	for _, text := range []string{"0 0 31111136\n", "0 0 3111113\n", "3 0 31111136\n", "0 929 31111136\n", "0 0 71111114\n", "0 0 31111135\n"} {
		if _, err := parse([]byte(text)); err == nil {
			t.Errorf("%q: accepted", text)
		}
	}
}
