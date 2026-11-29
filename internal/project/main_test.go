package project

import (
	"fmt"
	"os"
	"testing"
)

// Testy czytają requirements/, testdata/ i źródła wszystkich pakietów ścieżkami względem katalogu głównego
// repozytorium.
func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
