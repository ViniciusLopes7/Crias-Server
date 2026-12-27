package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestFirstWizard(t *testing.T) {
	for _, tc := range []struct {
		input, game, version string
		fail                 bool
	}{
		{"", "", "", false},
		{"q", "", "", false},
		{"1 q", "", "", false},
		{"1 1.20.1", "", "", false},
		{"1 1.20.1 continuar", "1", "1.20.1", false},
		{"1 - continuar", "1", "", false},
		{"3 continuar", "3", "", false},
		{"1 foo", "", "", true},
		{"1 missing.mrpack", "", "", true},
		{"2", "", "", true},
	} {
		t.Run(tc.input, func(t *testing.T) {
			tokens := strings.Fields(tc.input)
			w := firstWizard{ask: func(string) string {
				if len(tokens) == 0 {
					return ""
				}
				a := tokens[0]
				tokens = tokens[1:]
				if a == "-" {
					return ""
				}
				return a
			}}
			game, seed, e := w.start(instances.ResourceReport{GameBudgetMiB: 1024})
			if game != tc.game || (e != nil) != tc.fail {
				t.Fatal(game, seed, e)
			}
			if tc.version != "" {
				if !slices.Equal(seed, []string{"-version", tc.version}) {
					t.Fatal(seed)
				}
			} else if len(seed) != 0 {
				t.Fatal(seed)
			}
		})
	}
	w := firstWizard{ask: func(string) string { return "1" }}
	if _, _, e := w.start(instances.ResourceReport{GameBudgetMiB: 1023}); e == nil {
		t.Fatal("insufficient memory")
	}
}

func TestFirstWizardPackages(t *testing.T) {
	p, _, e := firstGame("1", "1.20.1")
	if e != nil || p.Java != 17 {
		t.Fatal(p, e)
	}
	for _, mode := range []string{"skip", "drift", "busy", "install"} {
		t.Run(mode, func(t *testing.T) {
			writes, queries := 0, 0
			w := firstWizard{ask: func(string) string {
				if mode == "skip" {
					return ""
				}
				return "instalar"
			}, run: func(interactive bool, program string, args ...string) (string, error) {
				if interactive {
					if program != "/usr/bin/sudo" || !slices.Equal(args, []string{"--", pacman, "-S", "--needed", "jdk17-openjdk"}) {
						t.Fatal(program, args)
					}
					writes++
				} else if program == systemctl && mode == "busy" {
					return "minecraft@lab.service", nil
				} else if args[0] == "-Qq" {
					queries++
					if writes > 0 {
						return strings.Join(p.Packages, " "), nil
					}
					if queries > 1 && mode == "drift" {
						return "curl", nil
					}
					return "curl ca-certificates logrotate", nil
				}
				return "", nil
			}}
			if !w.packages(p) || writes != len(w.done) || (writes == 1) != (mode == "install") {
				t.Fatal(writes, w.done)
			}
		})
	}
}

func TestFirstWizardConfirmation(t *testing.T) {
	for _, answer := range []string{"", "q", "aplicar", "remover"} {
		called := false
		w := firstWizard{ask: func(string) string { return answer }, run: func(interactive bool, program string, args ...string) (string, error) {
			if !interactive || program != "/usr/bin/sudo" || !slices.Equal(args, []string{"--", adminController, "host-clean", "-audio", "-confirm", "abc"}) {
				t.Fatal(program, args)
			}
			called = true
			return "", nil
		}}
		if w.confirmAction("host-clean", []string{"host-clean", "-audio", "-confirm", "abc"}, "remover") != (answer != "q") || called != (answer == "remover") {
			t.Fatal(answer)
		}
	}
}

// An Arch menu walk with no opt-ins must only query the system.
func TestFirstWizardArchReadOnly(t *testing.T) {
	var queries []string
	w := firstWizard{arch: true, ask: func(prompt string) string {
		switch {
		case strings.HasPrefix(prompt, "1 Minecraft"):
			return "1"
		case strings.HasPrefix(prompt, "Versão Vanilla"):
			return "1.21"
		case strings.HasPrefix(prompt, "Digite detalhes"):
			return "detalhes"
		case strings.HasPrefix(prompt, "Digite continuar"):
			return "continuar"
		}
		return ""
	}, run: func(interactive bool, program string, args ...string) (string, error) {
		if interactive {
			t.Fatal(program, args)
		}
		queries = append(queries, args[0])
		switch program {
		case systemctl:
			if args[0] == "list-units" {
				return "sshd.service loaded active running", nil
			}
			if args[0] == "list-unit-files" {
				return "sshd.service enabled", nil
			}
		case pacman:
			switch args[0] {
			case "-Q":
				return "openssh 1\nbluez 1", nil
			case "-Qq":
				return "openssh\nbluez", nil
			case "-Rp":
				return "bluez 1", nil
			}
		}
		t.Fatal(program, args)
		return "", nil
	}}
	game, seed, err := w.start(instances.ResourceReport{GameBudgetMiB: 2048})
	if err != nil || game != "1" || !slices.Equal(seed, []string{"-version", "1.21"}) || len(w.done) != 0 {
		t.Fatal(game, seed, err, w.done)
	}
	for _, query := range []string{"-Q", "-Qq", "list-units", "list-unit-files"} {
		if !slices.Contains(queries, query) {
			t.Fatal(queries)
		}
	}
}
