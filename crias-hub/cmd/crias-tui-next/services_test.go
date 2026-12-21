package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/systembus"
	"strings"
	"testing"
)

func TestHostPanel(t *testing.T) {
	m := liveModel{fleet: instances.Demo().Fleet, width: 64, height: 17}
	key := func(k rune) tea.Cmd { n, c := m.Update(tea.KeyPressMsg{Code: k}); m = n.(liveModel); return c }
	send := func(msg tea.Msg) { n, _ := m.Update(msg); m = n.(liveModel) }
	if key('s') == nil || !m.services || !m.busy {
		t.Fatal("consulta")
	}
	rows := []systembus.UnitReport{}
	for _, s := range m.fleet.Servers {
		rows = append(rows, systembus.UnitReport{Unit: s.Unit(), Load: "loaded", Active: "active", Sub: "running"})
	}
	send(serviceResult{rows: rows})
	key('p')
	if m.pending != "" {
		t.Fatal("JVM local")
	}
	m.fleet.Running = nil
	key('a')
	if m.pending != "" {
		t.Fatal("duplicado")
	}
	key('r')
	if m.pending != "restart" || !strings.Contains(m.View().Content, "Reiniciar "+rows[0].Unit) {
		t.Fatal(m.View().Content)
	}
	changed := append([]systembus.UnitReport(nil), rows...)
	changed[0].Active = "inactive"
	if !m.currentTarget(rows) || m.currentTarget(changed) || m.currentTarget(nil) {
		t.Fatal("estado desatualizado")
	}
	key(tea.KeyEsc)
	if !m.services || m.pending != "" {
		t.Fatal("cancelar")
	}
	key('p')
	send(tea.WindowSizeMsg{Width: 42, Height: 10})
	if key(tea.KeyEnter) != nil || m.pending != "" {
		t.Fatal("confirmação oculta")
	}
	send(tea.WindowSizeMsg{Width: 64, Height: 17})
	key(tea.KeyDown)
	key('p')
	if !strings.Contains(m.View().Content, "Parar "+rows[1].Unit) || key(tea.KeyEnter) == nil || key(tea.KeyEnter) != nil {
		t.Fatal("duplicação")
	}
	send(serviceResult{message: "offline"})
	key('p')
	if m.pending != "" {
		t.Fatal("offline")
	}
	key(tea.KeyEsc)
	if m.services {
		t.Fatal("voltar")
	}
	m.services = true
	m.hostOnly = true
	if m.Init() == nil || key(tea.KeyEsc) == nil {
		t.Fatal("modo host")
	}
}
