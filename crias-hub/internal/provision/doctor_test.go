package provision

import (
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestLivePorts(t *testing.T) {
	game, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer game.Close()
	voice, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer voice.Close()
	s := instances.Server{ID: "alpha", Game: game.Addr().(*net.TCPAddr).Port, Voice: voice.LocalAddr().(*net.UDPAddr).Port}
	var busy Diagnostics
	busy.probe(s)
	if len(busy.Errors) != 1 || len(busy.Warnings) != 1 || busy.Ports[0].Status != "ocupada" || busy.Ports[1].Status != "ocupada" || busy.Ports[2].Status != "desativada" || busy.Ports[3].Status != "desativada" {
		t.Fatal(busy)
	}
	game.Close()
	voice.Close()
	for i := 0; i < 2; i++ {
		var available Diagnostics
		available.probe(s)
		if available.Ports[0].Status != "livre" || available.Ports[1].Status != "livre" {
			t.Fatal(available)
		}
	}
}

func TestJavaMetadataWithoutExecution(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	java := filepath.Join(root, "bin/java")
	if err := os.WriteFile(java, []byte("not executable code"), 0700); err != nil {
		t.Fatal(err)
	}
	for value, want := range map[string]int{"1.8.0_432": 8, "17.0.2": 17, "21": 21, "unknown": 0} {
		if err := os.WriteFile(filepath.Join(root, "release"), []byte("JAVA_VERSION=\""+value+"\"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := instances.JavaVersion(java)
		if got != want || (err != nil) != (want == 0) {
			t.Fatal(value, got, err)
		}
	}
}

func TestUnsafeFilesBlockWrites(t *testing.T) {
	root := filepath.Join(t.TempDir(), "area")
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s := instances.Server{ID: "alpha", Name: "Alpha", World: "world", Game: 25565, Query: 25565, RCON: 25575, Voice: 24454, Heap: 1024, Limit: 2048, CPU: 100}
	plan := []instances.Server{s}
	budget := instances.Budget{Memory: 4096, CPU: 300, FreeDisk: 4096}
	_, err := Apply(root, plan, budget, nil)
	ok(err)
	plan[0].CPU = 150
	r, err := Sync(root, plan, budget, "")
	ok(err)
	if r.Token == "" {
		t.Fatal(r)
	}
	unit := filepath.Join(root, "etc/systemd/system", s.Unit())
	for _, name := range []string{root, filepath.Dir(unit), unit, filepath.Join(root, catalogFile), filepath.Join(root, s.Backup())} {
		st, e := os.Stat(name)
		ok(e)
		ok(os.Chmod(name, st.Mode().Perm()|0040))
		audit, e := Sync(root, nil, budget, "")
		ok(e)
		if len(audit.Unsafe) != 1 || audit.Token != "" {
			t.Fatal(audit)
		}
		if _, e = Sync(root, plan, budget, r.Token); e == nil {
			t.Fatal("accepted unsafe target", name)
		}
		if _, e = Apply(root, []instances.Server{s}, budget, nil); e == nil {
			t.Fatal("accepted unsafe root", name)
		}
		ok(os.Chmod(name, st.Mode().Perm()))
	}
	ok(os.Link(unit, filepath.Join(root, "alias")))
	audit, e := Sync(root, nil, budget, "")
	ok(e)
	if len(audit.Unsafe) != 1 {
		t.Fatal(audit)
	}
	data, e := os.ReadFile(unit)
	ok(e)
	if string(data) != s.UnitText() {
		t.Fatal("unexpected modification")
	}
}
