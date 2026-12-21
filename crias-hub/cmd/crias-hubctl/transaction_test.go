//go:build !hub_native

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestAdminTransaction(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "input.zip")
	cur := filepath.Join(root, "current")
	apply := func(game string, data []byte) error {
		if e := os.WriteFile(source, data, 0600); e != nil {
			t.Fatal(e)
		}
		return adminTransaction("admin-apply", []string{"-root", root, "-game", game, "-file", source, "-sha256", sum(data)})
	}
	run := func(action string) error { return adminTransaction(action, []string{"-root", root}) }
	read := func(name string) string {
		t.Helper()
		v, e := os.ReadFile(filepath.Join(cur, name))
		if e != nil {
			t.Fatal(e)
		}
		return string(v)
	}
	check := func(want string) {
		t.Helper()
		if e := run("admin-status"); e != nil {
			t.Fatal(e)
		}
		if read("opt/crias-server/config.env") != want {
			t.Fatal(want)
		}
	}
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	a, b := testZIP(t, "config.env", "A", 0600), testZIP(t, "config.env", "B", 0600)
	ok(os.Symlink("other", cur))
	if apply("minecraft", a) == nil {
		t.Fatal("unmanaged")
	}
	ok(os.Remove(cur))
	ok(apply("minecraft", a))
	check("A")
	if run("admin-rollback") == nil {
		t.Fatal("no predecessor")
	}
	if apply("minecraft", []byte("bad")) == nil {
		t.Fatal("invalid zip")
	}
	check("A")
	lock, e := os.Open(filepath.Join(root, adminStore))
	ok(e)
	ok(syscall.Flock(int(lock.Fd()), syscall.LOCK_EX))
	if apply("terraria", b) == nil {
		t.Fatal("concurrent writer")
	}
	ok(lock.Close())
	check("A")
	ok(apply("terraria", b))
	ok(apply("terraria", b))
	check("B")
	ok(run("admin-rollback"))
	check("A")
	ok(run("admin-rollback"))
	check("B")
	ok(os.WriteFile(filepath.Join(cur, "usr/local/bin/crias-tui"), []byte("broken"), 0755))
	if run("admin-status") == nil {
		t.Fatal("undetected damage")
	}
	ok(run("admin-rollback"))
	check("A")
	ok(apply("terraria", b))
	check("B")
	ok(os.WriteFile(filepath.Join(cur, "usr/local/libexec/crias/lib/common.sh"), []byte("broken"), 0644))
	if apply("minecraft", a) == nil {
		t.Fatal("damaged tree updated")
	}
	ok(run("admin-rollback"))
	check("A")
}
