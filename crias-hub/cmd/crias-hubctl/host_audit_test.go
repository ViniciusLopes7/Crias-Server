package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestDedicatedAudit(t *testing.T) {
	root := fstest.MapFS{
		"proc/1/comm":  {Data: []byte("systemd\n")},
		"proc/11/comm": {Data: []byte("wireplumber\n")},
		"proc/12/comm": {Data: []byte("gnome-shell\n")},
	}
	for i := 1; i <= 6; i++ {
		root[fmt.Sprintf("sys/fs/cgroup/system.slice/service%d.service/memory.current", i)] = &fstest.MapFile{Data: []byte(fmt.Sprint(i << 20))}
	}
	for _, blocked := range []bool{true, false} {
		calls := 0
		run := func(interactive bool, program string, args ...string) (string, error) {
			if interactive {
				t.Fatal("unexpected write")
			}
			switch program {
			case pacman:
				if slices.Equal(args, []string{"-Q"}) {
					return "bluez-utils 2\nbluez 1\ncups 1\nmodemmanager 2\npipewire 1\navahi 1\nopenssh 1\n", nil
				}
				if slices.Equal(args, []string{"-Rp", "--print-format", "%n %v", "bluez", "bluez-utils"}) {
					calls++
					if blocked {
						return "", errors.New("dependency")
					}
					return "bluez-utils 2\nbluez 1", nil
				}
			case systemctl:
				switch args[0] {
				case "list-unit-files":
					return "cups.service disabled disabled\ncups.socket enabled disabled\nfstrim.timer enabled disabled\nunused.timer disabled disabled\n", nil
				case "list-units":
					return "cups.socket loaded active listening printer socket\ncups.service loaded inactive dead print service\navahi-daemon.service loaded active running multicast\ncrias-backup.timer loaded active waiting backup\n", nil
				}
			}
			t.Fatal(program, args)
			return "", nil
		}
		r := collectAudit(root, run)
		if !r.PackagesRead || !r.StartupRead || !r.RuntimeRead || !r.ProcessesRead || calls != 1 || len(r.Groups) != 6 || len(r.TopServices) != 5 || r.TopServices[0].Name != "service6.service" || *r.TopServices[4].MiB != 2 {
			t.Fatal(r)
		}
		if (r.Groups[0].Preview != "") == blocked || r.Groups[1].Preview != "" || len(r.Groups[1].Processes) != 1 {
			t.Fatal(r.Groups)
		}
		if u := r.Groups[2].Units; len(u) != 2 || u[0].Runtime != "inactive/dead" || u[1].Startup != "enabled" || u[1].Runtime != "active/listening" {
			t.Fatal(u)
		}
		if len(r.Timers) != 2 || r.Timers[0].Name != "crias-backup.timer" || r.Timers[1].Name != "fstrim.timer" {
			t.Fatal(r.Timers)
		}
		var text bytes.Buffer
		printAudit(&text, r)
		for _, want := range []string{"SOMENTE LEITURA", "gnome-shell", "wireplumber", "active/listening", "Preservar manutenção", "avahi-daemon.service", "modemmanager 2"} {
			if !strings.Contains(text.String(), want) {
				t.Fatal(want, text.String())
			}
		}
	}
}
func TestAuditUnavailable(t *testing.T) {
	r := collectAudit(fstest.MapFS{}, func(bool, string, ...string) (string, error) { return "", errors.New("missing") })
	if r.PackagesRead || r.StartupRead || r.RuntimeRead || r.ProcessesRead || len(r.Notes) < 5 || len(r.Storage) != 3 {
		t.Fatal(r)
	}
	for _, s := range r.Storage {
		if s.Status != "ausente" {
			t.Fatal(s)
		}
	}
	if hostAudit([]string{"-apply"}) == nil {
		t.Fatal("accepted write flag")
	}
}
func TestAuditSpace(t *testing.T) {
	dir := t.TempDir()
	mk := func(name string) string {
		p := filepath.Join(dir, name)
		if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, bytes.Repeat([]byte("x"), 8192), 0600); e != nil {
			t.Fatal(e)
		}
		return p
	}
	original := mk("cache/pkg.pkg.tar.zst")
	mk("cache/pkg.pkg.tar.zst.part")
	mk("cache/unrelated")
	mk("cache/other/pkg.pkg.tar.zst")
	mk("journal/machine/system.journal")
	mk("journal/machine/user.journal~")
	mk("journal/machine/ignored")
	if e := os.Link(original, filepath.Join(dir, "cache", "duplicate.pkg.tar.zst")); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(original, filepath.Join(dir, "cache", "indirect.pkg.tar.zst")); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink("journal", filepath.Join(dir, "alias")); e != nil {
		t.Fatal(e)
	}
	root := os.DirFS(dir)
	if s := measureSpace(root, "cache", true); s.Files != 1 || s.AllocatedBytes <= 0 || s.Status != "ok" {
		t.Fatal(s)
	}
	if s := measureSpace(root, "journal", false); s.Files != 2 || s.Status != "ok" {
		t.Fatal(s)
	}
	if s := measureSpace(root, "alias", false); s.Status != "indisponível" {
		t.Fatal(s)
	}
}
