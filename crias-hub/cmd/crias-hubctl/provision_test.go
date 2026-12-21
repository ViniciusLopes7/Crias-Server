package main

import (
	"encoding/json"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProvision(t *testing.T) {
	d := t.TempDir()
	a := instances.Server{ID: "alpha", Name: "Alpha", World: "world", Game: 25565, Query: 25565, Voice: 24454, RCON: 25575, Heap: 1024, Limit: 2048, CPU: 150}
	b := a
	b.ID = "beta"
	b.Game++
	b.Query++
	b.Voice++
	b.RCON++
	write := func(name string, s instances.Server) string {
		path := filepath.Join(d, name)
		raw, e := json.Marshal(s)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(path, raw, 0600); e != nil {
			t.Fatal(e)
		}
		return path
	}
	out := filepath.Join(d, "result")
	run := func(s instances.Server, mem, cpu, disk string) error {
		return provision([]string{"-output", out, "-memory", mem, "-cpu", cpu, "-disk", disk, write("a", a), write("b", s)})
	}
	for _, field := range []string{"tcp", "udp", "duplicate", "escape", "memory", "cpu", "disk"} {
		other := b
		mem, cpu, disk := "4096", "300", "1024"
		switch field {
		case "tcp":
			other.Game = a.RCON
		case "udp":
			other.Voice = a.Query
		case "duplicate":
			other.ID = a.ID
		case "escape":
			other.World = "../other"
		case "memory":
			mem = "4095"
		case "cpu":
			cpu = "299"
		case "disk":
			disk = "1023"
		}
		if run(other, mem, cpu, disk) == nil {
			t.Fatal(field)
		}
		if _, e := os.Stat(out); !os.IsNotExist(e) {
			t.Fatal("partial output", field)
		}
	}
	if e := run(b, "4096", "300", "1024"); e != nil {
		t.Fatal(e)
	}
	for _, s := range []instances.Server{a, b} {
		read := func(path string) string {
			raw, e := os.ReadFile(filepath.Join(out, path))
			if e != nil {
				t.Fatal(e)
			}
			return string(raw)
		}
		if read("etc/systemd/system/"+s.Unit()) != s.UnitText() {
			t.Fatal(s.ID)
		}
		props := read(s.Root() + "/server.properties")
		for _, entry := range []string{"server-ip=127.0.0.1", "enable-rcon=false", "enable-query=false"} {
			if !strings.Contains(props, entry) {
				t.Fatal(props)
			}
		}
		if !strings.Contains(read("etc/tmpfiles.d/crias-"+s.ID+".conf"), s.Backup()+" 0700 root root") {
			t.Fatal("backup")
		}
	}
	id, e := treeID(out, false)
	if e != nil {
		t.Fatal(e)
	}
	b.World = "different"
	if run(b, "4096", "300", "1024") == nil {
		t.Fatal("overwrite")
	}
	if after, e := treeID(out, false); e != nil || after != id {
		t.Fatal("changed")
	}
}
