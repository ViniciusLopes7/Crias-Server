package instances

import (
	"crypto/sha512"
	"fmt"
	"strings"
	"testing"
)

func TestPreviewUpdate(t *testing.T) {
	s := fixtureStore(t)
	a := s.Entries["alpha"]
	root, err := s.Path("alpha")
	if err != nil {
		t.Fatal(err)
	}
	configPut(t, root, "config/test.toml", "base")
	a.Pack = configMeta(t, root)
	configPut(t, root, "config/test.toml", "edit")
	configPut(t, root, "mods/changed.jar", "before")
	configPut(t, root, "mods/same.jar", "same")
	configPut(t, root, "mods/old.jar", "old")
	incoming := map[string]string{"mods/same.jar": fmt.Sprintf("%x", sha512.Sum512([]byte("same"))), "mods/changed.jar": "different", "mods/new.jar": "new", "config/test.toml": "new default"}
	p := &Proposal{Spec: a.Server, Current: a.Current, Minecraft: "1.21.1"}
	lines, err := s.PreviewUpdate(t.Context(), p, incoming, 2<<20)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(lines, "\n")
	for _, want := range []string{"Conflito config/test.toml", "Adicionado mods/new.jar", "Removido mods/old.jar", "Alterado mods/changed.jar", "2.0 MiB"} {
		if !strings.Contains(text, want) {
			t.Fatal(text)
		}
	}
	if strings.Contains(text, "same.jar") || len(a.Backups) != 0 || a.Current != p.Current {
		t.Fatal(text)
	}
}
