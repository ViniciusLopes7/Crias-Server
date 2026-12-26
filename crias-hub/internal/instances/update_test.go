package instances

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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
	if err := preserve(t.Context(), src, dst, "world"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "ops.json")); !os.IsNotExist(err) {
		t.Fatal("ops")
	}
	if b, e := os.ReadFile(filepath.Join(dst, "world", "data")); e != nil || string(b) != "a" {
		t.Fatal("world")
	}
	if err := preserve(t.Context(), src, dst, "world"); err == nil {
		t.Fatal("collision")
	}
}

func TestNativePackFailureIsolation(t *testing.T) {
	s := fixtureStore(t)
	a := s.Entries["alpha"]
	old := a.Current
	p, err := Review(a.Server, reviewFixture(t), old, true)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	build := func(ctx context.Context, file, dest string, index *PackIndex) error {
		calls++
		if file == p.File || index.Dependencies["minecraft"] != "1.20.1" {
			t.Fatal("archive")
		}
		if err := os.Mkdir(dest, 0700); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dest, "server.jar"), []byte("invalid"), 0600)
	}
	for _, change := range []func(*Proposal){
		func(v *Proposal) { v.Hash = strings.Repeat("0", 64) },
		func(v *Proposal) { v.Accept = false },
		func(v *Proposal) { v.Current = "stale" },
		func(v *Proposal) { v.Spec.Game++ },
	} {
		v := *p
		change(&v)
		if _, err = s.ApplyNative(context.Background(), v, build); err == nil || calls != 0 {
			t.Fatal("invalid proposal accepted", err)
		}
	}
	if _, err = s.ApplyNative(context.Background(), *p, build); err == nil || calls != 1 {
		t.Fatal("bad jar", err)
	}
	active := s.Entries["alpha"]
	if active.Current != old || len(active.Backups) != 1 || active.Rollback != "" {
		t.Fatal(active)
	}
}
