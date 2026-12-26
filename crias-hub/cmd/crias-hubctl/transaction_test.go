package main

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestImageTransaction(t *testing.T) {
	root := t.TempDir()
	cur := filepath.Join(root, "native")
	apply := func(data string) error {
		action := "native-update"
		if _, err := os.Lstat(cur); os.IsNotExist(err) {
			action = "native-install"
		}
		return imageTransaction(action, root, ".crias-native", "native", true, func(dir string) error {
			if err := os.Mkdir(dir, 0700); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "release"), []byte(data), 0600)
		})
	}
	run := func(action string) error {
		return imageTransaction(action, root, ".crias-native", "native", false, nil)
	}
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
		if e := run("native-status"); e != nil {
			t.Fatal(e)
		}
		if read("release") != want {
			t.Fatal(want)
		}
	}
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	a, b := "A", "B"
	ok(os.Symlink("other", cur))
	if apply(a) == nil {
		t.Fatal("unmanaged")
	}
	ok(os.Remove(cur))
	ok(apply(a))
	check("A")
	if run("native-rollback") == nil {
		t.Fatal("no predecessor")
	}
	lock, e := os.Open(filepath.Join(root, ".crias-native"))
	ok(e)
	ok(syscall.Flock(int(lock.Fd()), syscall.LOCK_EX))
	if apply(b) == nil {
		t.Fatal("concurrent writer")
	}
	ok(lock.Close())
	check("A")
	ok(apply(b))
	ok(apply(b))
	check("B")
	ok(run("native-rollback"))
	check("A")
	ok(run("native-rollback"))
	check("B")
	ok(os.WriteFile(filepath.Join(cur, "release"), []byte("broken"), 0755))
	if run("native-status") == nil {
		t.Fatal("undetected damage")
	}
	ok(run("native-rollback"))
	check("A")
	ok(apply(b))
	check("B")
	ok(os.WriteFile(filepath.Join(cur, "release"), []byte("broken"), 0644))
	if apply(a) == nil {
		t.Fatal("damaged tree updated")
	}
	ok(run("native-rollback"))
	check("A")
}
