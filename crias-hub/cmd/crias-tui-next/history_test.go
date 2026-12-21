package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"strings"
	"testing"
)

func TestGraph(t *testing.T) {
	m := liveModel{width: 64, height: 17, fleet: instances.Demo().Fleet, state: &liveState{java: &instances.Java{}}}
	key := func(r rune) { n, _ := m.Update(tea.KeyPressMsg{Code: r}); m = n.(liveModel) }
	key('g')
	if m.graph {
		t.Fatal("opt-in")
	}
	key('t')
	key('g')
	if !m.graph {
		t.Fatal("graph")
	}
	cpu := 180.0
	m.readings = []instances.Reading{{Usage: instances.Usage{PID: 1, CPUPercent: &cpu, Alert: "CPU", RSSBytes: 512 << 20}}}
	if v := m.View().Content; !strings.Contains(v, "ALERTA | CPU") || !strings.Contains(v, "512.0") {
		t.Fatal(v)
	}
	key(tea.KeyEsc)
	if m.graph || !m.telemetry {
		t.Fatal("return")
	}
}
