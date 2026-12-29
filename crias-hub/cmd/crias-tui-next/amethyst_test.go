package main

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestLiveMouseGuards(t *testing.T) {
	t.Setenv("HUB_UI", "")
	t.Setenv("HUB_MOUSE", "1")
	m := liveModel{width: 64, height: 17, fleet: instances.Demo().Fleet, index: 1}
	send := func(msg tea.Msg) {
		n, cmd := m.Update(msg)
		m = n.(liveModel)
		if cmd != nil || m.busy {
			t.Fatal("mouse executed action")
		}
	}
	click := func(id string) tea.MouseClickMsg {
		for _, r := range m.overview().Regions {
			if r.ID == id {
				return tea.MouseClickMsg{X: r.X, Y: r.Y, Button: tea.MouseLeft}
			}
		}
		t.Fatal(id)
		return tea.MouseClickMsg{}
	}
	power := click("enter")
	send(power)
	send(power)
	if m.pending != "start" || !strings.Contains(m.View().Content, "Salvar e parar") {
		t.Fatal(m.pending)
	}
	send(tea.MouseClickMsg{Button: tea.MouseRight})
	if m.pending != "" {
		t.Fatal("cancel")
	}
	send(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if m.index != 2 {
		t.Fatal("wheel")
	}
	send(click("tab"))
	if m.menu == nil {
		t.Fatal("actions")
	}
	send(tea.MouseClickMsg{X: 3, Y: 6, Button: tea.MouseLeft})
	if m.pending != "backup" || m.menu != nil {
		t.Fatal("backup")
	}
	send(tea.WindowSizeMsg{Width: 30, Height: 8})
	send(power)
	if m.pending != "" {
		t.Fatal("hidden confirmation")
	}
}

func TestSubpanelPointer(t *testing.T) {
	t.Setenv("HUB_UI", "")
	t.Setenv("HUB_MOUSE", "1")
	m := liveModel{width: 64, height: 17, fleet: instances.Demo().Fleet}
	m.fleet.Running = nil
	send := func(msg tea.Msg) {
		n, cmd := m.Update(msg)
		m = n.(liveModel)
		if cmd != nil || m.busy {
			t.Fatal("unexpected action", msg)
		}
	}
	click := func(id string) tea.MouseClickMsg {
		f, ok := m.subframe()
		if !ok {
			t.Fatal("missing frame")
		}
		for _, r := range f.Regions {
			if r.ID == id {
				return tea.MouseClickMsg{X: r.X, Y: r.Y, Button: tea.MouseLeft}
			}
		}
		t.Fatalf("missing button %s", id)
		return tea.MouseClickMsg{}
	}
	right := tea.MouseClickMsg{Button: tea.MouseRight}
	send(tea.KeyPressMsg{Code: 'e'})
	send(click("1"))
	send(click("clear"))
	if m.edit.cursor != 1 || m.edit.fields[1] != "" {
		t.Fatal(m.edit)
	}
	send(right)
	if m.edit.mode != "" {
		t.Fatal("cancel")
	}
	m.edit = openSettings("j", m.fleet.Servers[0])
	m.edit.fields = [4]string{"10", "6", "4", "easy"}
	send(click("hard"))
	review := click("review")
	send(review)
	send(review)
	if !m.edit.reviewing || m.edit.fields[3] != "hard" || !strings.Contains(m.View().Content, "Enter cria backup") {
		t.Fatal(m.View().Content)
	}
	send(right)
	m.panel = panel{kind: "logs", output: "older\nnewer\n"}
	send(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if m.panel.offset != 1 {
		t.Fatal("scroll")
	}
	send(click("end"))
	if m.panel.offset != 0 {
		t.Fatal("follow")
	}
	send(click("back"))
	for _, kind := range []string{"console", "restaurar"} {
		m.panel = panel{kind: kind, keys: []string{"old", "new"}, input: "list"}
		if kind == "restaurar" {
			send(click("down"))
			if m.panel.offset != 1 {
				t.Fatal("backup")
			}
		}
		review = click("review")
		send(review)
		send(review)
		if !m.panel.confirm {
			t.Fatal(kind)
		}
		send(right)
		if m.panel.confirm {
			t.Fatal("cancel review")
		}
		send(right)
		if m.panel.kind != "" {
			t.Fatal("close")
		}
	}
}
func TestSubpanelLayout(t *testing.T) {
	for _, width := range []int{64, 80, 132} {
		m := liveModel{width: width, height: 17, fleet: instances.Demo().Fleet, color: true}
		for _, mode := range []string{"j", "e", "a", "p", "logs", "console", "restaurar"} {
			m.edit = settings{}
			m.panel = panel{}
			if len(mode) == 1 {
				m.edit = openSettings(mode, m.fleet.Servers[0])
			} else {
				m.panel = panel{kind: mode, keys: []string{"token"}, output: strings.Repeat("sample\n", 50)}
			}
			for _, confirm := range []bool{false, true} {
				m.edit.reviewing = confirm
				m.panel.confirm = confirm
				f, ok := m.subframe()
				if !ok && mode == "p" && confirm {
					continue
				}
				if !ok || len(f.Lines) >= m.height {
					t.Fatal(mode, len(f.Lines))
				}
				for _, line := range f.Lines {
					if ansi.StringWidth(line) >= width {
						t.Fatal(mode, line)
					}
				}
				for _, r := range f.Regions {
					if strings.Contains(f.Lines[r.Y], "…") {
						t.Fatal("clipped control", mode, f.Lines[r.Y])
					}
					if f.Hit(r.X+r.Width, r.Y) != "" {
						t.Fatal("gap", r)
					}
				}
			}
		}
	}
}
