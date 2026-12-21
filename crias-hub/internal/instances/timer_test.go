package instances

import (
	"strings"
	"testing"
)

func TestTimer(t *testing.T) {
	s := Server{ID: "alpha", Name: "Alpha", World: "world", Game: 25565, RCON: 25575, Voice: 24454, Query: 25565, Heap: 1024, Limit: 2048, CPU: 150}
	files, e := BackupFiles([]Server{s}, 90, 3)
	if e != nil || len(files) != 2 {
		t.Fatal(e)
	}
	for _, v := range []string{"Requisite=minecraft@alpha.service", "User=mc-alpha", "-port 25575", "-keep 3", "ExecStopPost=", "backup-resume", "StateDirectory=crias-backups/alpha"} {
		if !strings.Contains(files["crias-backup-alpha.service"], v) {
			t.Fatal(v)
		}
	}
	if !strings.Contains(files["crias-backup-alpha.timer"], "OnUnitInactiveSec=90min") {
		t.Fatal(files)
	}
	b := s
	b.ID = "beta"
	b.Game++
	if _, e = BackupFiles([]Server{s, b}, 90, 3); e == nil {
		t.Fatal("duplicate RCON")
	}
	if _, e = BackupFiles([]Server{s}, 0, 3); e == nil {
		t.Fatal("interval")
	}
}
