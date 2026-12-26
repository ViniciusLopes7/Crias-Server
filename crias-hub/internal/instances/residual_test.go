package instances

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestResidualCleanup(t *testing.T) {
	s := fixtureStore(t)
	token, err := s.Snapshot("backup", "alpha", "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(s.root, "alpha")
	active, _ := s.Path("alpha")
	keep := []string{active, filepath.Join(base, "backups", token), base + "/data/.copy-manual", base + "/data/0123456789abcdef0123456789abcdef", s.root + "/beta/data/.copy-123"}
	for _, p := range keep[2:] {
		configPut(t, p, "world", "save")
	}
	tmp := base + "/data/.copy-456"
	configPut(t, tmp, "file", "old")
	configPut(t, base+"/backups/.copy-789", "file", "other")
	preview := func() string {
		p, e := s.Residuals(t.Context(), "alpha", "")
		if e != nil || len(p.Paths) != 2 || p.Confirmation == "" {
			t.Fatal(p, e)
		}
		return p.Confirmation
	}
	code := preview()
	configPut(t, tmp, "file", "new")
	if _, err = s.Residuals(t.Context(), "alpha", code); err == nil {
		t.Fatal("stale")
	}
	if err = os.Symlink(active, tmp+"/link"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Residuals(t.Context(), "alpha", ""); err == nil {
		t.Fatal("symlink")
	}
	if err = os.Remove(tmp + "/link"); err != nil {
		t.Fatal(err)
	}
	code = preview()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = s.Residuals(ctx, "alpha", code); err == nil {
		t.Fatal("cancel")
	}
	if _, err = s.Residuals(t.Context(), "beta", code); err == nil {
		t.Fatal("cross")
	}
	p, err := s.Residuals(t.Context(), "alpha", code)
	if err != nil || p.Removed != 2 {
		t.Fatal(p, err)
	}
	for _, f := range keep {
		if _, err = os.Stat(f); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.Residuals(t.Context(), "alpha", code); err == nil {
		t.Fatal("replay")
	}
}
