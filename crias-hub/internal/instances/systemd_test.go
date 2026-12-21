package instances

import (
	"strings"
	"testing"
)

func TestServiceProfile(t *testing.T) {
	s := Server{ID: "alpha", Name: "Alpha", World: "world", Game: 25565, RCON: 25575, Voice: 24454, Query: 25565, Heap: 1024, Limit: 2048, CPU: 150, JavaMajor: 21, JavaLayout: "debian-amd64"}
	target, e := s.launchTarget()
	if e != nil || target.MemoryBytes != 2147483648 || target.CPUQuotaUSec != 1500000 || target.Args[0] != "/usr/lib/jvm/java-21-openjdk-amd64/bin/java" {
		t.Fatal(target, e)
	}
	for _, want := range []string{"ExecStart=" + strings.Join(target.Args, " ") + "\n", "MemoryMax=2048M", "CPUQuota=150%", "-Xmx1024M"} {
		if !strings.Contains(s.UnitText(), want) {
			t.Fatal(want, s.UnitText())
		}
	}
	s.Limit = 300
	if _, err := s.launchTarget(); err == nil {
		t.Fatal("invalid memory")
	}
}
