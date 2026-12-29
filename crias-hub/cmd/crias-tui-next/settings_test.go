package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"strings"
	"testing"
)

func TestSettingsReview(t *testing.T) {
	m := liveModel{fleet: instances.Demo().Fleet, width: 64, height: 17}
	key := func(r rune, text string) tea.Cmd {
		n, c := m.Update(tea.KeyPressMsg{Code: r, Text: text})
		m = n.(liveModel)
		return c
	}
	key('p', "p")
	if m.edit.mode != "" {
		t.Fatal("active")
	}
	m.fleet.Running = nil
	key('e', "e")
	m.edit.fields = [4]string{"Servidor", "1024", "1024", "100"}
	if key(tea.KeyEnter, "") != nil || m.edit.reviewing {
		t.Fatal("invalid memory")
	}
	m.edit.fields = [4]string{"Servidor", "1600", "3200", "200"}
	if key(tea.KeyEnter, "") != nil || !strings.Contains(m.View().Content, "Enter salva") {
		t.Fatal(m.View().Content)
	}
	key(tea.KeyEsc, "")
	key('p', "p")
	if key(tea.KeyEnter, "") == nil {
		t.Fatal("preview")
	}
	n, _ := m.Update(settingsResult{plan: instances.Retention{Confirmation: "abc", Remove: []instances.StoredCopy{{Kind: "history", Token: "target"}}}})
	m = n.(liveModel)
	if !strings.Contains(m.View().Content, "target") || key(tea.KeyEnter, "") != nil {
		t.Fatal("unguarded")
	}
	for _, r := range "EXCLUIR" {
		key(r, string(r))
	}
	n, _ = m.Update(tea.WindowSizeMsg{Width: 30, Height: 10})
	m = n.(liveModel)
	if m.edit.reviewing || m.edit.typed != "" || key(tea.KeyEnter, "") != nil {
		t.Fatal("hidden confirmation")
	}
}

func TestPolicyReview(t *testing.T) {
	f := instances.Demo().Fleet
	s := &instances.Store{Entries: map[string]*instances.Entry{f.Servers[0].ID: {Server: f.Servers[0]}}}
	m := liveModel{fleet: f, width: 64, height: 17, state: &liveState{java: &instances.Java{Store: s}}}
	key := func(k rune) tea.Cmd { n, c := m.Update(tea.KeyPressMsg{Code: k}); m = n.(liveModel); return c }
	key('a')
	if !strings.Contains(m.View().Content, "AGENDAMENTO LOCAL") {
		t.Fatal(m.View().Content)
	}
	m.edit.fields[0] = "1s"
	key(tea.KeyEnter)
	if m.edit.reviewing {
		t.Fatal("invalid")
	}
	m.edit.fields[0] = "1m"
	if key(tea.KeyEnter) != nil || !m.edit.reviewing {
		t.Fatal("missing review")
	}
	key(tea.KeyEsc)
	if m.edit.mode != "" || s.Entries[f.Servers[0].ID].Policy != nil {
		t.Fatal("cancel")
	}
}

func TestJavaSelection(t *testing.T) {
	m := liveModel{fleet: instances.Demo().Fleet, width: 64, height: 17}
	m.fleet.Running = nil
	key := func(code rune, text string) {
		next, _ := m.Update(tea.KeyPressMsg{Code: code, Text: text})
		m = next.(liveModel)
	}
	key('e', "e")
	for i := 0; i < 4; i++ {
		key(tea.KeyTab, "")
	}
	if m.edit.cursor != 4 {
		t.Fatal("java field")
	}
	m.edit.java = "22"
	key(tea.KeyEnter, "")
	if m.edit.reviewing {
		t.Fatal("invalid version")
	}
	m.edit.java = "21-deb"
	key(tea.KeyEnter, "")
	if !m.edit.reviewing || m.edit.after.JavaMajor != 21 || m.edit.after.JavaLayout != "debian-amd64" || !strings.Contains(m.View().Content, "Enter salva") {
		t.Fatal(m.View().Content)
	}
}

func TestCompactPanel(t *testing.T) {
	f := instances.Demo().Fleet
	f.Running = nil
	m := liveModel{fleet: f, width: 80, height: 20}
	key := func(k rune, text string) tea.Cmd {
		n, c := m.Update(tea.KeyPressMsg{Code: k, Text: text})
		m = n.(liveModel)
		return c
	}
	key('p', "p")
	if key(tea.KeyF4, "") == nil || !m.edit.plan.DuplicatesOnly {
		t.Fatal("preview")
	}
	n, _ := m.Update(settingsResult{plan: instances.Retention{DuplicatesOnly: true, Confirmation: "abc", Remove: []instances.StoredCopy{{Kind: "history", Token: "target"}}}})
	m = n.(liveModel)
	if !strings.Contains(m.View().Content, "Preserva todos os backups") || key(tea.KeyEnter, "") != nil {
		t.Fatal(m.View().Content)
	}
	key(tea.KeyEsc, "")
	if m.edit.mode != "" {
		t.Fatal("cancel")
	}
}

func TestProfileSessionBudget(t *testing.T) {
	f := instances.Demo().Fleet
	before := f.Servers[0]
	for _, field := range []string{"ram", "cpu"} {
		after := before
		if field == "ram" {
			after.Limit = f.Budget.Memory + 1
		} else {
			after.CPU = f.Budget.CPU + 1
		}
		if profileCapacity(before, after, f.Budget) == nil {
			t.Fatal(field)
		}
	}
}
