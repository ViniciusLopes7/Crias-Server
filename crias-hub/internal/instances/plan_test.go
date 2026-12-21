package instances

import (
	"crypto/sha256"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func TestModes(t *testing.T) {
	l := Demo()
	for _, key := range []string{"down", "enter", "esc"} {
		l.Key(key)
	}
	if !l.Running["criasrealms"] || l.Pending {
		t.Fatal(l)
	}
	for _, k := range []string{"enter", "enter", "up", "enter", "enter"} {
		l.Key(k)
	}
	if len(l.Running) != 1 || !l.Running["criasrealms"] {
		t.Fatal(l)
	}
	l.Key("m")
	l.Key("down")
	l.Key("enter")
	l.Key("enter")
	l.Key("m")
	if l.Mode != Parallel || len(l.Running) != 2 {
		t.Fatal(l)
	}
}
func TestConflicts(t *testing.T) {
	for name, mutate := range map[string]func(*Lab){
		"port":      func(l *Lab) { l.Servers[1].Game = 25565 },
		"query":     func(l *Lab) { l.Servers[1].Query = 24454 },
		"voice":     func(l *Lab) { l.Servers[1].Voice = 24454 },
		"rcon":      func(l *Lab) { l.Servers[1].RCON = 25575 },
		"disk":      func(l *Lab) { l.Budget.FreeDisk = 100 },
		"cpu":       func(l *Lab) { l.Budget.CPU = 300 },
		"memory":    func(l *Lab) { l.Budget.Memory = 8192 },
		"path":      func(l *Lab) { l.Servers[1].ID = "../a" },
		"duplicate": func(l *Lab) { l.Servers[2].ID = l.Servers[0].ID },
		"unknown":   func(l *Lab) { l.Running["bad"] = true },
	} {
		t.Run(name, func(t *testing.T) {
			l := Demo()
			l.Mode = Parallel
			mutate(l)
			before := maps.Clone(l.Running)
			if _, err := l.Switch("the-nest"); err == nil || !maps.Equal(before, l.Running) {
				t.Fatal(l)
			}
		})
	}
	l := Demo()
	if _, err := l.Switch("vanilla"); err != nil {
		t.Fatal(err)
	}
}

type fake struct {
	running                map[string]bool
	fail, partial, blocked bool
}

func (f *fake) Active() (map[string]bool, error) { return maps.Clone(f.running), nil }
func (f *fake) Preflight(s Server) error {
	if f.blocked {
		return errors.New("blocked")
	}
	return nil
}
func (f *fake) SaveStop(s Server) error { delete(f.running, s.ID); return nil }
func (f *fake) StartReady(s Server) error {
	if f.fail && s.ID == "the-nest" {
		if f.partial {
			f.running[s.ID] = true
		}
		return errors.New("failed")
	}
	f.running[s.ID] = true
	return nil
}
func TestRecovery(t *testing.T) {
	l := Demo()
	c := new(Controller)
	for _, partial := range []bool{false, true} {
		f := &fake{running: maps.Clone(l.Running), fail: true, partial: partial}
		if c.Apply(l.Fleet, "the-nest", f) == nil || len(f.running) != 1 || f.running["the-nest"] != partial {
			t.Fatal(f)
		}
	}
	f := &fake{running: maps.Clone(l.Running), blocked: true}
	if c.Apply(l.Fleet, "the-nest", f) == nil || !maps.Equal(l.Running, f.running) {
		t.Fatal(f)
	}
	c.mu.Lock()
	if c.Apply(l.Fleet, "the-nest", f) != ErrBusy {
		t.Fatal("lock")
	}
	c.mu.Unlock()
}
func TestRoundTrip(t *testing.T) {
	l := Demo()
	f := &fake{running: maps.Clone(l.Running)}
	c := new(Controller)
	root := t.TempDir()
	files := map[string][32]byte{}
	for _, s := range l.Servers {
		for _, dir := range []string{s.Root(), s.Backup()} {
			path := filepath.Join(root, dir, s.World)
			if err := os.MkdirAll(path, 0700); err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(path, "level.dat")
			data := []byte(s.ID + dir)
			if err := os.WriteFile(p, data, 0600); err != nil {
				t.Fatal(err)
			}
			files[p] = sha256.Sum256(data)
		}
	}
	for _, id := range []string{"the-nest", "criasrealms"} {
		if e := c.Apply(l.Fleet, id, f); e != nil || len(f.running) != 1 || !f.running[id] {
			t.Fatal(e)
		}
	}
	for p, h := range files {
		b, e := os.ReadFile(p)
		if e != nil || sha256.Sum256(b) != h {
			t.Fatal(p)
		}
	}
}
