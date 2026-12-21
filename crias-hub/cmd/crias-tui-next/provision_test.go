package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestLiveProvision(t *testing.T) {
	root := t.TempDir()
	if e := os.Chmod(root, 0700); e != nil {
		t.Fatal(e)
	}
	store, e := instances.Open(root)
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	a := instances.Server{ID: "alpha", Name: "Alpha", World: "world", Game: 25565, Query: 25565, Voice: 24454, RCON: 25575, Heap: 1024, Limit: 2048, CPU: 30}
	b := a
	b.ID = "beta"
	b.Game++
	b.RCON++
	b.Query++
	b.Voice++
	store.Entries[a.ID] = &instances.Entry{Server: a}
	m := liveModel{width: 64, height: 17, fleet: store.Fleet(4096), state: &liveState{java: &instances.Java{Ctx: context.Background(), Store: store}}}
	key := func(code rune) tea.Cmd {
		next, cmd := m.Update(tea.KeyPressMsg{Code: code})
		m = next.(liveModel)
		return cmd
	}
	check := func(text string) {
		t.Helper()
		if !strings.Contains(m.View().Content, text) {
			t.Fatalf("missing %s in %s", text, m.View().Content)
		}
	}
	confirm := func() {
		t.Helper()
		cmd := key(tea.KeyEnter)
		if cmd == nil || !m.busy {
			t.Fatal("no dispatch")
		}
		if key(tea.KeyEnter) != nil {
			t.Fatal("duplicate dispatch")
		}
		next, _ := m.Update(cmd())
		m = next.(liveModel)
	}
	m.fleet.Running[a.ID] = true
	key('n')
	check("Pare as JVMs")
	delete(m.fleet.Running, a.ID)
	key('n')
	check("Enter aplica")
	key(tea.KeyEsc)
	if _, e = os.Lstat(store.ProvisionRoot()); !os.IsNotExist(e) {
		t.Fatal("review wrote files")
	}
	key('n')
	entry := store.Entries[a.ID]
	entry.Server.Game++
	confirm()
	check("registro mudou")
	if _, e = os.Lstat(filepath.Join(store.ProvisionRoot(), ".fleet.json")); !os.IsNotExist(e) {
		t.Fatal("stale confirmation committed")
	}
	entry.Server = a
	key('n')
	confirm()
	check("Novas 1")
	store.Entries[b.ID] = &instances.Entry{Server: b}
	m.fleet = store.Fleet(4096)
	key('n')
	check("Preservadas 1")
	check("adicionar")
	check("preservar")
	key(tea.KeyDown)
	check("mc-beta")
	resized, _ := m.Update(tea.WindowSizeMsg{Width: 60, Height: 12})
	m = resized.(liveModel)
	if m.pending != "" || key(tea.KeyEnter) != nil {
		t.Fatal("hidden confirmation")
	}
	m.width = 64
	m.height = 17
	key('n')
	confirm()
	for _, s := range []instances.Server{a, b} {
		raw, e := os.ReadFile(filepath.Join(store.ProvisionRoot(), "etc/systemd/system", s.Unit()))
		if e != nil || string(raw) != s.UnitText() {
			t.Fatal(s.ID, e)
		}
	}
	key('n')
	check("já registrado")
	if key(tea.KeyEnter) != nil {
		t.Fatal("duplicate plan")
	}

	key('w')
	check("DIAGNÓSTICO")
	key(tea.KeyDown)
	if key(tea.KeyEnter) != nil {
		t.Fatal("diagnostic must not apply")
	}
	key('y')
	check("Nenhuma diferença")
	key(tea.KeyEsc)
	entry.Server.CPU = 40
	key('y')
	check("CPU % 30 -> 40")
	key(tea.KeyEsc)
	path := filepath.Join(store.ProvisionRoot(), "etc/systemd/system", a.Unit())
	raw, e := os.ReadFile(path)
	if e != nil || string(raw) != a.UnitText() {
		t.Fatal("cancelled sync wrote unit")
	}
	key('y')
	confirm()
	check("sincronizados")
	raw, e = os.ReadFile(path)
	if e != nil || string(raw) != entry.Server.UnitText() {
		t.Fatal("unit not updated")
	}
	if e = os.Remove(path); e != nil {
		t.Fatal(e)
	}
	key('y')
	check("Recriar")
	if e = os.WriteFile(path, []byte("manual"), 0600); e != nil {
		t.Fatal(e)
	}
	confirm()
	check("edição manual")
	key('y')
	check("Bloqueado")
	if key(tea.KeyEnter) != nil {
		t.Fatal("manual change accepted")
	}
	raw, e = os.ReadFile(path)
	if e != nil || string(raw) != "manual" {
		t.Fatal("lost manual edit")
	}
}
