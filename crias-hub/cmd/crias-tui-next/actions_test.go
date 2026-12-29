package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/systembus"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestActionMenuGuards(t *testing.T) {
	m := liveModel{fleet: instances.Demo().Fleet, width: 64, height: 17, index: 1}
	press := func(code rune) {
		v := tea.KeyPressMsg{Code: code}
		if code >= 32 && code < 127 {
			v.Text = string(code)
		}
		next, cmd := m.Update(v)
		m = next.(liveModel)
		if cmd != nil || m.busy {
			t.Fatalf("unexpected execution %v", v)
		}
	}
	press(tea.KeyTab)
	for _, r := range "xyz" {
		press(r)
	}
	press(tea.KeyEnter)
	if m.menu == nil || !strings.Contains(m.View().Content, "Nenhuma ação") {
		t.Fatal(m.View().Content)
	}
	for range 3 {
		press(tea.KeyBackspace)
	}
	press(tea.KeyEnd)
	lines := strings.Split(m.View().Content, "\n")
	if len(lines) > 16 || !strings.Contains(strings.Join(lines, " "), "Diagnóstico de serviços") {
		t.Fatal(lines)
	}
	for _, line := range lines {
		if ansi.StringWidth(line) > 63 {
			t.Fatal(line)
		}
	}
	for _, r := range "criar backup" {
		press(r)
	}
	press(tea.KeyEnter)
	if m.pending != "backup" || m.menu != nil {
		t.Fatal(m.pending)
	}
	press(tea.KeyEsc)
	press(tea.KeyRight)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 32, Height: 10})
	m = next.(liveModel)
	press(tea.KeyEnter)
	if m.menu == nil || m.pending != "" {
		t.Fatal("hidden selection")
	}
	press(tea.KeyEsc)
	m.width, m.height = 80, 24
	press(tea.KeyTab)
	press(tea.KeyEnter)
	if m.pending != "start" || !strings.Contains(m.View().Content, "Salvar e parar") {
		t.Fatal(m.View().Content)
	}
	press(tea.KeyEsc)
	m.services = true
	m.fleet.Running = nil
	m.units = make([]systembus.UnitReport, len(m.fleet.Servers))
	m.units[1] = systembus.UnitReport{Unit: m.fleet.Servers[m.index].Unit(), Load: "loaded", Active: "inactive", Sub: "dead"}
	press(tea.KeyTab)
	for _, r := range "iniciar" {
		press(r)
	}
	press(tea.KeyEnter)
	if m.pending != "start" || !strings.Contains(m.View().Content, "Enter confirma") {
		t.Fatal(m.View().Content)
	}
}

func TestEmptyActionsAndServiceAgendas(t *testing.T) {
	m := liveModel{width: 64, height: 17, menu: &actionMenu{}}
	if len(m.matches()) != 2 {
		t.Fatal(m.matches())
	}
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil || next.(liveModel).pack.step != "id" {
		t.Fatal("first install")
	}
	m.menu = nil
	m.services = true
	m.fleet = instances.Demo().Fleet
	m.backupPanel.open = true
	s := m.fleet.Servers[0]
	for _, name := range backupUnits(s) {
		m.backupPanel.rows = append(m.backupPanel.rows, systembus.UnitReport{Unit: name})
	}
	content := m.View().Content
	for _, label := range []string{"crias-snapshot-" + s.ID + ".timer", "crias-backup-" + s.ID + ".timer", "/archives", "integridade"} {
		if !strings.Contains(content, label) {
			t.Fatal(content)
		}
	}
}
