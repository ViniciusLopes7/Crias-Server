package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

func TestRefuseUnknownSource(t *testing.T) {
	f := filepath.Join(t.TempDir(), "file")
	b := []byte("not a Hub")
	if err := os.WriteFile(f, b, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := inspect(b); err == nil {
		t.Fatal("foreign executable")
	}
	for _, rev := range []string{"", "../main", strings.Repeat("a", 40)} {
		hash := sum(b)
		if rev == "" {
			hash = strings.Repeat("0", 64)
		}
		if _, err := acquire(context.Background(), f, rev, hash); err == nil {
			t.Fatal(rev)
		}
	}
	if _, err := safefs.Local(f, 1); err == nil {
		t.Fatal("limit")
	}
	if err := os.Symlink(f, f+"link"); err != nil {
		t.Fatal(err)
	}
	if _, err := safefs.Local(f+"link", maxBinary); err == nil {
		t.Fatal("symlink")
	}
}

func TestLifecycle(t *testing.T) {
	a, b := os.Getenv("HUB_OLD_BIN"), os.Getenv("HUB_NEW_BIN")
	if a == "" || b == "" {
		t.Skip("set HUB_OLD_BIN and HUB_NEW_BIN to distinct clean builds")
	}
	root := t.TempDir()
	dst := filepath.Join(root, "bin", binary)
	store := filepath.Join(root, "bin", storage)
	read := func(path string) []byte {
		v, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	old, next := sum(read(a)), sum(read(b))
	if old == next {
		t.Fatal("identical builds")
	}
	call := func(ok bool, action string, flags ...string) {
		t.Helper()
		err := run(append([]string{action, "-prefix", root}, flags...))
		if (err == nil) != ok {
			t.Fatalf("%s expected success=%v err=%v", action, ok, err)
		}
	}
	check := func(id string) {
		t.Helper()
		if sum(read(dst)) != id {
			t.Fatal("unexpected active binary")
		}
	}
	call(true, "install", "-file", a, "-sha256", old)
	call(true, "install", "-file", a, "-sha256", old)
	call(false, "rollback")
	call(false, "install", "-file", b, "-sha256", next)
	call(false, "update", "-file", b, "-sha256", old)
	call(true, "check", "-file", b, "-sha256", next)
	check(old)
	l, e := os.Open(store)
	if e != nil {
		t.Fatal(e)
	}
	if e = syscall.Flock(int(l.Fd()), syscall.LOCK_EX); e != nil {
		t.Fatal(e)
	}
	call(false, "update", "-file", b, "-sha256", next)
	l.Close()
	check(old)
	call(true, "update", "-file", b, "-sha256", next)
	call(true, "update", "-file", b, "-sha256", next)
	check(next)
	call(true, "rollback")
	check(old)
	call(true, "rollback")
	check(next)
	if e = os.Remove(filepath.Join(store, next)); e != nil {
		t.Fatal(e)
	}
	call(false, "status")
	call(true, "rollback")
	check(old)
	call(true, "update", "-file", b, "-sha256", next)
	if e = os.Chmod(dst, 0700); e != nil {
		t.Fatal(e)
	}
	// The --version probe may still hold the executable briefly after exit.
	// Retry only the fixture write, never the update or rollback under test.
	deadline := time.Now().Add(time.Second)
	for {
		e = os.WriteFile(dst, []byte("damaged"), 0700)
		if e == nil {
			break
		}
		if !errors.Is(e, syscall.ETXTBSY) || time.Now().After(deadline) {
			t.Fatal(e)
		}
		time.Sleep(10 * time.Millisecond)
	}
	call(false, "status")
	call(true, "rollback")
	check(old)
	call(true, "update", "-file", b, "-sha256", next)
	check(next)
	call(true, "rollback")
	check(old)
	if e = os.Remove(dst); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(dst, read(a), 0700); e != nil {
		t.Fatal(e)
	}
	call(false, "update", "-file", b, "-sha256", next)
	call(true, "adopt", "-sha256", old)
	check(old)
}
