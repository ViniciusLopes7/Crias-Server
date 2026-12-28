package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHubDiscoveryParity(t *testing.T) {
	seen := map[string]int{}
	for _, g := range groups {
		for _, name := range strings.Fields(g.commands) {
			if _, ok := findAction(name); !ok {
				t.Errorf("missing %s", name)
			}
			seen[name]++
		}
	}
	names := suggestions(t.TempDir(), nil)
	for _, a := range actions {
		if seen[a.name] != 1 || !slices.Contains(names, a.name) {
			t.Error(a.name)
		}
	}
	if len(slices.Compact(names)) != len(names) {
		t.Fatal("duplicate completion")
	}
}
func TestCompletionDoesNotOpenCatalog(t *testing.T) {
	area := filepath.Join(t.TempDir(), "instances")
	if len(suggestions(area, []string{"start"})) != 0 {
		t.Fatal("empty catalog")
	}
	if _, e := os.Stat(area); !os.IsNotExist(e) {
		t.Fatal("side effect")
	}
	if e := os.Mkdir(area, 0700); e != nil {
		t.Fatal(e)
	}
	raw := []byte(`{"instances":{"zulu":{},"$(echo bad)":{},"alpha":{},"-flag":{}}}`)
	if e := os.WriteFile(filepath.Join(area, "registry.json"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"switch", "start", "backup", "status", "logs", "doctor"} {
		if got := suggestions(area, []string{name}); !slices.Equal(got, []string{"alpha", "zulu"}) {
			t.Fatal(name, got)
		}
	}
	if got := suggestions(area, []string{"logs", "alpha"}); !slices.Contains(got, "follow") {
		t.Fatal(got)
	}
	if _, e := os.Stat(filepath.Join(area, ".lock")); !os.IsNotExist(e) {
		t.Fatal("locked catalog")
	}
}
func TestHubShellLifecycle(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ZDOTDIR", "")
	t.Setenv("SHELL", "/bin/zsh")
	t.Setenv("PATH", "/nonexistent")
	root := filepath.Join(home, "game ' $()")
	before := "# minha configuração sem quebra final"
	for _, rc := range []string{".bashrc", ".zshrc"} {
		if err := os.WriteFile(filepath.Join(home, rc), []byte(before), 0640); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := registerHub(root, false); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(home, ".local/bin/hub")
	if dst, err := os.Readlink(link); err != nil || dst != filepath.Join(root, "native/bin", controller) {
		t.Fatal(dst, err)
	}
	if err := registerHub(home, false); err == nil {
		t.Fatal("collision")
	}
	for _, rc := range []string{".bashrc", ".zshrc"} {
		data, _ := os.ReadFile(filepath.Join(home, rc))
		if !strings.HasPrefix(string(data), before) || strings.Count(string(data), ">>> Crias Hub") != 1 || strings.Contains(string(data), root) {
			t.Fatal(rc)
		}
	}
	if err := registerHub(root, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatal("link left")
	}
	for _, rc := range []string{".bashrc", ".zshrc"} {
		data, _ := os.ReadFile(filepath.Join(home, rc))
		if string(data) != before {
			t.Fatal(rc)
		}
	}
}
func TestHubPreservesForeignShellFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ZDOTDIR", "")
	t.Setenv("SHELL", "/bin/bash")
	t.Setenv("PATH", home)
	foreign := filepath.Join(home, "hub")
	if err := os.WriteFile(foreign, []byte("existing"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := registerHub(home, false); err == nil {
		t.Fatal("overrode hub")
	}
	rc := filepath.Join(home, ".bashrc")
	if err := os.Symlink(foreign, rc); err != nil {
		t.Fatal(err)
	}
	if err := editStartup(rc, bashBinding, false); err == nil {
		t.Fatal("followed symlink")
	}
	if err := editStartup(rc, bashBinding, true); err == nil {
		t.Fatal("followed symlink")
	}
	data, _ := os.ReadFile(foreign)
	if string(data) != "existing" {
		t.Fatal(string(data))
	}
}
func TestHubRejectsInvalidActions(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{{"start"}, {"restore", "abc"}, {"service"}, {"switch", "../x"}, {"list", "junk"}, {"shell", "x"}, {"update", "zip"}, {"logs", "-x"}, {"backup", "abc", "xyz"}} {
		if err := unified(root, args); err == nil {
			t.Fatal(args)
		}
	}
}
