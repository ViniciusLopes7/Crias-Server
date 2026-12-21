package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"strings"
	"testing"
)

func TestEmptyCatalog(t *testing.T) {
	s := &instances.Store{Entries: map[string]*instances.Entry{}}
	m := liveModel{width: 64, height: 17, state: &liveState{java: &instances.Java{Store: s}}}
	key := func(k rune, text string) tea.Cmd {
		n, c := m.Update(tea.KeyPressMsg{Code: k, Text: text})
		m = n.(liveModel)
		return c
	}
	if !strings.Contains(m.View().Content, "Nenhuma") {
		t.Fatal(m.View().Content)
	}
	for _, k := range []rune{'u', 'h', 'v', 's', tea.KeyEnter, tea.KeyDown} {
		if key(k, "") != nil {
			t.Fatal(k)
		}
	}
	key('i', "")
	for _, r := range "alpha" {
		key(r, string(r))
	}
	key(tea.KeyEnter, "")
	if m.pack.step != "file" || m.pack.spec.ID != "alpha" {
		t.Fatal(m.pack)
	}
	key(tea.KeyEsc, "")
	if m.pack.step != "" || m.busy {
		t.Fatal("cancel")
	}
}

func TestUpdateConfirmation(t *testing.T) {
	p := &instances.Proposal{Hash: strings.Repeat("a", 64), Current: "old"}
	m := liveModel{width: 64, height: 17, pack: packScreen{step: "review", current: "old", review: p}}
	key := func(k rune) tea.Cmd { n, c := m.Update(tea.KeyPressMsg{Code: k}); m = n.(liveModel); return c }
	if key(tea.KeyEnter) != nil || m.busy {
		t.Fatal("EULA")
	}
	key('e')
	m.width = 40
	if key(tea.KeyEnter) != nil {
		t.Fatal("hidden")
	}
	m.width = 64
	if key(tea.KeyEnter) == nil || !m.busy || m.pending != "update" || key(tea.KeyEnter) != nil {
		t.Fatal("duplicate")
	}
}

func TestPackJavaToggle(t *testing.T) {
	p := &instances.Proposal{Hash: strings.Repeat("a", 64), Java: instances.JavaPlan{Recommended: 17, DefaultMajor: 21, Suggested: &instances.JavaCandidate{Major: 17, Selector: "17"}, Available: []instances.JavaCandidate{{Major: 17, Selector: "17"}}}}
	p.SelectSuggested()
	m := liveModel{width: 64, height: 17, pack: packScreen{step: "review", review: p}}
	if !strings.Contains(m.View().Content, "Java 17 | recomendado 17") {
		t.Fatal(m.View().Content)
	}
	key := func() { n, _ := m.Update(tea.KeyPressMsg{Code: 'j'}); m = n.(liveModel) }
	key()
	if p.Spec.JavaMajor != 0 {
		t.Fatal("default not restored")
	}
	key()
	if p.Spec.JavaMajor != 17 {
		t.Fatal("not selected")
	}
	m.pack.current = "old"
	key()
	if p.Spec.JavaMajor != 17 {
		t.Fatal("update changed Java")
	}
}
