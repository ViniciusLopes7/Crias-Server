package instances

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPersistentArchive(t *testing.T) {
	st := fixtureStore(t)
	dir, _ := st.Path("alpha")
	s := st.Entries["alpha"].Server
	s.UnitLoader = "forge:1.20.1:47.4.28"
	vault := filepath.Join(t.TempDir(), "vault")
	if _, err := ServiceBackup(t.Context(), s, dir, vault, 1); err == nil {
		t.Fatal("empty world")
	}
	if err := os.Mkdir(filepath.Join(dir, "world"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, content := range []string{"first", "second"} {
		if err := os.WriteFile(filepath.Join(dir, "world/level.dat"), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		a, err := ServiceBackup(t.Context(), s, dir, vault, 1)
		if err != nil {
			t.Fatal(err)
		}
		folder := filepath.Join(vault, "archives")
		plan, err := PruneVault(t.Context(), folder, s.ID, 1, "")
		if err != nil || len(plan.Kept) != 1 || len(plan.Remove) != 0 {
			t.Fatal(err, plan)
		}
		area := filepath.Join(t.TempDir(), "restored")
		key, err := RecoverArchive(t.Context(), area, filepath.Join(folder, a.Name), a.SHA256)
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(area, s.ID, "data", key, "world", "level.dat"))
		if err != nil || string(data) != content {
			t.Fatal(err)
		}
		copy, err := Open(area)
		if err != nil {
			t.Fatal(err)
		}
		profile, err := copy.UnitProfile(s.ID)
		copy.Close()
		if err != nil || profile.UnitLoader != s.UnitLoader || profile.IP() != Loopback {
			t.Fatal(profile, err)
		}
	}
}
