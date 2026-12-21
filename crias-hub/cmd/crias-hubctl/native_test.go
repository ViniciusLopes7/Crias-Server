package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeRejectsInvalidPackage(t *testing.T) {
	for _, names := range [][]string{{"bin/" + binary}, {"bin/" + controller, "bin/" + controller}, {"bin/" + controller, "../" + binary}, {"bin/" + binary, "bin/" + controller, "install.sh"}, {"bin/" + binary, "bin/" + controller}} {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		for _, name := range names {
			w, e := z.Create(name)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = w.Write([]byte("foreign")); e != nil {
				t.Fatal(e)
			}
		}
		if e := z.Close(); e != nil {
			t.Fatal(e)
		}
		dir := t.TempDir()
		file := filepath.Join(dir, "package.zip")
		if e := os.WriteFile(file, buf.Bytes(), 0600); e != nil {
			t.Fatal(e)
		}
		args := []string{"-root", dir, "-file", file, "-sha256", sum(buf.Bytes())}
		if nativeCommand("native-install", args) == nil {
			t.Fatal(names)
		}
		if _, e := os.Lstat(filepath.Join(dir, "native")); !os.IsNotExist(e) {
			t.Fatal("activated invalid package")
		}
		args[len(args)-1] = strings.Repeat("0", 64)
		if e := nativeCommand("native-install", args); e == nil || !strings.Contains(e.Error(), "SHA-256") {
			t.Fatal(e)
		}
	}
}

func TestNativeLifecycle(t *testing.T) {
	a, b := os.Getenv("HUB_NATIVE_OLD"), os.Getenv("HUB_NATIVE_NEW")
	if a == "" || b == "" {
		t.Skip("requires two native archives")
	}
	t.Setenv("PATH", "/nonexistent")
	root := t.TempDir()
	apply := func(action, path string) error {
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return nativeCommand(action, []string{"-root", root, "-file", path, "-sha256", sum(raw)})
	}
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	cur := filepath.Join(root, "native")
	check := func(path string) {
		t.Helper()
		ok(nativeCommand("native-status", []string{"-root", root}))
		raw, e := os.ReadFile(path)
		ok(e)
		p, e := readNative(raw)
		ok(e)
		for _, name := range programs {
			b, e := os.ReadFile(filepath.Join(cur, "bin", name))
			ok(e)
			if !bytes.Equal(b, p[name]) {
				t.Fatal(name)
			}
		}
	}
	if apply("native-update", a) == nil {
		t.Fatal("absent")
	}
	ok(apply("native-install", a))
	check(a)
	if apply("native-install", b) == nil {
		t.Fatal("overwritten")
	}
	ok(apply("native-update", b))
	ok(apply("native-update", b))
	check(b)
	ok(nativeCommand("native-rollback", []string{"-root", root}))
	check(a)
	ok(os.WriteFile(filepath.Join(cur, "bin", binary), []byte("bad"), 0700))
	if nativeCommand("native-status", []string{"-root", root}) == nil {
		t.Fatal("undetected corruption")
	}
	ok(nativeCommand("native-rollback", []string{"-root", root}))
	check(b)
}
