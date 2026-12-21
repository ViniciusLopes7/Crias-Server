package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestApplyFleet(t *testing.T) {
	root := filepath.Join(t.TempDir(), "private")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	writeFixture := func(path string, b []byte) error { return os.WriteFile(path, b, 0600) }
	a := instances.Server{ID: "alpha", Name: "Alpha", World: "world", Game: 25565, Query: 25565, Voice: 24454, RCON: 25575, Heap: 1024, Limit: 2048, CPU: 150}
	b := a
	b.ID = "beta"
	b.Game++
	b.Voice++
	b.RCON++
	b.Query++
	budget := instances.Budget{Memory: 4096, CPU: 300, FreeDisk: 2048}
	apply := func(servers ...instances.Server) error { return applyFleet(root, servers, budget) }
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	reject := func(e error) {
		t.Helper()
		if e == nil {
			t.Fatal("accepted unsafe change")
		}
	}
	ok(apply(a))
	world := filepath.Join(root, a.Root(), "world")
	ok(os.Mkdir(world, 0700))
	ok(os.WriteFile(filepath.Join(world, "level.dat"), []byte("save"), 0600))
	ok(os.WriteFile(filepath.Join(root, a.Root(), "server.properties"), []byte("custom"), 0600))
	ok(os.WriteFile(filepath.Join(root, a.Backup(), "copy"), []byte("backup"), 0600))
	before, e := treeID(filepath.Join(root, a.Root()), false)
	ok(e)
	reject(apply(b))
	changed := a
	changed.Game = 25580
	reject(apply(changed))
	conflict := b
	conflict.Game = a.Game
	reject(apply(a, conflict))
	outside := t.TempDir()
	ok(os.Symlink(outside, filepath.Join(root, b.Root())))
	reject(apply(a, b))
	ok(os.Remove(filepath.Join(root, b.Root())))
	// Simulate interruption after publishing one file, before catalog commit.
	data, e := json.Marshal([]instances.Server{a, b})
	ok(e)
	ok(writeFixture(filepath.Join(root, ".fleet-pending.json"), data))
	unit := filepath.Join(root, "etc/systemd/system", b.Unit())
	ok(writeFixture(unit, []byte("unrelated")))
	reject(apply(a))
	reject(apply(a, b))
	ok(os.Remove(unit))
	ok(writeFixture(unit, []byte(b.UnitText())))
	ok(apply(b, a))
	after, e := treeID(filepath.Join(root, a.Root()), false)
	ok(e)
	if before != after {
		t.Fatal("changed existing game")
	}
	backup, e := os.ReadFile(filepath.Join(root, a.Backup(), "copy"))
	ok(e)
	if string(backup) != "backup" {
		t.Fatal("changed backup")
	}
	if _, e = os.Lstat(filepath.Join(root, ".fleet-pending.json")); !os.IsNotExist(e) {
		t.Fatal("journal")
	}
	id, e := treeID(root, false)
	ok(e)
	ok(apply(a, b))
	repeat, e := treeID(root, false)
	ok(e)
	if id != repeat {
		t.Fatal("not idempotent")
	}
}
