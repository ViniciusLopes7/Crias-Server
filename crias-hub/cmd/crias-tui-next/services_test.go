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

func TestServicePointerGuards(t *testing.T) {
	t.Setenv("HUB_UI", "")
	t.Setenv("HUB_MOUSE", "1")
	m := liveModel{services: true, width: 64, height: 17, fleet: instances.Demo().Fleet}
	m.fleet.Running = nil
	for _, s := range m.fleet.Servers {
		m.units = append(m.units, systembus.UnitReport{Unit: s.Unit(), Load: "loaded", Active: "active", Sub: "running"})
	}
	click := func(id string) tea.MouseClickMsg {
		f, ok := m.subframe()
		if !ok || len(f.Lines) >= m.height {
			t.Fatal(f.Lines)
		}
		for _, r := range f.Regions {
			if r.ID == id {
				return tea.MouseClickMsg{X: r.X, Y: r.Y, Button: tea.MouseLeft}
			}
		}
		t.Fatal(id)
		return tea.MouseClickMsg{}
	}
	send := func(msg tea.Msg) {
		next, cmd := m.Update(msg)
		m = next.(liveModel)
		if cmd != nil || m.busy {
			t.Fatal("unexpected execution")
		}
	}
	send(click("down"))
	if m.index != 1 {
		t.Fatal("wrong target")
	}
	restart := click("r")
	send(restart)
	send(restart)
	if m.pending != "restart" || !strings.Contains(m.View().Content, m.units[1].Unit) {
		t.Fatal("missing review")
	}
	send(click("back"))
	if m.pending != "" || !m.services {
		t.Fatal("cancel")
	}
	m.units[1].Unit = "other.service"
	send(tea.KeyPressMsg{Code: 'p'})
	if m.pending != "" {
		t.Fatal("wrong unit accepted")
	}
	m.logs = logView{mode: "boot", lines: strings.Split(strings.Repeat("line\n", 24), "\n")}
	send(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if m.logs.offset != 1 || m.index != 1 {
		t.Fatal("scroll changed target")
	}
	send(click("back"))
	send(tea.MouseClickMsg{Button: tea.MouseRight})
	if m.services {
		t.Fatal("right click")
	}
}
