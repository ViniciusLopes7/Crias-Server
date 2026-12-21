package instances

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineCatalog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	entries := map[string]any{}
	for _, s := range Demo().Servers {
		entries[s.ID] = map[string]any{"server": s}
	}
	write := func() {
		b, e := json.Marshal(map[string]any{"schema": 1, "instances": entries})
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(path, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	write()
	l, e := Catalog(path)
	if e != nil || len(l.Servers) != 3 || len(l.Running) != 0 || !strings.Contains(l.Rows()[1], "CriasRealms") {
		t.Fatal(l, e)
	}
	entries["extra"] = entries["vanilla"]
	write()
	if _, e = Catalog(path); e == nil {
		t.Fatal("mismatched id")
	}
}
