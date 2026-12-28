package instances

import (
	"archive/zip"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixtureStore(t *testing.T) *Store {
	t.Helper()
	s, e := Open(filepath.Join(t.TempDir(), "private"))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(s.Close)
	for _, id := range []string{"alpha", "beta"} {
		src := t.TempDir()
		for n, v := range map[string]string{"server.properties": "server-port=25565\n", "mundo-á": id} {
			if e = os.WriteFile(filepath.Join(src, n), []byte(v), 0600); e != nil {
				t.Fatal(e)
			}
		}
		v := Server{"", "", id, id, "world", 25565, 25575, 25565, 24454, 1024, 2048, 150, 0, ""}
		if _, e = s.Snapshot("import", id, src, "", &Entry{Server: v}); e != nil {
			t.Fatal(e)
		}
	}
	return s
}
func TestStore(t *testing.T) {
	s := fixtureStore(t)
	if _, e := Open(s.root); !errors.Is(e, ErrBusy) {
		t.Fatal(e)
	}
	p, _ := s.Path("alpha")
	key, e := s.Snapshot("backup", "alpha", "", "", nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Snapshot("restore", "beta", "", key, nil); e == nil {
		t.Fatal("cross restore")
	}
	if e = os.WriteFile(filepath.Join(p, "mundo-á"), []byte("edited"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Snapshot("restore", "alpha", "", key, nil); e != nil {
		t.Fatal(e)
	}
	q, _ := s.Path("alpha")
	if p == q {
		t.Fatal("overwrote generation")
	}
	b, e := os.ReadFile(filepath.Join(q, "mundo-á"))
	if e != nil || string(b) != "alpha" {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(s.root, "alpha", "backups", key, "mundo-á"), []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Snapshot("restore", "alpha", "", key, nil); e == nil {
		t.Fatal("corruption")
	}
	if e = os.Symlink(p, filepath.Join(q, "link")); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Snapshot("backup", "alpha", "", "", nil); e == nil {
		t.Fatal("link")
	}
	if !strings.Contains(s.Entries["alpha"].Server.UnitText(), "User=mc-alpha") {
		t.Fatal("unit")
	}
}
func TestCommitInterrupted(t *testing.T) {
	s := fixtureStore(t)
	p, _ := s.Path("alpha")
	old := filepath.Join(s.root, "registry.json")
	if e := os.Rename(old, old+".saved"); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(old, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Snapshot("backup", "alpha", "", "", nil); e == nil {
		t.Fatal("should fail")
	}
	if e := os.Remove(old); e != nil {
		t.Fatal(e)
	}
	if e := os.Rename(old+".saved", old); e != nil {
		t.Fatal(e)
	}
	s.Close()
	next, e := Open(s.root)
	if e != nil {
		t.Fatal(e)
	}
	defer next.Close()
	if q, _ := next.Path("alpha"); p != q || len(next.Entries["alpha"].Backups) != 0 {
		t.Fatal("lost registry")
	}
}
func TestPackPaths(t *testing.T) {
	for _, name := range []string{"server-overrides/test", "../escape", "/tmp/file", "overrides/../escape"} {
		path := filepath.Join(t.TempDir(), "test.mrpack")
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		z := zip.NewWriter(f)
		w, _ := z.Create("modrinth.index.json")
		w.Write([]byte(`{"formatVersion":1,"game":"minecraft","dependencies":{"minecraft":"1.20.1"},"files":[]}`))
		z.Create(name)
		z.Close()
		f.Close()
		if _, e = checkPack(path); (e == nil) != (name == "server-overrides/test") {
			t.Fatal(name, e)
		}
	}
}
func TestBusyPort(t *testing.T) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	if ProbeGame(l.Addr().(*net.TCPAddr).Port) == nil {
		t.Fatal("occupied")
	}
}
