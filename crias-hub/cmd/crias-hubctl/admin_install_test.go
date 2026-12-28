package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func testTarget(t *testing.T) adminTarget {
	t.Helper()
	dir := t.TempDir()
	return adminTarget{root: dir, path: filepath.Join(dir, controller), uid: uint32(os.Getuid())}
}

func TestAdminInstall(t *testing.T) {
	for _, mode := range []string{"ok", "skip", "cancel", "denied", "corrupt", "race", "unlink-failed"} {
		t.Run(mode, func(t *testing.T) {
			a := testTarget(t)
			var calls []string
			var tmp string
			w := firstWizard{ask: func(string) string {
				if mode == "skip" {
					return ""
				}
				if mode == "cancel" {
					return "q"
				}
				return "preparar"
			}, run: func(interactive bool, program string, args ...string) (string, error) {
				if !interactive || program != "/usr/bin/sudo" || args[0] != "--" {
					t.Fatal(program, args)
				}
				calls = append(calls, args[1])
				switch args[1] {
				case "/usr/bin/install":
					tmp = args[len(args)-1]
					if filepath.Dir(tmp) != a.root || !strings.HasPrefix(filepath.Base(tmp), ".crias-hubctl-") || !slices.Equal(args[2:], []string{"-T", "-m", "0755", "--", fmt.Sprintf("/proc/%d/exe", os.Getpid()), tmp}) {
						t.Fatal(args)
					}
					if mode == "denied" {
						return "", errors.New("denied")
					}
					if mode == "corrupt" {
						return "", os.WriteFile(tmp, []byte("broken"), 0755)
					}
				case "/usr/bin/ln":
					if !slices.Equal(args[2:], []string{"-T", "--", tmp, a.path}) {
						t.Fatal(args)
					}
					if mode == "race" {
						if e := os.WriteFile(a.path, []byte("other"), 0755); e != nil {
							t.Fatal(e)
						}
					}
				case "/usr/bin/unlink":
					if !slices.Equal(args[2:], []string{"--", tmp}) {
						t.Fatal(args)
					}
					if mode == "unlink-failed" {
						return "", errors.New("cleanup")
					}
				default:
					t.Fatal(args)
				}
				// Run the actual utilities as the test user in a private directory.
				return runHost(true, args[1], args[2:]...)
			}}
			if w.prepareAdmin(a) != (mode != "cancel") {
				t.Fatal(mode)
			}
			if (len(w.done) == 1) != (mode == "ok") {
				t.Fatal(w.done)
			}
			if (len(calls) == 0) != (mode == "skip" || mode == "cancel") {
				t.Fatal(calls)
			}
			if tmp != "" && mode != "unlink-failed" {
				if _, e := os.Lstat(tmp); !os.IsNotExist(e) {
					t.Fatal("residue", tmp, e)
				}
			}
			switch mode {
			case "ok", "unlink-failed":
				if err := a.verify(); err != nil {
					t.Fatal(err)
				}
				w.ask = func(string) string { t.Fatal("repeated prompt"); return "" }
				if !w.prepareAdmin(a) || len(calls) != 3 {
					t.Fatal("not idempotent", calls)
				}
			case "race":
				if b, e := os.ReadFile(a.path); e != nil || string(b) != "other" {
					t.Fatal("overwritten", e)
				}
			default:
				if _, e := os.Lstat(a.path); !os.IsNotExist(e) {
					t.Fatal("unexpected publication", e)
				}
			}
		})
	}
}

