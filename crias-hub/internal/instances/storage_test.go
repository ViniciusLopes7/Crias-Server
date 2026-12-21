package instances

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestInventory(t *testing.T) {
	s := fixtureStore(t)
	k, e := s.Snapshot("backup", "alpha", "", "", nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Snapshot("restore", "alpha", "", k, nil); e != nil {
		t.Fatal(e)
	}
	s.Entries["alpha"].Rollback = k
	a, e := s.Inventory(t.Context(), "alpha")
	if e != nil || a.CurrentBytes == 0 || a.CurrentBytes != a.BackupBytes || a.CurrentBytes != a.HistoryBytes || len(a.Copies) != 3 || a.Copies[2].Kind != "rollback" {
		t.Fatal(a, e)
	}
	b, e := s.Inventory(t.Context(), "beta")
	if e != nil || len(b.Copies) != 1 {
		t.Fatal(b, e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, e = s.Inventory(ctx, "alpha"); e == nil {
		t.Fatal("cancellation")
	}
	p, _ := s.Path("alpha")
	if e = os.Symlink(p, filepath.Join(p, "cycle")); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Inventory(t.Context(), "alpha"); e == nil {
		t.Fatal("symlink")
	}
}
