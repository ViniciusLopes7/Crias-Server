package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const labProfile = `{"ID":"lab56","Name":"Lab","World":"world","Game":25565,"Query":25565,"Voice":24454,"RCON":25575,"Heap":1024,"Limit":2048,"CPU":100}`

func TestHostUnitPlan(t *testing.T) {
	p, err := readUnitPlan(strings.NewReader(labProfile))
	if err != nil || len(p.Confirm) != 64 || !strings.Contains(p.Files["/etc/systemd/system/minecraft@lab56.service"], "User=mc-lab56") {
		t.Fatal(p, err)
	}
	for _, bad := range []string{labProfile + "{}", strings.Replace(labProfile, "lab56", "../../etc", 1), strings.Replace(labProfile, "lab56", "a\\nExecStart=bad", 1), strings.Replace(labProfile, "World", "ExecStart", 1), strings.Repeat(" ", 65537) + labProfile} {
		if _, err = readUnitPlan(strings.NewReader(bad)); err == nil {
			t.Fatal("accepted invalid profile")
		}
	}
	changed, err := readUnitPlan(strings.NewReader(strings.ReplaceAll(labProfile, "25565", "25566")))
	if err != nil || changed.Confirm == p.Confirm {
		t.Fatal(changed, err)
	}
}
func TestHostUnitApply(t *testing.T) {
	for _, mode := range []string{"ok", "symlink", "conflict", "unit", "sysusers", "tmpfiles"} {
		t.Run(mode, func(t *testing.T) {
			p, err := readUnitPlan(strings.NewReader(labProfile))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			switch mode {
			case "symlink":
				err = os.Symlink(t.TempDir(), filepath.Join(root, "etc"))
			case "conflict":
				err = os.MkdirAll(filepath.Join(root, p.Profile.Root()), 0700)
			}
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			run := func(interactive bool, cmd string, args ...string) (string, error) {
				calls++
				if interactive {
					t.Fatal("interactive")
				}
				switch calls {
				case 1:
					if cmd != systemctl || args[0] != "show" {
						t.Fatal(cmd, args)
					}
					if mode == "unit" {
						return "loaded", nil
					}
					return "not-found\n", nil
				case 2, 3:
					if calls == 2 && cmd != "/usr/bin/systemd-sysusers" || calls == 3 && cmd != "/usr/bin/systemd-tmpfiles" {
						t.Fatal(cmd, args)
					}
					path := args[len(args)-1]
					raw, e := os.ReadFile(path)
					if e != nil || string(raw) != p.Files[strings.TrimPrefix(path, root)] {
						t.Fatal(path, e)
					}
					if strings.HasSuffix(cmd, mode) {
						return "", errors.New(mode)
					}
				case 4:
					if cmd != systemctl || args[0] != "daemon-reload" {
						t.Fatal(cmd, args)
					}
				default:
					t.Fatal(cmd, args)
				}
				return "", nil
			}
			err = applyUnit(root, p, run, false)
			if mode == "ok" {
				if err != nil || calls != 4 {
					t.Fatal(err, calls)
				}
				if applyUnit(root, p, run, false) == nil || calls != 4 {
					t.Fatal("overwrote host")
				}
			} else {
				if err == nil {
					t.Fatal(mode)
				}
				if _, e := os.Stat(filepath.Join(root, "etc/systemd/system", p.Profile.Unit())); !os.IsNotExist(e) {
					t.Fatal(e)
				}
			}
		})
	}
}
