package main

import (
	"strings"
	"testing"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/systembus"
)

func TestBackupPanel(t *testing.T) {
	m := liveModel{services: true, width: 64, height: 17, index: 1, fleet: instances.Fleet{Servers: []instances.Server{{ID: "alpha"}, {ID: "beta"}}}}
	model, cmd := m.serviceKey("v")
	m = model.(liveModel)
	if cmd == nil || !m.busy {
		t.Fatal("missing query")
	}
	model, _ = m.Update(backupResult{open: true, rows: []systembus.UnitReport{{Unit: "crias-backup-beta.timer", Active: "active", Sub: "waiting"}}})
	m = model.(liveModel)
	v := m.View().Content
	if m.busy || !strings.Contains(v, "active/waiting") || strings.Contains(v, "alpha") {
		t.Fatal(v)
	}
	model, cmd = m.serviceKey("r")
	if cmd != nil || model.(liveModel).pending != "" {
		t.Fatal("restart")
	}
	model, _ = m.serviceKey("esc")
	if model.(liveModel).backupPanel.open || !model.(liveModel).services {
		t.Fatal("back")
	}
}
