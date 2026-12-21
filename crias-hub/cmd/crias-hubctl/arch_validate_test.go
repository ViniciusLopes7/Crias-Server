package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSmokeArchive(t *testing.T) {
	if e := archiveSmoke(t.Context()); e != nil {
		t.Fatal(e)
	}
}
func TestTraditionalGuard(t *testing.T) {
	for _, game := range []string{"minecraft", "terraria"} {
		target, e := traditionalTarget(game, 2048)
		if e != nil || target.Unit != game+".service" || target.MemoryBytes != 2147483648 || target.User != game || target.Directory != "/opt/"+game+"-server" {
			t.Fatal(target, e)
		}
		if e = traditional([]string{"-game", game, "-action", "stop", "-confirm", "unrelated.service"}); e == nil || !strings.Contains(e.Error(), "confirme") {
			t.Fatal(e)
		}
	}
	if _, e := traditionalTarget("sshd", 1024); e == nil {
		t.Fatal("outside game scope")
	}
}
func TestTimerPreview(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "preview")
	args := []string{"-output", dst, "-keep", "2", "-minutes", "13"}
	if e := terrariaTimers(args); e != nil {
		t.Fatal(e)
	}
	if e := terrariaTimers(args); e == nil {
		t.Fatal("overwrote preview")
	}
	for kind, want := range map[string]string{"service": "-keep 2", "timer": "OnUnitInactiveSec=13min"} {
		b, e := os.ReadFile(filepath.Join(dst, "crias-terraria-backup."+kind))
		if e != nil || !strings.Contains(string(b), want) {
			t.Fatal(e)
		}
	}
}
func TestPanelCancel(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "server.properties")
	if e := os.WriteFile(name, []byte("difficulty=hard\n"), 0600); e != nil {
		t.Fatal(e)
	}
	keys := []string{"", "difficulty", "easy", "cancel"}
	if e := panelAction("minecraft", dir, "4", func(string) string { v := keys[0]; keys = keys[1:]; return v }); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(name)
	if e != nil || string(b) != "difficulty=hard\n" {
		t.Fatal(e)
	}
}
