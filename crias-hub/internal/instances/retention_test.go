package instances

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func makeBackup(t *testing.T, s *Store) string {
	t.Helper()
	k, err := s.Snapshot("backup", "alpha", "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
func TestPruneProtection(t *testing.T) {
	s := fixtureStore(t)
	legacy := makeBackup(t, s)
	s.Entries["alpha"].BackupOrder = nil
	rollback := makeBackup(t, s)
	obsolete := makeBackup(t, s)
	newest := makeBackup(t, s)
	for range 3 {
		if _, err := s.Snapshot("restore", "alpha", "", newest, nil); err != nil {
			t.Fatal(err)
		}
	}
	a := s.Entries["alpha"]
	a.Rollback = rollback
	b := s.Entries["beta"].Current
	p, err := s.Prune(t.Context(), "alpha", 1, 1, "")
	if err != nil || len(p.Remove) != 3 || p.Legacy != 1 || p.Bytes == 0 || p.Confirmation == "" {
		t.Fatal(p, err)
	}
	if len(a.Backups) != 4 || len(a.History) != 3 {
		t.Fatal("preview mutated registry")
	}
	for _, c := range p.Remove {
		if _, err = os.Stat(filepath.Join(s.root, "alpha", location(c))); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"beta", "../alpha"} {
		if _, err = s.Prune(t.Context(), id, 1, 1, p.Confirmation); err == nil {
			t.Fatal(id)
		}
	}
	if _, err = s.Prune(t.Context(), "alpha", 2, 1, p.Confirmation); err == nil {
		t.Fatal("different limits")
	}
	if _, err = s.Prune(t.Context(), "alpha", 1, 1, p.Confirmation); err != nil {
		t.Fatal(err)
	}
	for _, c := range p.Remove {
		if _, err = os.Stat(filepath.Join(s.root, "alpha", location(c))); !os.IsNotExist(err) {
			t.Fatal(c, err)
		}
	}
	s.Close()
	s, err = Open(s.root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	n := s.Entries["alpha"]
	if n.Current != a.Current || s.Entries["beta"].Current != b || len(n.History) != 1 || n.History[0] != a.History[2] || len(n.Backups) != 3 || n.Backups[obsolete] != "" || n.Backups[legacy] == "" || n.Backups[newest] == "" {
		t.Fatal(n)
	}
	if _, err = s.Prune(t.Context(), "alpha", 1, 1, p.Confirmation); err == nil {
		t.Fatal("replay")
	}
	if _, err = s.Rollback("alpha", a.Current); err != nil {
		t.Fatal(err)
	}
}
func TestPruneRejectsChanges(t *testing.T) {
	s := fixtureStore(t)
	k := makeBackup(t, s)
	makeBackup(t, s)
	p, err := s.Prune(t.Context(), "alpha", 1, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	makeBackup(t, s)
	if _, err = s.Prune(t.Context(), "alpha", 1, 1, p.Confirmation); err == nil {
		t.Fatal("stale")
	}
	if _, err = s.Prune(t.Context(), "alpha", 0, 1, ""); err == nil {
		t.Fatal("zero")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = s.Prune(ctx, "alpha", 1, 1, ""); err == nil {
		t.Fatal("cancel")
	}
	if err = os.WriteFile(filepath.Join(s.root, "alpha", "backups", k, "mundo-á"), []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Prune(t.Context(), "alpha", 1, 1, ""); err == nil || len(s.Entries["alpha"].Backups) != 3 {
		t.Fatal("corruption")
	}
}
func TestNestedMount(t *testing.T) {
	if checkMounts("/a b/x", `1 2 3 / /a\040b/x/data rw`) == nil {
		t.Fatal("bind")
	}
	if checkMounts("/a b/x", `1 2 3 / /a\040b/xx rw`) != nil {
		t.Fatal("sibling")
	}
}

func TestCompactHistory(t *testing.T) {
	s := fixtureStore(t)
	k := makeBackup(t, s)
	restore := func() {
		t.Helper()
		if _, err := s.Snapshot("restore", "alpha", "", k, nil); err != nil {
			t.Fatal(err)
		}
	}
	restore()
	root, _ := s.Path("alpha")
	configPut(t, root, "unique", "only here")
	restore()
	restore()
	e := s.Entries["alpha"]
	e.Rollback = k
	p, err := s.Compact(t.Context(), "alpha", "")
	if err != nil || !p.DuplicatesOnly || len(p.Remove) != 1 || p.Remove[0].Token != e.History[0] || p.Confirmation == "" {
		t.Fatal(p, err)
	}
	if _, err = s.Prune(t.Context(), "alpha", 1, 1, p.Confirmation); err == nil {
		t.Fatal("wrong mode")
	}
	if _, err = s.Compact(t.Context(), "alpha", p.Confirmation); err != nil {
		t.Fatal(err)
	}
	n := s.Entries["alpha"]
	if len(n.History) != 2 || n.History[0] != e.History[1] || n.History[1] != e.History[2] || n.Current != e.Current || n.Rollback != k || len(n.Backups) != 1 {
		t.Fatal(n)
	}
	if _, err = s.Compact(t.Context(), "alpha", p.Confirmation); err == nil {
		t.Fatal("replay")
	}
	if _, err = s.Rollback("alpha", e.Current); err != nil {
		t.Fatal(err)
	}
}
func TestCompactRejectsCorruptBackup(t *testing.T) {
	s := fixtureStore(t)
	k := makeBackup(t, s)
	for range 2 {
		if _, err := s.Snapshot("restore", "alpha", "", k, nil); err != nil {
			t.Fatal(err)
		}
	}
	p, err := s.Compact(t.Context(), "alpha", "")
	if err != nil || p.Confirmation == "" {
		t.Fatal(p, err)
	}
	configPut(t, filepath.Join(s.root, "alpha", "backups", k), "extra", "bad")
	if _, err = s.Compact(t.Context(), "alpha", p.Confirmation); err == nil || len(s.Entries["alpha"].History) != 2 {
		t.Fatal(err)
	}
}
func TestIndependentLargeSnapshot(t *testing.T) {
	s := fixtureStore(t)
	root, _ := s.Path("alpha")
	data := make([]byte, 512<<10)
	data[55] = 77
	src := filepath.Join(root, "region")
	if err := os.WriteFile(src, data, 0600); err != nil {
		t.Fatal(err)
	}
	k := makeBackup(t, s)
	data[55] = 88
	if err := os.WriteFile(src, data, 0600); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(s.root, "alpha", "backups", k, "region"))
	if err != nil || len(b) != len(data) || b[55] != 77 {
		t.Fatal(err)
	}
	if _, err = s.Snapshot("restore", "alpha", "", k, nil); err != nil {
		t.Fatal(err)
	}
}
