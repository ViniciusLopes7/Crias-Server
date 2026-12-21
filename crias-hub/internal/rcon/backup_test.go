package rcon

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveGuard(t *testing.T) {
	for _, scenario := range []string{"ok", "preexisting", "disconnect", "flush", "copy", "cancel", "resume"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			d, err := os.Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			marker := filepath.Join(dir, "marker")
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var calls []string
			run := func(ctx context.Context, line string) (string, error) {
				calls = append(calls, line)
				if _, err := os.Stat(marker); err != nil {
					t.Fatal(err)
				}
				switch line {
				case "save-off":
					if scenario == "preexisting" {
						return "Saving is already turned off", nil
					}
					if scenario == "disconnect" {
						return "", errors.New("disconnected")
					}
					return "Automatic saving is now disabled", nil
				case "save-all flush":
					if scenario == "flush" {
						return "Unknown command", nil
					}
					return "Saved the game", nil
				case "save-on":
					if ctx.Err() != nil {
						t.Fatal("cleanup canceled")
					}
					if scenario == "resume" {
						return "", errors.New("connection refused")
					}
					return "Automatic saving is now enabled", nil
				}
				t.Fatal(line)
				return "", nil
			}
			err = paused(ctx, d, marker, run, func(ctx context.Context) error {
				calls = append(calls, "copy")
				if scenario == "copy" {
					return errors.New("no space")
				}
				if scenario == "cancel" {
					cancel()
				}
				return ctx.Err()
			})
			if (err == nil) != (scenario == "ok") {
				t.Fatal(err)
			}
			want := "save-off,save-all flush,copy,save-on"
			switch scenario {
			case "preexisting":
				want = "save-off"
			case "disconnect":
				want = "save-off,save-on"
			case "flush":
				want = "save-off,save-all flush,save-on"
			}
			if strings.Join(calls, ",") != want {
				t.Fatal(calls)
			}
			if scenario == "resume" {
				if err = resume(d, marker, func(context.Context, string) (string, error) { return "Saving is already turned on", nil }); err != nil {
					t.Fatal(err)
				}
			}
			if _, err = os.Stat(marker); !os.IsNotExist(err) {
				t.Fatal("marker not cleared")
			}
		})
	}
}

func TestWorldIsolation(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"alpha/level.dat", "alpha/session.lock", "alpha_nether/r.0", "alpha_the_end/r.1", "beta/level.dat", "server.properties"} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	if err := writeWorld(t.Context(), dir, "alpha", &buf); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range z.File {
		names = append(names, f.Name)
	}
	if strings.Join(names, ",") != "alpha/level.dat,alpha_nether/r.0,alpha_the_end/r.1" {
		t.Fatal(names)
	}
	b := Backup{Dir: dir, Output: t.TempDir(), Keep: 1}
	save := func(world string) string {
		name := filepath.Join(b.Output, "test")
		if err := os.WriteFile(name, buf.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		target, err := b.publish(t.Context(), name, world)
		if err != nil {
			t.Fatal(err)
		}
		return target
	}
	old := save("alpha")
	other := save("beta")
	fresh := save("alpha")
	if _, err = os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("old archive retained")
	}
	for _, path := range []string{other, fresh} {
		if _, err = os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	if err = os.Symlink("../server.properties", filepath.Join(dir, "alpha", "alias")); err != nil {
		t.Fatal(err)
	}
	if writeWorld(t.Context(), dir, "alpha", &buf) == nil {
		t.Fatal("symlink")
	}
}
