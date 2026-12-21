package instances

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPortable(t *testing.T) {
	s := fixtureStore(t)
	e := s.Entries["alpha"]
	e.Pack = json.RawMessage(`{"version":"A"}`)
	token := makeBackup(t, s)
	s.Entries["alpha"].Pack = json.RawMessage(`{"version":"B"}`)
	p, _ := s.Path("alpha")
	if err := os.WriteFile(filepath.Join(p, "mundo-á"), []byte("novo"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"", token} {
		dir := t.TempDir()
		dst := filepath.Join(dir, "export")
		sum, err := s.Export(t.Context(), "alpha", dst, k)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.Export(t.Context(), "alpha", dst, k); err == nil {
			t.Fatal("overwrite")
		}
		if _, err = VerifyExport(t.Context(), dst, "bad"); err == nil {
			t.Fatal("digest")
		}
		target := filepath.Join(dir, "new")
		if _, err = RecoverInto(t.Context(), target, dst, sum); err != nil {
			t.Fatal(err)
		}
		if _, err = RecoverInto(t.Context(), target, dst, sum); err == nil {
			t.Fatal("collision")
		}
		recovered, err := Open(target)
		if err != nil {
			t.Fatal(err)
		}
		path, err := recovered.Path("alpha")
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(path, "mundo-á"))
		expected, pack := "novo", s.Entries["alpha"].Pack
		if k != "" {
			expected, pack = "alpha", e.Pack
		}
		if err != nil || string(data) != expected || string(recovered.Entries["alpha"].Pack) != string(pack) || len(recovered.Entries) != 1 {
			t.Fatal(err, string(data))
		}
		recovered.Close()
		if _, err = RecoverInto(t.Context(), filepath.Join(dst, "data", "new"), dst, sum); err == nil {
			t.Fatal("nested")
		}
		if _, err = VerifyExport(t.Context(), dst, sum); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dst, "data", "mundo-á"), []byte("broken"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = VerifyExport(t.Context(), dst, sum); err == nil {
			t.Fatal("altered")
		}
		bad := filepath.Join(dir, "bad")
		if _, err = RecoverInto(t.Context(), bad, dst, sum); err == nil {
			t.Fatal("corrupt")
		}
		st, err := Open(bad)
		if err != nil || len(st.Entries) != 0 {
			t.Fatal("published", err)
		}
		st.Close()
	}
}
func TestPortableRefusal(t *testing.T) {
	s := fixtureStore(t)
	dir := t.TempDir()
	dst := filepath.Join(dir, "export")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Export(ctx, "alpha", dst, ""); err == nil {
		t.Fatal("cancel")
	}
	if _, err := s.Export(t.Context(), "alpha", filepath.Join(s.root, "copy"), ""); err == nil {
		t.Fatal("nested")
	}
	k := makeBackup(t, s)
	if _, err := s.Export(t.Context(), "beta", dst, k); err == nil {
		t.Fatal("cross-instance")
	}
	p, _ := s.Path("alpha")
	if err := os.Symlink(p, filepath.Join(p, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Export(t.Context(), "alpha", dst, ""); err == nil {
		t.Fatal("link")
	}
	if items, err := os.ReadDir(dir); err != nil || len(items) != 0 {
		t.Fatal("leftovers")
	}
}

func TestManifestTampering(t *testing.T) {
	s := fixtureStore(t)
	d := t.TempDir()
	dst := filepath.Join(d, "export")
	target := filepath.Join(d, "target")
	sum, err := s.Export(t.Context(), "alpha", dst, "")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dst, "manifest.json")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var m Manifest
	if err = json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m.Server.Name = "Changed"
	raw, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = RecoverInto(t.Context(), target, dst, sum); err == nil {
		t.Fatal("tampered profile")
	}
	if _, err = os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("destination initialized")
	}
}
