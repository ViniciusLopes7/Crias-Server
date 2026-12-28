package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"strings"
	"testing"
)

func TestLiveConfirmation(t *testing.T) {
	m := liveModel{fleet: instances.Demo().Fleet, width: 80, height: 24, index: 1}
	key := func(code rune) tea.Cmd {
		next, cmd := m.Update(tea.KeyPressMsg{Code: code})
		m = next.(liveModel)
		return cmd
	}
	if key(tea.KeyEnter) != nil || m.pending != "start" || !strings.Contains(m.View().Content, "Salvar e parar criasrealms") {
		t.Fatal("unsafe switch")
	}
	key(tea.KeyEsc)
	if m.pending != "" || m.busy {
		t.Fatal("cancel")
	}
	key(tea.KeyEnter)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 35, Height: 8})
	m = next.(liveModel)
	if key(tea.KeyEnter) != nil || m.pending != "" {
		t.Fatal("hidden confirmation")
	}
	m.width = 80
	m.height = 24
	key(tea.KeyEnter)
	if key(tea.KeyEnter) == nil || !m.busy {
		t.Fatal("no operation")
	}
	if key(tea.KeyEnter) != nil {
		t.Fatal("repeated operation")
	}
}

func TestConsoleConfirmationAndIsolation(t *testing.T) {
	m := liveModel{fleet: instances.Demo().Fleet, width: 80, height: 24, panel: panel{kind: "console"}}
	key := func(code rune, text string) tea.Cmd {
		next, cmd := m.Update(tea.KeyPressMsg{Code: code, Text: text})
		m = next.(liveModel)
		return cmd
	}
	for _, r := range "quit" {
		key(r, string(r))
	}
	key(tea.KeyDown, "")
	if m.index != 0 || m.panel.input != "quit" {
		t.Fatal("shortcut escaped console")
	}
	key('x', "x\nstop")
	if m.panel.input != "quit" {
		t.Fatal("control sequence")
	}
	if key(tea.KeyEnter, "") != nil || !m.panel.confirm {
		t.Fatal("sent before confirmation")
	}
	next, _ := m.Update(tea.WindowSizeMsg{Width: 64, Height: 17})
	m = next.(liveModel)
	if m.panel.confirm {
		t.Fatal("resize kept confirmation")
	}
	key(tea.KeyEnter, "")
	if key(tea.KeyEnter, "") == nil || m.pending != "command" {
		t.Fatal("missing command")
	}
}
func TestLogsSanitize(t *testing.T) {
	m := liveModel{fleet: instances.Demo().Fleet, width: 80, height: 24, panel: panel{kind: "logs", output: "\x1b[31mwarn\x07\nlast"}}
	out := m.View().Content
	if strings.ContainsAny(out, "\x1b\x07") || !strings.Contains(out, "last") {
		t.Fatal(out)
	}
}

func TestRollbackReview(t *testing.T) {
	f := instances.Demo().Fleet
	f.Running = nil
	id := f.Servers[0].ID
	entry := &instances.Entry{Current: "v2", Rollback: "v1"}
	j := &instances.Java{Store: &instances.Store{Entries: map[string]*instances.Entry{id: entry}}}
	m := liveModel{fleet: f, state: &liveState{java: j}, width: 64, height: 17}
	key := func(k rune) tea.Cmd { n, c := m.Update(tea.KeyPressMsg{Code: k}); m = n.(liveModel); return c }
	if key('v') != nil || m.pending != "rollback" || m.rollbackFrom != "v2" || !strings.Contains(m.View().Content, "mundo") {
		t.Fatal(m.View().Content)
	}
	key(tea.KeyEsc)
	if m.pending != "" {
		t.Fatal("cancel")
	}
	entry.Rollback = ""
	key('v')
	if m.pending != "" {
		t.Fatal("no backup")
	}
}

func TestUsageToggle(t *testing.T) {
	m := liveModel{width: 64, height: 17, fleet: instances.Demo().Fleet, state: &liveState{java: &instances.Java{}}}
	key := func() { n, _ := m.Update(tea.KeyPressMsg{Code: 't'}); m = n.(liveModel) }
	key()
	cpu := 123.5
	m.usage = map[string]instances.Usage{"criasrealms": {CPUPercent: &cpu, RSSBytes: 3145728}}
	if v := m.View().Content; !strings.Contains(v, "123.5") || !strings.Contains(v, "3.0") || !strings.Contains(v, "RSS MiB") {
		t.Fatal(v)
	}
	key()
	if m.usage != nil || strings.Contains(m.View().Content, "RSS MiB") {
		t.Fatal("disabled")
	}
}

func TestSwitchRequiresVisibleConfirmation(t *testing.T) {
	for _, width := range []int{40, 90} {
		m := liveModel{fleet: instances.Demo().Fleet, index: 1, selectStart: true}
		next, cmd := m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
		m = next.(liveModel)
		if cmd != nil || m.busy || m.selectStart || (m.pending == "start") != (width == 90) {
			t.Fatal(m.pending)
		}
		next, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
		if next.(liveModel).pending != "" {
			t.Fatal("resize must clear confirmation")
		}
	}
}

func TestLiveHelpAndProgress(t *testing.T) {
	m := liveModel{fleet: instances.Demo().Fleet, width: 64, height: 17}
	press := func(key rune, text string) tea.Cmd {
		next, cmd := m.Update(tea.KeyPressMsg{Code: key, Text: text})
		m = next.(liveModel)
		return cmd
	}
	press('?', "?")
	if !m.help || !strings.Contains(m.View().Content, "Ajuda") {
		t.Fatal(m.View().Content)
	}
	if press(tea.KeyEnter, "") != nil || m.pending != "" || m.help {
		t.Fatal("Enter leaked from help")
	}
	press(tea.KeyEnter, "")
	press('?', "?")
	if m.help || m.pending != "" {
		t.Fatal("unexpected confirmation")
	}
	m.busy = true
	next, _ := m.Update(pulse{})
	m = next.(liveModel)
	if !strings.Contains(m.View().Content, "Em andamento") || m.busyTicks != 1 {
		t.Fatal(m.View().Content)
	}
}

func TestSmallHostProfile(t *testing.T) {
	for _, mem := range []int{1024, 1536, 2048, 4096} {
		s := fitProfile(instances.Server{Limit: 2048, Heap: 1024, CPU: 150}, instances.Budget{Memory: mem, CPU: 75})
		if s.Limit != min(mem, 2048) || s.Heap < 512 || s.Limit-s.Heap < 512 || s.CPU != 75 {
			t.Fatal(s)
		}
	}
}
