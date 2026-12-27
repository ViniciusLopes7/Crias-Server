package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestZramPersistent(t *testing.T) {
	root := t.TempDir()
	put := func(file, data string) {
		t.Helper()
		file = filepath.Join(root, file)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0755); err != nil {
			t.Fatal(err)
		}
	}
	put("proc/swaps", "Filename Type Size Used Priority\n")
	put("proc/cmdline", "quiet")
	if _, err := planZram(root, false); err == nil {
		t.Fatal("missing generator")
	}
	put("usr/lib/systemd/system-generators/zram-generator", "fixture")
	p, err := commitZram(root, false, "")
	if err != nil || p.Applied {
		t.Fatal(p, err)
	}
	if _, err = commitZram(root, false, "bad"); err == nil {
		t.Fatal("token")
	}
	if _, err = commitZram(root, false, p.Confirm); err != nil {
		t.Fatal(err)
	}
	if _, err = planZram(root, false); err == nil {
		t.Fatal("overwrite")
	}
	r, err := planZram(root, true)
	if err != nil || r.Confirm == p.Confirm {
		t.Fatal(r, err)
	}
	put(zramFile, "local config")
	if _, err = commitZram(root, true, r.Confirm); err == nil {
		t.Fatal("remove local")
	}
	put(zramFile, zramBody)
	if _, err = commitZram(root, true, r.Confirm); err != nil {
		t.Fatal(err)
	}
	put("proc/swaps", "Filename Type Size Used Priority\n/swap file 1000 1 1\n")
	if _, err = planZram(root, false); err == nil {
		t.Fatal("existing swap")
	}
	put("proc/swaps", "Filename Type Size Used Priority\n")
	put("usr/lib/systemd/zram-generator.conf", "[zram0]")
	if _, err = planZram(root, false); err == nil {
		t.Fatal("external config")
	}
}
