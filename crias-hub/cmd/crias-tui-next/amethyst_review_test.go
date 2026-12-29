package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestMessageReviewIsReadOnly(t *testing.T) {
	t.Setenv("HUB_UI", "amethyst")
	t.Setenv("HUB_MOUSE", "1")
	m := liveModel{width: 64, height: 17, fleet: instances.Demo().Fleet, msg: strings.Repeat("caminho/", 180) + "\nFINAL"}
	send := func(v tea.Msg) {
		n, cmd := m.Update(v)
		m = n.(liveModel)
		if cmd != nil || m.busy || m.pending != "" {
			t.Fatal("unexpected operation")
		}
	}
	for _, b := range m.overview().Regions {
		if b.ID == "message" {
			send(tea.MouseClickMsg{X: b.X, Y: b.Y, Button: tea.MouseLeft})
		}
	}
	if m.message == nil {
		t.Fatal("click")
	}
	send(tea.KeyPressMsg{Code: tea.KeyEnter})
	send(tea.KeyPressMsg{Code: tea.KeyEnd})
	if !strings.Contains(m.View().Content, "FINAL") {
		t.Fatal("last line")
	}
	send(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.message != nil {
		t.Fatal("esc")
	}
	send(tea.KeyPressMsg{Code: tea.KeyF8})
	if m.message == nil {
		t.Fatal("f8")
	}
}
