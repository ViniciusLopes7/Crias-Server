package main

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestInstallMissing(t *testing.T) {
	p, err := dependencies([]string{"-game", "minecraft", "-version", "1.20.1", "-monitor"})
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(p.Packages, "\n")
	partial := strings.Replace(all, "jdk17-openjdk", "", 1)
	for _, scenario := range []string{"complete", "success", "inventory", "empty", "resolve", "service", "busy", "cancel", "incomplete", "recheck"} {
		t.Run(scenario, func(t *testing.T) {
			calls, writes := 0, 0
			run := func(interactive bool, program string, args ...string) (string, error) {
				calls++
				fail := errors.New("simulated")
				if interactive {
					writes++
					if calls != 4 || program != pacman || !reflect.DeepEqual(args, []string{"-S", "--needed", "jdk17-openjdk"}) {
						t.Fatal(program, args)
					}
					if scenario == "cancel" {
						return "", fail
					}
					return "", nil
				}
				if program == systemctl {
					if calls != 3 || args[0] != "list-units" || !strings.Contains(strings.Join(args, " "), "minecraft@*.service") {
						t.Fatal(args)
					}
					if scenario == "service" {
						return "", fail
					}
					if scenario == "busy" {
						return "minecraft@alpha.service loaded active running", nil
					}
					return "", nil
				}
				if program != pacman {
					t.Fatal(program)
				}
				if reflect.DeepEqual(args, []string{"-Qq"}) {
					if scenario == "inventory" || calls == 5 && scenario == "recheck" {
						return "", fail
					}
					if scenario == "empty" {
						return "", nil
					}
					if scenario == "complete" || calls == 5 && scenario != "incomplete" {
						return all, nil
					}
					return partial, nil
				}
				if calls != 2 || !reflect.DeepEqual(args, []string{"-Sp", "--needed", "jdk17-openjdk"}) {
					t.Fatal(args)
				}
				if scenario == "resolve" {
					return "", fail
				}
				return "ok", nil
			}
			err := installMissing(p, run)
			success := scenario == "complete" || scenario == "success"
			wantWrite := scenario == "success" || scenario == "cancel" || scenario == "incomplete" || scenario == "recheck"
			if (err == nil) != success || (writes == 1) != wantWrite || writes > 1 || scenario == "complete" && calls != 1 {
				t.Fatalf("calls=%d writes=%d err=%v", calls, writes, err)
			}
		})
	}
}

func TestHostInstallRequiresExplicitAction(t *testing.T) {
	for _, args := range [][]string{{}, {"-game", "terraria"}, {"-apply", "-game", "minecraft", "-version", "1.20.1;echo"}, {"-apply", "-game", "terraria", "--noconfirm"}} {
		if hostInstall(args) == nil {
			t.Fatal(args)
		}
	}
}
