package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// A manager action added or removed must also be reviewed in the audit.
func TestParityInventory(t *testing.T) {
	src, e := os.ReadFile("../../../shared/lib/manager-common.sh")
	if e != nil {
		t.Fatal(e)
	}
	doc, e := os.ReadFile("../../../docs/hub-paridade.md")
	if os.IsNotExist(e) {
		t.Skip("documentation not included in slim source")
	}
	if e != nil {
		t.Fatal(e)
	}
	_, dispatch, ok := strings.Cut(string(src), "manager_dispatch() {")
	if !ok {
		t.Fatal("missing dispatcher")
	}
	dispatch, _, _ = strings.Cut(dispatch, "\n}")
	commands := regexp.MustCompile(`(?m)^\s*([a-z][a-z-]*)\)\s`).FindAllStringSubmatch(dispatch, -1)
	rows := regexp.MustCompile(`(?m)^\| ([a-z][a-z-]*) \|`).FindAllStringSubmatch(string(doc), -1)
	if len(commands) == 0 || len(commands) != len(rows) {
		t.Fatal(len(commands), len(rows))
	}
	for _, cmd := range commands {
		if strings.Count(string(doc), "\n| "+cmd[1]+" |") != 1 {
			t.Fatal(cmd[1])
		}
	}
}
