package provision

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestSyncLifecycle(t *testing.T) {
	root := filepath.Join(t.TempDir(), "private")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	reject := func(err error) {
		t.Helper()
		if err == nil {
			t.Fatal("unexpected success")
		}
	}
	read := func(path string) string { t.Helper(); b, e := os.ReadFile(path); ok(e); return string(b) }
	a := instances.Server{ID: "alpha", Name: "Alpha", World: "world", Game: 25565, Query: 25565, Voice: 24454, RCON: 25575, Heap: 1024, Limit: 2048, CPU: 100}
	b := a
	b.ID = "beta"
	b.Game++
	b.Query++
	b.Voice++
	b.RCON++
	budget := instances.Budget{Memory: 8192, CPU: 400, FreeDisk: 4096}
	_, e := Apply(root, []instances.Server{b, a}, budget, nil)
	ok(e)
	path := filepath.Join(root, "etc/systemd/system", a.Unit())
	world := filepath.Join(root, a.Root(), "world/level.dat")
	backup := filepath.Join(root, b.Backup(), "saved")
	ok(os.Mkdir(filepath.Dir(world), 0700))
	for _, file := range []string{world, backup} {
		ok(os.WriteFile(file, []byte("preserve"), 0600))
	}
	next := a
	next.CPU = 120
	next.Game = 25569
	next.Voice = 24490
	plan := []instances.Server{next, b}
	run := func(token string) (Report, error) { return Sync(root, plan, budget, token) }
	renamed, collision := a, a
	renamed.World = "different"
	collision.Game = b.Game
	for _, bad := range []instances.Server{renamed, collision} {
		_, e = Sync(root, []instances.Server{bad, b}, budget, "")
		reject(e)
	}
	_, e = Sync(root, []instances.Server{a}, budget, "")
	reject(e)
	r, e := run("")
	ok(e)
	if len(r.Update) != 3 || len(r.Changes) != 3 || r.Token == "" {
		t.Fatal(r)
	}
	ok(os.Remove(path))
	_, e = run(r.Token)
	reject(e)
	if _, e = os.Lstat(path); !os.IsNotExist(e) {
		t.Fatal("stale token wrote unit")
	}
	audit, e := Sync(root, nil, budget, "")
	ok(e)
	if len(audit.Missing) != 1 {
		t.Fatal(audit)
	}
	ok(os.Symlink(world, path))
	_, e = run("")
	reject(e)
	ok(os.Remove(path))
	// Interrupt after the journal and one file, before catalog publication.
	data, e := json.Marshal(plan)
	ok(e)
	ok(publishFile(filepath.Join(root, syncFile), data))
	ok(publishFile(path, []byte(next.UnitText())))
	_, e = Apply(root, []instances.Server{a, b}, budget, nil)
	reject(e)
	_, e = Sync(root, []instances.Server{a, b}, budget, "")
	reject(e)
	r, e = run("")
	ok(e)
	if !r.Resume || len(r.Update) != 2 {
		t.Fatal(r)
	}
	_, e = run(r.Token)
	ok(e)
	r, e = run("")
	ok(e)
	if r.Changed() || len(r.Conflicts) > 0 {
		t.Fatal(r)
	}
	if read(world) != "preserve" || read(backup) != "preserve" {
		t.Fatal("game modified")
	}
	ok(os.Remove(path))
	r, e = run("")
	ok(e)
	_, e = run(r.Token)
	ok(e)
	if read(path) != next.UnitText() {
		t.Fatal("missing file not repaired")
	}
}

func TestLoaderSync(t *testing.T) {
	root := filepath.Join(t.TempDir(), "provision")
	a := instances.Demo().Fleet.Servers[0]
	budget := instances.Budget{Memory: 16384, CPU: 800, FreeDisk: 8192}
	if _, err := Apply(root, []instances.Server{a}, budget, nil); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "etc/systemd/system", a.Unit())
	world := filepath.Join(root, a.Root(), "world", "level.dat")
	if err := os.MkdirAll(filepath.Dir(world), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(world, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(token string) (Report, error) { return Sync(root, []instances.Server{a}, budget, token) }
	a.UnitLoader = "forge:1.20.1:47.4.28"
	preview, err := run("")
	if err != nil || preview.Token == "" || len(preview.Changes) != 1 {
		t.Fatal(preview, err)
	}
	a.UnitLoader = "quilt-loader:1.21:0.27.1"
	if _, err = run(preview.Token); err == nil {
		t.Fatal("stale confirmation")
	}
	for _, v := range []string{"forge:1.20.1:47.4.28", "quilt-loader:1.21:0.27.1", ""} {
		a.UnitLoader = v
		r, err := run("")
		if err != nil || len(r.Update) != 1 || r.Token == "" {
			t.Fatal(r, err)
		}
		if _, err = run(r.Token); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(path)
		if err != nil || string(b) != a.UnitText() {
			t.Fatal(err, string(b))
		}
		if r, err = run(""); err != nil || r.Changed() {
			t.Fatal(r, err)
		}
		if b, err = os.ReadFile(world); err != nil || string(b) != "keep" {
			t.Fatal("world changed")
		}
	}
}
