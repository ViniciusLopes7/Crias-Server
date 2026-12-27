package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestTunePanel(t *testing.T) {
	s, err := instances.Open(filepath.Join(t.TempDir(), "store"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	before, err := s.Profile("lab")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err = os.WriteFile(filepath.Join(dir, "server.properties"), []byte("server-port=25565\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Snapshot("import", "lab", dir, "", &instances.Entry{Server: before}); err != nil {
		t.Fatal(err)
	}
	m := liveModel{width: 64, height: 17, state: &liveState{java: &instances.Java{Ctx: t.Context(), Store: s}}, fleet: s.Fleet(1024)}
	press := func(key rune) {
		n, c := m.Update(tea.KeyPressMsg{Code: key})
		m = n.(liveModel)
		if c != nil {
			n, _ = m.Update(c())
			m = n.(liveModel)
		}
	}
	press('o')
	if m.pending != "tune" || !strings.Contains(m.View().Content, "Enter aplica") || s.Entries["lab"].Server != before {
		t.Fatal(m.View().Content)
	}
	press(tea.KeyEsc)
	if m.pending != "" || s.Entries["lab"].Server != before {
		t.Fatal("cancel")
	}
	press('o')
	press(tea.KeyEnter)
	if m.fleet.Servers[0].Limit != 1024 || m.fleet.Servers[0].Heap != 512 || m.fleet.Servers[0] != s.Entries["lab"].Server {
		t.Fatal(m.msg)
	}
}

func TestHeavyProfileBudget(t *testing.T) {
	s := instances.Server{ID: "novo"}
	f := instances.Fleet{Budget: instances.Budget{Memory: 8192, CPU: 600}, Servers: []instances.Server{{ID: "outro", Limit: 4096, CPU: 300}}}
	r := instances.ResourceReport{GameBudgetMiB: 8192, AvailableMiB: 8192}
	r.CPUPercent = 800
	if got, e := heavyProfile(s, f, r); e != nil || got.Limit != 6400 || got.Heap != 5120 || got.CPU != 400 {
		t.Fatal(got, e)
	}
	f.Mode = instances.Parallel
	if got, e := heavyProfile(s, f, r); e != nil || got.Limit != 4096 || got.Heap != 3072 || got.CPU != 300 {
		t.Fatal(got, e)
	}
	r.AvailableMiB = 4351
	if got, e := heavyProfile(s, f, r); e == nil || got.Heap != 0 {
		t.Fatal(got, e)
	}
}

func TestHostViewWithoutInstance(t *testing.T) {
	m := liveModel{width: 64, height: 17}
	x, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyF6})
	m = x.(liveModel)
	if view := m.View().Content; !strings.Contains(view, "Reserva compartilhada") || !strings.Contains(view, "Esc voltar") {
		t.Fatal(view)
	}
	x, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if x.(liveModel).hostView != nil {
		t.Fatal("exit")
	}
}
