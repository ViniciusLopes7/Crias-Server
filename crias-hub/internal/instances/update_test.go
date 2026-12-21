package instances

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdateRollback(t *testing.T) {
	s := fixtureStore(t)
	a := s.Entries["alpha"]
	b := s.Entries["beta"].Current
	a.Pack = json.RawMessage(`{"version":1}`)
	src := t.TempDir()
	put := func(n, v string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(src, n), []byte(v), 0600); err != nil {
			t.Fatal(err)
		}
	}
	old := a.Current
	token, e := s.Snapshot("backup", "alpha", "", "", nil)
	if e != nil {
		t.Fatal(e)
	}
	candidate := &Entry{Server: a.Server, Pack: json.RawMessage(`{"version":2}`)}
	put("server.properties", "server-port=25566")
	if _, e = s.Snapshot("update", "alpha", src, token, candidate); e == nil || s.Entries["alpha"].Current != old {
		t.Fatal("invalid candidate")
	}
	put("server.properties", "server-port=25565")
	put("new", "v2")
	current, e := s.Snapshot("update", "alpha", src, token, candidate)
	if e != nil {
		t.Fatal(e)
	}
	s.Close()
	s, e = Open(s.root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if string(s.Entries["alpha"].Pack) != string(candidate.Pack) {
		t.Fatal("pack")
	}
	if _, e = s.Rollback("alpha", old); e == nil {
		t.Fatal("stale")
	}
	if _, e = s.Rollback("beta", current); e == nil {
		t.Fatal("cross")
	}
	if _, e = s.Rollback("alpha", current); e != nil {
		t.Fatal(e)
	}
	p, _ := s.Path("alpha")
	if _, e = os.Stat(filepath.Join(p, "new")); !os.IsNotExist(e) {
		t.Fatal("mixed files")
	}
	if string(s.Entries["alpha"].Pack) != string(a.Pack) || s.Entries["beta"].Current != b {
		t.Fatal("metadata")
	}
	if _, e = s.Rollback("alpha", s.Entries["alpha"].Current); e == nil {
		t.Fatal("replay")
	}
}
func TestProfile(t *testing.T) {
	s := fixtureStore(t)
	x, e := s.Profile("gamma")
	if e != nil || x.Game != 25566 || x.RCON != 25576 || x.Voice != 24455 {
		t.Fatal(x, e)
	}
	for _, id := range []string{"alpha", "../bad", ""} {
		if _, err := s.Profile(id); err == nil {
			t.Fatal(id)
		}
	}
}
func TestPreserve(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	for _, d := range []string{src, dst} {
		if err := os.WriteFile(filepath.Join(d, "server.properties"), []byte(d), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(src, "world"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "world", "data"), []byte("a"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dst, "ops.json"), []byte("unexpected"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := preserve(src, dst, "world"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "ops.json")); !os.IsNotExist(err) {
		t.Fatal("ops")
	}
	if b, e := os.ReadFile(filepath.Join(dst, "world", "data")); e != nil || string(b) != "a" {
		t.Fatal("world")
	}
	if err := preserve(src, dst, "world"); err == nil {
		t.Fatal("collision")
	}
}
