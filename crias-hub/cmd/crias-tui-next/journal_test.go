package main

import (
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"strings"
	"testing"
)

func TestJournalPanel(t *testing.T) {
	m := liveModel{width: 64, height: 17, services: true, fleet: instances.Fleet{Servers: []instances.Server{{ID: "alpha"}, {ID: "beta"}}}}
	model, cmd := m.serviceKey("e")
	m = model.(liveModel)
	if !m.busy || cmd == nil || m.logs.mode != "alerts" {
		t.Fatal(m)
	}
	model, _ = m.Update(logView{mode: "alerts", lines: strings.Split(strings.Repeat("row\n", 30)+"last", "\n")})
	m = model.(liveModel)
	if m.busy || !strings.Contains(m.View().Content, "last") {
		t.Fatal(m)
	}
	model, _ = m.serviceKey("up")
	m = model.(liveModel)
	if m.index != 0 || strings.Contains(m.View().Content, "last") {
		t.Fatal(m)
	}
	model, _ = m.serviceKey("r")
	if model.(liveModel).pending != "" {
		t.Fatal("restart")
	}
	model, _ = m.serviceKey("esc")
	if model.(liveModel).logs.mode != "" || !model.(liveModel).services {
		t.Fatal("esc")
	}
	var b logTail
	b.Write([]byte(strings.Repeat("x", 90000)))
	b.Write([]byte("end"))
	if len(b) != 32768 || !strings.HasSuffix(string(b), "end") {
		t.Fatal(len(b))
	}
}
