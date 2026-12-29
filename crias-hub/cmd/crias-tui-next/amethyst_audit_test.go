package main

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/app"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/metrics"
	"github.com/charmbracelet/x/ansi"
)

func auditFrame(t *testing.T, f amethyst.Frame, w, h int) {
	t.Helper()
	if len(f.Lines) >= h {
		t.Fatal("height", h, f.Lines)
	}
	for _, l := range f.Lines {
		if ansi.StringWidth(l) != f.Width || f.Width >= w || !f.Color && strings.Contains(l, "\x1b") {
			t.Fatal(w, h, l)
		}
	}
	for _, r := range f.Regions {
		if strings.Contains(f.Lines[r.Y], "…") || f.Hit(r.X, r.Y) != r.ID || f.Hit(r.X+r.Width-1, r.Y) != r.ID || f.Hit(r.X+r.Width, r.Y) != "" {
			t.Fatal(r, f.Lines[r.Y])
		}
	}
}

func TestAmethystVisualMatrix(t *testing.T) {
	for _, size := range [][2]int{{64, 17}, {65, 18}, {79, 20}, {80, 24}, {100, 30}, {112, 32}, {160, 40}} {
		w, h := size[0], size[1]
		for _, color := range []bool{true, false} {
			m := liveModel{width: w, height: h, fleet: instances.Demo().Fleet, color: color, telemetry: true}
			check := func(f amethyst.Frame) { t.Helper(); auditFrame(t, f, w, h) }
			check(m.overview())
			check(m.progressFrame())
			m.menu = &actionMenu{}
			check(m.actionsFrame())
			m.menu = nil
			sub := func(v liveModel) {
				t.Helper()
				f, ok := v.subframe()
				if !ok {
					t.Fatal("missing panel")
				}
				check(f)
			}
			v := m
			v.help = true
			sub(v)
			v = m
			v.graph = true
			v.readings = make([]instances.Reading, 60)
			sub(v)
			v = m
			v.pending = "tune"
			sub(v)
			v = m
			v.services = true
			sub(v)
			v.logs = logView{mode: "boot", lines: strings.Split(strings.Repeat("teste\n", 50), "\n")}
			sub(v)
			v.logs = logView{}
			v.backupPanel.open = true
			sub(v)
			for _, step := range []string{"id", "file", "advanced", "details", "history"} {
				v = m
				v.pack = packScreen{step: step, spec: m.fleet.Servers[0]}
				sub(v)
			}
			v = m
			v.edit = openSettings("j", m.fleet.Servers[0])
			v.edit.reviewing = true
			v.edit.fields = [4]string{"12", "10", "6", "hard"}
			sub(v)
			mon := model{state: app.New().Resize(w, h), snapshot: &metrics.Snapshot{}, color: color}
			mon.monitor.CPU.Count = 1
			mon.monitor.RAM.Count = 1
			for i := range app.Sections() {
				mon.state.Tab = i
				check(mon.monitorFrame())
			}
			mon.state.Tab = 2
			mon.state.Detail = true
			check(mon.monitorFrame())
			mon.state.Overlay = app.OverlayHelp
			check(mon.monitorFrame())
			mon.state.Overlay = app.OverlaySearch
			check(mon.monitorFrame())
		}
	}
}
func TestMonitorPointerNavigation(t *testing.T) {
	t.Setenv("HUB_UI", "amethyst")
	t.Setenv("HUB_MOUSE", "1")
	e := metrics.NewEngine(context.Background(), fstest.MapFS{})
	defer e.Stop()
	snap := e.Snapshot(time.Now())
	m := model{state: app.New().Resize(64, 17), snapshot: &snap, engine: e}
	send := func(msg tea.Msg) {
		n, c := m.Update(msg)
		m = n.(model)
		if c != nil {
			t.Fatal("unexpected command")
		}
	}
	click := func(id string) {
		for _, r := range m.monitorFrame().Regions {
			if r.ID == id {
				send(tea.MouseClickMsg{Button: tea.MouseLeft, X: r.X, Y: r.Y})
				return
			}
		}
		t.Fatal(id)
	}
	click("3")
	click("enter")
	send(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if !m.state.Detail || m.monitor.HardwarePage != 1 {
		t.Fatal(m.state, m.monitor.HardwarePage)
	}
	click("esc")
	click("6")
	click("p")
	if m.monitor.Profile != metrics.Economy {
		t.Fatal("profile")
	}
	click("/")
	click("result0")
	click("h")
	if m.state.Tab != 0 || m.monitor.Window != 5*time.Minute {
		t.Fatal("history")
	}
	t.Setenv("HUB_MOUSE", "0")
	click("3")
	if m.state.Tab != 0 || m.View().MouseMode != tea.MouseModeNone {
		t.Fatal("mouse disabled")
	}
	m.classic = true
	if m.modernMonitor() {
		t.Fatal("classic")
	}
}
func TestLogAndRetentionReview(t *testing.T) {
	t.Setenv("HUB_UI", "amethyst")
	t.Setenv("HUB_MOUSE", "1")
	m := liveModel{width: 64, height: 17, fleet: instances.Demo().Fleet}
	send := func(msg tea.Msg) {
		n, c := m.Update(msg)
		m = n.(liveModel)
		if c != nil || m.busy {
			t.Fatal("unexpected action")
		}
	}
	long := strings.Repeat("log", 400) + "FINAL"
	for _, system := range []bool{false, true} {
		if system {
			m.services = true
			m.logs = logView{mode: "recent", lines: []string{long}}
		} else {
			m.panel = panel{kind: "logs", output: "one\n" + long}
			send(tea.KeyPressMsg{Code: tea.KeyUp})
			if m.panel.offset != 1 {
				t.Fatal("no trailing newline")
			}
		}
		send(packClick(t, m, "message"))
		send(tea.KeyPressMsg{Code: tea.KeyEnd})
		if !strings.Contains(m.View().Content, "FINAL") {
			t.Fatal(m.View().Content)
		}
		send(tea.MouseClickMsg{Button: tea.MouseRight})
		m.panel = panel{}
	}
	m.services = false
	m.logs = logView{}
	m.edit = openSettings("p", m.fleet.Servers[0])
	m.edit.reviewing = true
	m.edit.plan = instances.Retention{Confirmation: "token", Remove: make([]instances.StoredCopy, 8)}
	m.edit.typed = "EXCLUIR"
	send(packClick(t, m, "down"))
	send(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if m.edit.offset != 2 || !strings.Contains(m.View().Content, "Exclusão permanente") {
		t.Fatal(m.View().Content)
	}
	send(packClick(t, m, "back"))
	if m.edit.mode != "" {
		t.Fatal("cancel")
	}
}

func TestVersionKeyboardParity(t *testing.T) {
	f := instances.Demo().Fleet
	f.Running = nil
	s := f.Servers[0]
	store := &instances.Store{Entries: map[string]*instances.Entry{s.ID: {Current: "current", Rollback: "backup", Server: s}}}
	for _, key := range []rune{'u', 'v'} {
		m := liveModel{width: 64, height: 17, fleet: f, state: &liveState{java: &instances.Java{Store: store}}, pack: packScreen{step: "versions", spec: s}}
		n, c := m.Update(tea.KeyPressMsg{Code: key})
		m = n.(liveModel)
		if c != nil || m.busy || key == 'u' && m.pack.step != "file" || key == 'v' && m.pending != "rollback" {
			t.Fatal(key, m.pack.step, m.pending)
		}
	}
}
