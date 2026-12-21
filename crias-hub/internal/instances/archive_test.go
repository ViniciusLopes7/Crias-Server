package instances

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestArchiveLifecycle(t *testing.T) {
	s := fixtureStore(t)
	vault := filepath.Join(t.TempDir(), "vault")
	if err := os.Mkdir(vault, 0700); err != nil {
		t.Fatal(err)
	}
	src, _ := s.Path("alpha")
	if err := os.Mkdir(filepath.Join(src, "empty"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "tool"), []byte("example"), 0700); err != nil {
		t.Fatal(err)
	}
	save := func(id string) Archive {
		a, err := s.Archive(t.Context(), id, vault, "")
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	first := save("alpha")
	second := save("alpha")
	other := save("beta")
	path := filepath.Join(vault, second.Name)
	if _, err := VerifyArchive(t.Context(), path, first.SHA256); err == nil {
		t.Fatal("wrong checksum")
	}
	dest := filepath.Join(t.TempDir(), "destination")
	if _, err := RecoverArchive(t.Context(), dest, path, second.SHA256); err != nil {
		t.Fatal(err)
	}
	if _, err := RecoverArchive(t.Context(), dest, path, second.SHA256); err == nil {
		t.Fatal("overwrote")
	}
	r, err := Open(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	restored, _ := r.Path("alpha")
	if info, e := os.Stat(filepath.Join(restored, "tool")); e != nil || info.Mode().Perm() != 0700 {
		t.Fatal(e)
	}
	if info, e := os.Stat(filepath.Join(restored, "empty")); e != nil || !info.IsDir() {
		t.Fatal(e)
	}
	unrelated := filepath.Join(vault, "manual.zip")
	if err = os.WriteFile(unrelated, nil, 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := PruneVault(t.Context(), vault, "alpha", 1, "")
	if err != nil || len(plan.Remove) != 1 || plan.Remove[0].Name != first.Name || plan.Bytes != first.Bytes {
		t.Fatal(plan, err)
	}
	third := save("alpha")
	if _, err = PruneVault(t.Context(), vault, "alpha", 1, plan.Confirmation); err == nil {
		t.Fatal("stale")
	}
	plan, err = PruneVault(t.Context(), vault, "alpha", 1, "")
	if err != nil || len(plan.Remove) != 2 {
		t.Fatal(err)
	}
	if _, err = PruneVault(t.Context(), vault, "alpha", 1, plan.Confirmation); err != nil {
		t.Fatal(err)
	}
	if _, err = PruneVault(t.Context(), vault, "alpha", 1, plan.Confirmation); err == nil {
		t.Fatal("replay")
	}
	for _, name := range []string{other.Name, third.Name, "manual.zip"} {
		if _, err = os.Stat(filepath.Join(vault, name)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	save("alpha")
	if err = os.WriteFile(filepath.Join(vault, third.Name), []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = PruneVault(t.Context(), vault, "alpha", 1, ""); err == nil {
		t.Fatal("corruption ignored")
	}
	if _, err = PruneVault(t.Context(), vault, "alpha", 0, ""); err == nil {
		t.Fatal("zero")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = s.Archive(ctx, "alpha", vault, ""); err == nil {
		t.Fatal("cancelled")
	}
}
func TestUnsafeEntries(t *testing.T) {
	for _, name := range []string{"../escape", "data/../../escape", "data/link", "/data/absolute", "data/dup"} {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		w.Create("data/")
		h := &zip.FileHeader{Name: name}
		if name == "data/link" {
			h.SetMode(os.ModeSymlink | 0777)
		}
		w.CreateHeader(h)
		if name == "data/dup" {
			w.Create(name)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		z, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
		if err != nil {
			t.Fatal(err)
		}
		if err = unpack(t.Context(), z, t.TempDir()); err == nil {
			t.Fatal(name)
		}
	}
}
