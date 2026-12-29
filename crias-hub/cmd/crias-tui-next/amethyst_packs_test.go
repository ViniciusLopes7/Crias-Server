package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/charmbracelet/x/ansi"
)

func packClick(t *testing.T, m liveModel, id string) tea.MouseClickMsg {
	t.Helper()
	f, ok := m.subframe()
	if !ok {
		t.Fatal("no frame", m.pack.step)
	}
	for _, r := range f.Regions {
		if r.ID == id {
			return tea.MouseClickMsg{Button: tea.MouseLeft, X: r.X, Y: r.Y}
		}
	}
	t.Fatal("missing control", id, m.View().Content)
	return tea.MouseClickMsg{}
}

func TestPackWizardPointerAndPaste(t *testing.T) {
	t.Setenv("HUB_UI", "")
	t.Setenv("HUB_MOUSE", "1")
	m := liveModel{width: 64, height: 17, fleet: instances.Demo().Fleet}
	m.fleet.Running = nil
	m.pack = packScreen{step: "file", spec: m.fleet.Servers[0]}
	send := func(msg tea.Msg) {
		next, cmd := m.Update(msg)
		m = next.(liveModel)
		if cmd != nil || m.busy {
			t.Fatal("unexpected command", msg)
		}
	}
	click := func(id string) { send(packClick(t, m, id)) }
	send(tea.PasteMsg{Content: "/home/teste/pacote local.mrpack"})
	click("optional")
	click("src2")
	send(tea.PasteMsg{Content: "1.21.1"})
	click("src4")
	click("advanced")
	click("1")
	click("right")
	if m.pack.spec.Heap != m.fleet.Servers[0].Heap+256 {
		t.Fatal("heap")
	}
	click("next")
	if m.pack.input != "1.21.1" || m.pack.source != 4 {
		t.Fatal("base lost")
	}
	click("src0")
	if !m.pack.optional || m.pack.input != "/home/teste/pacote local.mrpack" {
		t.Fatal("source lost")
	}
	click("erase")
	for _, s := range []string{"a\nb", "x\x1b", strings.Repeat("a", 4097)} {
		send(tea.PasteMsg{Content: s})
	}
	if m.pack.input != "" {
		t.Fatal("accepted invalid paste")
	}
	ev := packClick(t, m, "optional")
	t.Setenv("HUB_MOUSE", "0")
	send(ev)
	if !m.pack.optional {
		t.Fatal("mouse disabled")
	}
	t.Setenv("HUB_MOUSE", "1")
	send(tea.WindowSizeMsg{Width: 30, Height: 9})
	send(ev)
	send(tea.PasteMsg{Content: "hidden"})
	if !m.pack.optional || m.pack.input != "" {
		t.Fatal("hidden controls")
	}
}

func TestPackReviewReports(t *testing.T) {
	t.Setenv("HUB_UI", "")
	t.Setenv("HUB_MOUSE", "1")
	p := &instances.Proposal{Hash: strings.Repeat("a", 64), Current: "old", Accept: true}
	m := liveModel{width: 64, height: 17, pack: packScreen{step: "review", current: "old", review: p, plan: packPlan{base: strings.Repeat("b", 64), details: []string{strings.Repeat("caminho/", 160) + "final.toml"}}}}
	send := func(msg tea.Msg) {
		next, cmd := m.Update(msg)
		m = next.(liveModel)
		if cmd != nil || m.busy {
			t.Fatal("unexpected commit")
		}
	}
	click := func(id string) { send(packClick(t, m, id)) }
	check := func() {
		view := m.View().Content
		if strings.Count(view, "\n") >= m.height-1 {
			t.Fatal(view)
		}
		for _, l := range strings.Split(view, "\n") {
			if ansi.StringWidth(l) >= m.width {
				t.Fatal(l)
			}
		}
	}
	check()
	for _, needle := range []string{"SHA-256 da distribuição", "EULA", "Enter confirma", "D Mudanças"} {
		if !strings.Contains(m.View().Content, needle) {
			t.Fatal(needle, m.View().Content)
		}
	}
	click("details")
	send(tea.KeyPressMsg{Code: tea.KeyEnter})
	send(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if m.pack.offset != 1 {
		t.Fatal(m.pack.offset)
	}
	click("pgdown")
	check()
	if !strings.Contains(m.View().Content, "final.toml") {
		t.Fatal("path clipped", m.View().Content)
	}
	send(tea.WindowSizeMsg{Width: 112, Height: 26})
	check()
	if m.pack.offset != 0 {
		t.Fatal("resize")
	}
	click("back")
	if m.pack.step != "review" || !m.pack.review.Accept {
		t.Fatal("review lost")
	}
	send(tea.PasteMsg{Content: "e\r"})
	send(tea.MouseClickMsg{Button: tea.MouseRight})
	if m.pack.step != "" {
		t.Fatal("cancel")
	}
}

func TestPackVersionActions(t *testing.T) {
	t.Setenv("HUB_UI", "")
	t.Setenv("HUB_MOUSE", "1")
	f := instances.Demo().Fleet
	f.Running = nil
	s := f.Servers[0]
	e := &instances.Entry{Current: "active", Rollback: "snapshot", Server: s}
	store := &instances.Store{Entries: map[string]*instances.Entry{s.ID: e}}
	for _, id := range []string{"rollback", "update"} {
		m := liveModel{width: 64, height: 17, fleet: f, state: &liveState{java: &instances.Java{Store: store}}, pack: packScreen{step: "versions", spec: s}}
		next, cmd := m.Update(packClick(t, m, id))
		m = next.(liveModel)
		if cmd != nil || m.busy {
			t.Fatal("unconfirmed action")
		}
		if id == "rollback" && (m.pending != "rollback" || !strings.Contains(m.View().Content, "mundo")) {
			t.Fatal("rollback warning")
		}
		if id == "update" && (m.pack.step != "file" || m.pack.current != "active") {
			t.Fatal("wrong generation")
		}
	}
}
func TestVersionHistoryAndDiagnosticNavigation(t *testing.T) {
	t.Setenv("HUB_UI", "")
	t.Setenv("HUB_MOUSE", "1")
	f := instances.Demo().Fleet
	f.Running = nil
	s := f.Servers[0]
	e := &instances.Entry{Current: "active", History: []string{"first", "second"}, Server: s}
	store := &instances.Store{Entries: map[string]*instances.Entry{s.ID: e}}
	m := liveModel{width: 64, height: 17, fleet: f, state: &liveState{java: &instances.Java{Store: store}}, pack: packScreen{step: "versions", spec: s}}
	click := func(id string) {
		next, cmd := m.Update(packClick(t, m, id))
		m = next.(liveModel)
		if cmd != nil || m.busy {
			t.Fatal("unexpected action")
		}
	}
	click("history")
	if len(m.pack.lines) != 2 || !strings.Contains(m.pack.lines[0], "second") {
		t.Fatal(m.pack.lines)
	}
	click("back")
	if m.pack.step != "versions" {
		t.Fatal("history")
	}
	click("back")
	m.edit = openSettings("f", s)
	m.edit.checks = []instances.Check{{Name: "Teste", Issue: strings.Repeat("teste ", 175) + "fim"}}
	click("pgdown")
	if !strings.Contains(m.View().Content, "fim") {
		t.Fatal(m.View().Content)
	}
	click("back")
	if !m.showOverview() {
		t.Fatal("diagnostic did not return")
	}
}
