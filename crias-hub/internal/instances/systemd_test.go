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
	for _, want := range []string{"ExecStart=" + strings.Join(target.Args, " ") + "\n", "KillSignal=SIGINT\nSuccessExitStatus=130\n", "LimitNOFILE=65536", "MemoryMax=2048M", "CPUQuota=150%", "-Xmx1024M"} {
		if !strings.Contains(s.UnitText(), want) {
			t.Fatal(want, s.UnitText())
		}
	}
	s.Limit = 300
	if _, err := s.launchTarget(); err == nil {
		t.Fatal("invalid memory")
	}
}

func TestUnitLaunchMatchesDBus(t *testing.T) {
	s := Demo().Fleet.Servers[0]
	for mode, want := range map[string]string{
		"":                           "-jar server.jar",
		"fabric-loader:1.21:0.16.14": "-jar server.jar",
		"quilt-loader:1.21:0.27.1":   "-jar quilt-server-launch.jar",
		"forge:1.20.1:47.4.28":       "@libraries/net/minecraftforge/forge/1.20.1-47.4.28/unix_args.txt",
		"neoforge:1.21.1:21.1.172":   "@libraries/net/neoforged/neoforge/21.1.172/unix_args.txt",
	} {
		s.UnitLoader = mode
		target, err := s.launchTarget()
		unit := s.UnitText()
		if err != nil || !strings.Contains(unit, "ExecStart="+strings.Join(target.Args, " ")+"\n") || !strings.Contains(unit, want+" nogui\n") {
			t.Fatal(mode, err, unit)
		}
		if strings.HasPrefix(want, "@") && (strings.Contains(unit, "server.jar") || !strings.Contains(unit, "ConditionPathExists="+s.Root()+"/"+want[1:])) {
			t.Fatal(unit)
		}
	}
	for _, bad := range []string{"unknown:1.21:1.0", "forge:1.21:../1.2", "forge:1.20.1:47.4.28\nUser=root", "forge:1.21:1.2 %i", "quilt-loader::1.2", "forge:1.21:1.2:3"} {
		s.UnitLoader = bad
		if _, err := s.launchTarget(); err == nil || s.UnitText() != "" {
			t.Fatal(bad)
		}
	}
	s.JavaMajor = 21
	s.UnitLoader = "forge:1.20.1:47.4.28"
	if s.UnitText() != "" {
		t.Fatal("wrong JVM")
	}
}

func TestRestartUnderPressure(t *testing.T) {
	r := ResourceReport{Hardware: Hardware{MemoryMiB: 2048, CPUPercent: 100}, AvailableMiB: 1100, GameBudgetMiB: 1536}
	s := Server{Limit: 1024, CPU: 100}
	if _, e := serviceAction("start", r, s); e == nil {
		t.Fatal("cold start without margin")
	}
	if op, e := serviceAction("restart", r, s); e != nil || op != "try-restart" {
		t.Fatal(op, e)
	}
	for _, bad := range []Server{{Limit: 1024, CPU: 101}, {Limit: 1537, CPU: 100}} {
		if _, e := serviceAction("restart", r, bad); e == nil {
			t.Fatal("restart outside host limits", bad)
		}
	}
	r.AvailableMiB = 1800
	if op, e := serviceAction("restart", r, s); e != nil || op != "restart" {
		t.Fatal(op, e)
	}
}
