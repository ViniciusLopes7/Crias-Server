package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestSessionExitReview(t *testing.T) {
	t.Setenv("HUB_MOUSE", "1")
	t.Setenv("HUB_UI", "")
	finished := make(chan struct{})
	for _, size := range [][2]int{{64, 17}, {32, 8}} {
		m := picker{finished: finished, keyboardCommit: true, width: size[0], height: size[1], items: numbered("Console", "Jogadores", "Salvar", "Aviso", "Comando", "Parar", "Reiniciar")}
		send := func(msg tea.Msg) tea.Cmd { next, cmd := m.Update(msg); m = next.(picker); return cmd }
		esc := tea.KeyPressMsg{Code: tea.KeyEsc}
		enter := tea.KeyPressMsg{Code: tea.KeyEnter}
		if send(esc) != nil || m.stopping != "6" || !strings.Contains(m.View().Content, "Salvar e parar") {
			t.Fatal("Esc stopped game")
		}
		if send(esc) != nil || m.stopping != "" {
			t.Fatal("cancel")
		}
		m.index = 6
		if send(enter) != nil || m.stopping != "7" {
			t.Fatal("restart guard")
		}
		if send(tea.MouseClickMsg{X: 4, Y: 4, Button: tea.MouseLeft}) != nil {
			t.Fatal("click committed")
		}
		send(tea.WindowSizeMsg{Width: 20, Height: 5})
		if send(enter) != nil || m.stopping != "" {
			t.Fatal("hidden action")
		}
		send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		if send(esc) != nil || send(enter) == nil || m.answer != "6" {
			t.Fatal("confirm")
		}
	}
	close(finished)
	next, cmd := (picker{finished: finished}).Update(gamePoll{})
	if cmd == nil || next.(picker).answer != "ended" {
		t.Fatal("missed process exit")
	}
}

func TestGroupedMenuAlignment(t *testing.T) {
	t.Setenv("HUB_MOUSE", "1")
	t.Setenv("HUB_UI", "")
	m := picker{width: 64, height: 17, sections: []menuSection{{0, "Servidor"}, {4, "Automação"}, {8, "Cópias"}}, items: numbered(strings.Fields("a b c d e f g h i j k l m n")...)}
	f := m.frame()
	if len(f.Lines) >= m.height {
		t.Fatal("height")
	}
	for _, l := range f.Lines {
		if ansi.StringWidth(l) >= m.width {
			t.Fatal(l)
		}
	}
	for i, r := range f.Regions[:len(m.items)] {
		n, cmd := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: r.X, Y: r.Y})
		if cmd == nil || n.(picker).answer != m.items[i].key {
			t.Fatal(r)
		}
	}
	if _, cmd := m.Update(tea.MouseClickMsg{X: 31, Y: 3, Button: tea.MouseLeft}); cmd != nil {
		t.Fatal("gap")
	}
}
