package main

import (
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
