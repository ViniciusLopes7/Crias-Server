package main

import (
	"golang.org/x/term"
	"os"
	"strings"
	"testing"
)

func TestEmptyCatalogGuidance(t *testing.T) {
	if os.Geteuid() == 0 || term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		t.Skip("non-interactive test")
	}
	for _, args := range [][]string{{"session", "auto"}, {"live", "auto"}, {"host"}} {
		e := manage(append([]string{t.TempDir() + "/instances"}, args...))
		if e == nil || !strings.Contains(e.Error(), "hub install") {
			t.Fatal(args, e)
		}
	}
}
