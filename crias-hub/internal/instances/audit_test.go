package instances

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdatePublicationGuard(t *testing.T) {
	for _, mode := range []string{"backup", "active", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			s := fixtureStore(t)
			a, b := s.Entries["alpha"], s.Entries["beta"]
			active, err := s.Path("alpha")
			if err != nil {
				t.Fatal(err)
			}
			token, err := s.Snapshot("backup", "alpha", "", "", nil)
			if err != nil {
				t.Fatal(err)
			}
			src := t.TempDir()
			configPut(t, src, "server.properties", "server-port=25565")
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			_, err = s.copySnapshot(ctx, "update", "alpha", src, token, a, "", func(ctx context.Context, from, to string) (string, error) {
				digest, e := treeContext(ctx, from, to)
				if e != nil {
					return "", e
				}
				switch mode {
				case "backup":
					configPut(t, filepath.Join(s.root, "alpha", "backups", token), "mundo-á", "bad")
				case "active":
					configPut(t, active, "world/level.dat", "late save")
				case "cancel":
					cancel()
				}
				return digest, nil
			})
			if err == nil || mode == "cancel" && !errors.Is(err, context.Canceled) || mode == "backup" && !strings.Contains(err.Error(), "backup de retorno") || mode == "active" && !strings.Contains(err.Error(), "geração ativa") {
				t.Fatal(err)
			}
			dirs, err := os.ReadDir(filepath.Dir(active))
			if err != nil || len(dirs) != 1 {
				t.Fatal(dirs, err)
			}
			if s.Entries["alpha"].Current != a.Current || s.Entries["alpha"].Rollback != "" || s.Entries["beta"].Current != b.Current {
				t.Fatal("unexpected publication")
			}
		})
	}
}

// Exit between copying and publishing without running the store's defers.
func TestInterruptedUpdateReopen(t *testing.T) {
	if root := os.Getenv("CRIAS_TEST_CRASH_STORE"); root != "" {
		s, err := Open(root)
		if err != nil {
			t.Fatal(err)
		}
		a := s.Entries["alpha"]
		_, err = s.copySnapshot(t.Context(), "update", "alpha", os.Getenv("CRIAS_TEST_CANDIDATE"), a.BackupOrder[0], a, "", func(ctx context.Context, from, to string) (string, error) {
			if _, err := treeContext(ctx, from, to); err != nil {
				t.Fatal(err)
			}
			os.Exit(73)
			return "", nil
		})
		t.Fatal(err)
	}
	s := fixtureStore(t)
	alpha, beta := s.Entries["alpha"].Current, s.Entries["beta"].Current
	token, err := s.Snapshot("backup", "alpha", "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	src := t.TempDir()
	configPut(t, src, "server.properties", "server-port=25565")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestInterruptedUpdateReopen$")
	cmd.Env = append(os.Environ(), "CRIAS_TEST_CRASH_STORE="+s.root, "CRIAS_TEST_CANDIDATE="+src)
	output, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 73 {
		t.Fatalf("%v %s", err, output)
	}
	next, err := Open(s.root)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if next.Entries["alpha"].Current != alpha || next.Entries["beta"].Current != beta {
		t.Fatal("generation changed")
	}
	if _, err = next.Snapshot("restore", "alpha", "", token, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPackReplacement(t *testing.T) {
	s := fixtureStore(t)
	a := s.Entries["alpha"]
	path := reviewFixture(t)
	p, err := Review(a.Server, path, a.Current, true)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(path, path+".saved"); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(path+".saved", path); err != nil {
		t.Fatal(err)
	}
	_, err = s.ApplyNative(t.Context(), *p, func(context.Context, string, string, *PackIndex) error { t.Fatal("builder ran"); return nil })
	if err == nil || s.Entries["alpha"].Current != p.Current || len(s.Entries["alpha"].Backups) != 0 {
		t.Fatal(err)
	}
}
