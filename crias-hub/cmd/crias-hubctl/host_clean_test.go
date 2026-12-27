package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestServerCleanup(t *testing.T) {
	const kept = "alsa-lib 1\nlibpipewire 1\njdk17-openjdk 1\nopenssh 1\ntailscale 1\nbluez-libs 1\nlinux-firmware 1\nnetworkmanager 1\n"
	const targets = "bluez 1\npipewire-pulse 1\n"
	for _, scenario := range []string{"ok", "none", "busy", "running", "invalid", "other-host", "updated", "expanded", "dependency", "cancel", "drift", "unchanged", "late-process"} {
		t.Run(scenario, func(t *testing.T) {
			inventory := kept + targets
			if scenario == "none" {
				inventory = kept
			}
			proc := fstest.MapFS{"proc/1/comm": {Data: []byte("systemd")}}
			active := func() { proc["proc/32/comm"] = &fstest.MapFile{Data: []byte("bluetoothd\n")} }
			if scenario == "running" {
				active()
			}
			writes := 0
			run := func(interactive bool, program string, args ...string) (string, error) {
				if program == systemctl && !interactive && args[0] == "list-units" {
					if scenario == "busy" {
						return "minecraft@alpha.service", nil
					}
					if scenario == "late-process" {
						active()
					}
					return "", nil
				}
				if program != pacman {
					t.Fatal(program)
				}
				if !interactive && slices.Equal(args, []string{"-Q"}) {
					return inventory, nil
				}
				if !interactive && slices.Equal(args, []string{"-Rp", "--print-format", "%n %v", "bluez", "pipewire-pulse"}) {
					if scenario == "expanded" {
						return targets + "alsa-lib 1\n", nil
					}
					if scenario == "dependency" {
						return "", errors.New("required by other")
					}
					return targets, nil
				}
				if !interactive || !slices.Equal(args, []string{"-R", "bluez", "pipewire-pulse"}) {
					t.Fatal(interactive, program, args)
				}
				writes++
				if scenario == "cancel" {
					return "", errors.New("cancel")
				}
				if scenario == "drift" {
					inventory = kept + "extra 1\n"
				} else if scenario != "unchanged" {
					inventory = kept
				}
				return "", nil
			}
			p, e := cleanPackages(run, proc, "host", cleanupChoice{Bluetooth: true, Audio: true}, "")
			if writes != 0 {
				t.Fatal("preview wrote")
			}
			if scenario == "dependency" || scenario == "expanded" {
				if e == nil {
					t.Fatal("unsafe preview")
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if scenario == "none" || scenario == "running" {
				if p.Confirm != "" {
					t.Fatal("unexpected confirmation")
				}
				return
			}
			if len(p.Confirm) != 64 || len(p.Packages) != 2 {
				t.Fatal(p)
			}
			host := "host"
			if scenario == "other-host" {
				host = "other"
			}
			if scenario == "updated" {
				inventory += "other 1\n"
			}
			if scenario == "invalid" {
				p.Confirm = "invalid"
			}
			result, e := cleanPackages(run, proc, host, cleanupChoice{Bluetooth: true, Audio: true}, p.Confirm)
			if (e == nil) != (scenario == "ok") || result.Applied != (scenario == "ok") {
				t.Fatal(result, e)
			}
			expected := 0
			if scenario == "ok" || scenario == "cancel" || scenario == "drift" || scenario == "unchanged" {
				expected = 1
			}
			if writes != expected || !strings.Contains(inventory, kept) {
				t.Fatal(writes, inventory)
			}
		})
	}
}
func TestCleanupGroups(t *testing.T) {
	m := fstest.MapFS{"1/comm": {Data: []byte("wireplumber\n")}}
	for _, bt := range []bool{true, false} {
		target := "pulseaudio 2"
		if bt {
			target = "bluez 1"
		}
		p, e := reviewCleanup(func(_ bool, _ string, a ...string) (string, error) {
			if a[0] == "-Q" {
				return "bluez 1\npulseaudio 2\nalsa-lib 1", nil
			}
			if len(a) != 4 || a[3] != strings.Fields(target)[0] {
				t.Fatal(a)
			}
			return target, nil
		}, m, "host", cleanupChoice{Bluetooth: bt, Audio: !bt})
		if e != nil || !slices.Equal(p.Packages, []string{target}) || (p.Confirm != "") != bt {
			t.Fatal(p, e)
		}
	}
	for _, a := range [][]string{nil, {"-audio", "base"}, {"-bluetooth", "--noconfirm"}} {
		if hostClean(a) == nil {
			t.Fatal(a)
		}
	}
}
