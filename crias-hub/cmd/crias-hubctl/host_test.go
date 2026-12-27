package main

import (
	"slices"
	"testing"
)

func TestHostPlan(t *testing.T) {
	for version, want := range map[string]int{"1.16.5": 8, "1.17": 16, "1.18": 17, "1.20.1": 17, "1.20.4": 17, "1.20.5": 21, "1.21": 21, "26.3": 25} {
		p, e := dependencies([]string{"-game", "minecraft", "-version", version, "-monitor", "-ssh", "-tailscale"})
		if e != nil || p.Java != want || !slices.Contains(p.Packages, "logrotate") || !slices.Contains(p.Packages, "tailscale") {
			t.Fatal(version, p, e)
		}
	}
	for _, args := range [][]string{{}, {"-game", "minecraft", "-version", "latest"}, {"-game", "minecraft", "-version", "1.20", "-tmodloader"}, {"-game", "terraria", "-version", "26.3"}} {
		if _, e := dependencies(args); e == nil {
			t.Fatal(args)
		}
	}
	p, e := dependencies([]string{"-game", "terraria", "-tmodloader"})
	if e != nil || p.Java != 0 || !slices.Contains(p.Packages, "icu") || p.Missing != nil {
		t.Fatal(p, e)
	}
	p.inventory("curl\njq\n")
	if slices.Contains(p.Missing, "curl") || len(p.Missing) != len(p.Packages)-1 {
		t.Fatal(p)
	}
}

func TestArchExitCodes(t *testing.T) {
	for code := 1; code <= 3; code++ {
		if emptyResult("/usr/bin/checkupdates", code) != (code == 2) || emptyResult("/usr/bin/pacman", code) != (code == 1) {
			t.Fatal(code)
		}
	}
}

func TestMinimalPackages(t *testing.T) {
	p, e := dependencies([]string{"-game", "minecraft", "-version", "1.20.1"})
	if e != nil || !slices.Equal(p.Packages, []string{"ca-certificates", "curl", "jdk17-openjdk", "logrotate"}) {
		t.Fatal(p, e)
	}
	p, e = dependencies([]string{"-game", "terraria", "-tools", "-monitor", "-zram"})
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []string{"zram-generator", "cpupower", "htop", "nano", "jq", "ncdu"} {
		if !slices.Contains(p.Packages, v) {
			t.Fatal(v)
		}
	}
}
