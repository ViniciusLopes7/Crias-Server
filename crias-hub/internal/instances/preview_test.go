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

func TestPreviewRenames(t *testing.T) {
	s := fixtureStore(t)
	root, err := s.Path("alpha")
	if err != nil {
		t.Fatal(err)
	}
	a := s.Entries["alpha"]
	a.Pack = configMeta(t, root)
	configPut(t, root, "mods/old.jar", "jar")
	h := fmt.Sprintf("%x", sha512.Sum512([]byte("jar")))
	for _, duplicate := range []bool{false, true} {
		if duplicate {
			configPut(t, root, "mods/duplicate.jar", "jar")
		}
		lines, err := s.PreviewUpdate(t.Context(), &Proposal{Spec: a.Server, Current: a.Current}, map[string]string{"mods/new.jar": h}, 3)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Join(lines, "\n")
		if strings.Contains(text, "Renomeado mods/old.jar → mods/new.jar") == duplicate || strings.Contains(text, "Adicionado mods/new.jar") != duplicate {
			t.Fatal(text)
		}
	}
}
func TestVolumePeaks(t *testing.T) {
	const m = 1 << 20
	a := volume{1, 29 * m}
	lines := spaceLines(a, a, 10*m, 4*m, 6*m, 2*m)
	if len(lines) != 1 || !strings.Contains(lines[0], "INSUF. para 30 MiB") {
		t.Fatal(lines)
	}
	lines = spaceLines(a, volume{2, 13 * m}, 10*m, 4*m, 6*m, 2*m)
	if len(lines) != 2 || !strings.Contains(lines[0], "≈ 20 MiB") || !strings.Contains(lines[1], "INSUF. para 14 MiB") {
		t.Fatal(lines)
	}
}

func TestPreviewCountsGeneratedFiles(t *testing.T) {
	s := fixtureStore(t)
	a := s.Entries["alpha"]
	root, err := s.Path("alpha")
	if err != nil {
		t.Fatal(err)
	}
	a.Pack = configMeta(t, root)
	for _, dir := range []string{"versions", "cache", ".fabric", "libraries"} {
		configPut(t, root, dir+"/large", strings.Repeat("b", 1<<20))
	}
	lines, err := s.PreviewUpdate(t.Context(), &Proposal{Spec: a.Server, Current: a.Current}, nil, 0)
	text := strings.Join(lines, "\n")
	if err != nil || (!strings.Contains(text, "≈ 12 MiB") && !strings.Contains(text, "Instância ≈ 8 MiB")) {
		t.Fatal(lines, err)
	}
}

func TestPreviewImportedSettings(t *testing.T) {
	s := fixtureStore(t)
	a := s.Entries["alpha"]
	a.Pack = nil
	root, err := s.Path("alpha")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"serverconfig/test.toml", "kubejs/config/test.json", "kubejs/server_scripts/test.js"} {
		configPut(t, root, name, "custom")
	}
	p := &Proposal{Spec: a.Server, Current: a.Current, Minecraft: "1.21"}
	p.Java.Recommended = 21
	lines, err := s.PreviewUpdate(t.Context(), p, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(lines, "\n")
	for _, want := range []string{"Origem desconhecida", "Preservar kubejs/config/test.json", "Preservar serverconfig/test.toml"} {
		if !strings.Contains(text, want) {
			t.Fatal(text)
		}
	}
	if strings.Contains(text, "server_scripts") {
		t.Fatal(text)
	}
	a.Pack = []byte("{")
	if _, err = s.PreviewUpdate(t.Context(), p, nil, 0); err == nil {
		t.Fatal("accepted invalid metadata")
	}
}