func TestAdminRefusesUnsafeOrExistingTarget(t *testing.T) {
	for _, mode := range []string{"different", "link", "parent-link", "writable", "wrong-owner", "missing-parent", "directory"} {
		t.Run(mode, func(t *testing.T) {
			a := testTarget(t)
			var err error
			switch mode {
			case "different":
				err = os.WriteFile(a.path, []byte("old"), 0755)
			case "link":
				err = os.Symlink("/proc/self/exe", a.path)
			case "parent-link":
				err = os.Symlink(a.root, filepath.Join(a.root, "via"))
				a.path = filepath.Join(a.root, "via", controller)
			case "writable":
				err = os.Chmod(a.root, 0770)
			case "wrong-owner":
				a.uid++
			case "missing-parent":
				a.path = filepath.Join(a.root, "missing", controller)
			case "directory":
				err = os.Mkdir(a.path, 0755)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err = a.install(func(bool, string, ...string) (string, error) { t.Fatal("sudo"); return "", nil }); err == nil {
				t.Fatal("accepted", mode)
			}
		})
	}
}

func TestAdminUpgrade(t *testing.T) {
	self, err := os.ReadFile("/proc/self/exe")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"upgrade", "skip", "cancel", "unknown", "corrupt", "changed", "denied", "removed"} {
		t.Run(mode, func(t *testing.T) {
			a := testTarget(t)
			root := t.TempDir()
			old := []byte("old")
			for i, b := range [][]byte{old, self} {
				action := []string{"native-install", "native-update"}[i]
				err := imageTransaction(action, root, ".crias-native", "native", true, func(dir string) error {
					if e := os.MkdirAll(filepath.Join(dir, "bin"), 0700); e != nil {
						return e
					}
					return os.WriteFile(filepath.Join(dir, "bin", controller), b, 0700)
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			if mode == "unknown" {
				old = []byte("unmanaged")
			}
			if err := os.WriteFile(a.path, old, 0755); err != nil {
				t.Fatal(err)
			}
			if mode == "corrupt" {
				ref, e := os.Readlink(filepath.Join(root, "native"))
				if e != nil {
					t.Fatal(e)
				}
				previous := imageLink(".crias-native").FindStringSubmatch(ref)[2]
				if e = os.WriteFile(filepath.Join(root, ".crias-native", previous, "bin", controller), []byte("broken"), 0700); e != nil {
					t.Fatal(e)
				}
			}
			calls := 0
			w := firstWizard{root: root, ask: func(prompt string) string {
				if !strings.Contains(prompt, "atualizar") || mode == "unknown" || mode == "corrupt" {
					t.Fatal(prompt)
				}
				if mode == "skip" {
					return ""
				}
				if mode == "cancel" {
					return "q"
				}
				return "atualizar"
			}, run: func(interactive bool, program string, args ...string) (string, error) {
				calls++
				if !interactive || program != "/usr/bin/sudo" || args[0] != "--" {
					t.Fatal(program, args)
				}
				switch args[1] {
				case "/usr/bin/install", "/usr/bin/unlink":
					return runHost(true, args[1], args[2:]...)
				default:
					if len(args) != 4 || args[2] != "native-promote" || args[3] != sum(old) {
						t.Fatal(args)
					}
					if mode == "changed" {
						old = []byte("concurrent")
						if e := os.WriteFile(a.path, old, 0755); e != nil {
							t.Fatal(e)
						}
					}
					if mode == "removed" {
						if e := os.Remove(a.path); e != nil {
							t.Fatal(e)
						}
					}
					if mode == "denied" {
						return "", errors.New("denied")
					}
					return "", a.replace(args[1], args[3])
				}
			}}
			if w.prepareAdmin(a) != (mode != "cancel") {
				t.Fatal(mode)
			}
			if (len(w.done) == 1) != (mode == "upgrade") {
				t.Fatal(mode, w.done)
			}
			if (calls == 0) != slices.Contains([]string{"skip", "cancel", "unknown", "corrupt"}, mode) {
				t.Fatal(calls)
			}
			temps, e := filepath.Glob(filepath.Join(a.root, ".crias-hubctl-*"))
			if e != nil || len(temps) > 0 {
				t.Fatal(temps, e)
			}
			if mode == "upgrade" {
				if e := a.verify(); e != nil {
					t.Fatal(e)
				}
				return
			}
			b, e := os.ReadFile(a.path)
			if mode == "removed" {
				if !os.IsNotExist(e) {
					t.Fatal(e)
				}
				return
			}
			if e != nil || !slices.Equal(b, old) {
				t.Fatal("unexpected replacement", e)
			}
		})
	}
}
