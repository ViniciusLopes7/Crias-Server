//go:build !hub_native

package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestHostPlan(t *testing.T) {
	for version, want := range map[string]int{"1.16.5": 8, "1.17": 16, "1.18": 17, "1.20.1": 17, "1.20.4": 17, "1.20.5": 21, "1.21": 21, "26.3": 25} {
		p, e := dependencies([]string{"-game", "minecraft", "-version", version, "-monitor", "-ssh", "-tailscale"})
		if e != nil || p.Java != want || !slices.Contains(p.Packages, "logrotate") || !slices.Contains(p.Packages, "tailscale") {
			t.Fatal(version, p, e)
		}
	}
	for _, args := range [][]string{{}, {"-game", "minecraft", "-version", "latest"}, {"-game", "minecraft", "-version", "1.20", "-tmodloader"}, {"-game", "terraria", "-version", "26.3"}} {
		if _, e := dependencies(args); e == nil {
			t.Fatal(args)
		}
	}
	p, e := dependencies([]string{"-game", "terraria", "-tmodloader"})
	if e != nil || p.Java != 0 || !slices.Contains(p.Packages, "icu") || p.Missing != nil {
		t.Fatal(p, e)
	}
	p.inventory("curl\njq\n")
	if slices.Contains(p.Missing, "curl") || len(p.Missing) != len(p.Packages)-2 {
		t.Fatal(p)
	}
}

func testZIP(t *testing.T, extra, contents string, mode os.FileMode) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	names := slices.Clone(requiredScripts)
	if extra != "config.env" && extra != "missing" {
		names = append(names, "config.env")
	}
	for _, name := range append(names, extra) {
		h := &zip.FileHeader{Name: name}
		data := "exit 42\n"
		if name == extra && name != "install.sh" {
			h.SetMode(mode)
			data = contents
		}
		f, e := w.CreateHeader(h)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write([]byte(data)); e != nil {
			t.Fatal(e)
		}
	}
	if e := w.Close(); e != nil {
		t.Fatal(e)
	}
	return buf.Bytes()
}

func TestAdminStage(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "input.zip")
	output := filepath.Join(root, "out")
	raw := testZIP(t, "config.env", "GAME=test", 0600)
	if e := os.WriteFile(file, raw, 0600); e != nil {
		t.Fatal(e)
	}
	runStage := func(id string) error { return adminStage([]string{"-file", file, "-sha256", id, "-output", output}) }
	if runStage(sum(nil)) == nil {
		t.Fatal("checksum")
	}
	if e := runStage(sum(raw)); e != nil {
		t.Fatal(e)
	}
	if runStage(sum(raw)) == nil {
		t.Fatal("overwritten")
	}
	entries, e := os.ReadDir(output)
	if e != nil || len(entries) != 1 {
		t.Fatal(entries, e)
	}
	for _, name := range []string{"../bad", "/absolute", "a\\b", "install.sh", "bad.sh", "missing", "config.env"} {
		mode := os.FileMode(0600)
		if name == "config.env" {
			mode |= os.ModeSymlink
		}
		if e := unpackAdmin(testZIP(t, name, "if then", mode), t.TempDir()); e == nil {
			t.Fatal(name)
		}
	}
}

func TestArchExitCodes(t *testing.T) {
	for code := 1; code <= 3; code++ {
		if emptyResult("/usr/bin/checkupdates", code) != (code == 2) || emptyResult("/usr/bin/pacman", code) != (code == 1) {
			t.Fatal(code)
		}
	}
}
