package instances

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func configPut(t *testing.T, dir, name, value string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}
func configMeta(t *testing.T, dir string) json.RawMessage {
	t.Helper()
	files, err := configFiles(t.Context(), dir, "world")
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(PackIndex{ConfigDefaults: files})
	if err != nil {
		t.Fatal(err)
	}
	return data
}
func TestConfigMerge(t *testing.T) {
	for _, v := range []struct{ name, base, local, next, want string }{
		{"upstream", "a", "a", "b", "b"}, {"obsolete", "a", "a", "", ""}, {"custom", "a", "b", "a", "b"},
		{"added", "", "b", "", "b"}, {"deleted", "a", "", "a", ""}, {"retired-custom", "a", "b", "", "b"},
		{"agreed", "a", "b", "b", "b"}, {"new", "", "", "a", "a"}, {"conflict", "a", "b", "c", "!"},
		{"delete-conflict", "a", "", "c", "!"}, {"collision", "", "b", "c", "!"}, {"legacy", "?", "b", "c", "b"},
	} {
		t.Run(v.name, func(t *testing.T) {
			base, src, dst := t.TempDir(), t.TempDir(), t.TempDir()
			for _, n := range []string{"config/deep/one.toml", "defaultconfigs/two.json", "serverconfig/extra.toml", "kubejs/config/custom.json"} {
				for dir, val := range map[string]string{base: v.base, src: v.local, dst: v.next} {
					if val != "" {
						configPut(t, dir, n, val)
					}
				}
			}
			configPut(t, src, "mods/old.jar", "old")
			configPut(t, src, "kubejs/server_scripts/old.js", "old")
			meta := configMeta(t, base)
			if v.base == "?" {
				meta = nil
			}
			err := mergeConfigs(t.Context(), src, dst, "world", meta, configMeta(t, dst))
			want := v.want
			if want == "!" {
				if err == nil || !strings.Contains(err.Error(), "conflito em 4") {
					t.Fatal(err)
				}
				want = v.next
			} else if err != nil {
				t.Fatal(err)
			}
			for _, n := range []string{"config/deep/one.toml", "defaultconfigs/two.json", "serverconfig/extra.toml", "kubejs/config/custom.json", "mods/old.jar", "kubejs/server_scripts/old.js"} {
				b, e := os.ReadFile(filepath.Join(dst, n))
				if n == "kubejs/server_scripts/old.js" || n == "mods/old.jar" || want == "" {
					if !os.IsNotExist(e) {
						t.Fatal(n, e)
					}
				} else if e != nil || string(b) != want {
					t.Fatal(n, string(b), e)
				}
			}
		})
	}
}
func TestConfigLinksAndCancellation(t *testing.T) {
	dir := t.TempDir()
	configPut(t, dir, "config/a", "a")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := configFiles(ctx, dir, "world"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := os.Symlink(dir, dir+"/config/link"); err != nil {
		t.Fatal(err)
	}
	if _, err := configFiles(t.Context(), dir, "world"); err == nil {
		t.Fatal("link")
	}
}
func TestNativeConfigConflictBeforeJVM(t *testing.T) {
	s := fixtureStore(t)
	a := s.Entries["alpha"]
	beta := s.Entries["beta"].Current
	root, err := s.Path("alpha")
	if err != nil {
		t.Fatal(err)
	}
	const name = "config/test.toml"
	configPut(t, root, name, "default")
	a.Pack = configMeta(t, root)
	configPut(t, root, name, "mine")
	p, err := Review(a.Server, reviewFixture(t), a.Current, true)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.ApplyNative(t.Context(), *p, func(_ context.Context, _, dst string, _ *PackIndex) error {
		configPut(t, dst, name, "upstream")
		configPut(t, dst, "server.jar", "invalid")
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), name) {
		t.Fatal(err)
	}
	active := s.Entries["alpha"]
	if active.Current != p.Current || len(active.Backups) != 1 || s.Entries["beta"].Current != beta {
		t.Fatal("isolation")
	}
	for token := range active.Backups {
		for _, d := range []string{root, filepath.Join(s.root, "alpha", "backups", token)} {
			b, e := os.ReadFile(filepath.Join(d, name))
			if e != nil || string(b) != "mine" {
				t.Fatal(d, e)
			}
		}
	}
}

func TestConfigRollbackRestoresBaseline(t *testing.T) {
	s := fixtureStore(t)
	root, err := s.Path("alpha")
	if err != nil {
		t.Fatal(err)
	}
	const filename = "config/settings.toml"
	configPut(t, root, filename, "original")
	a := s.Entries["alpha"]
	original := configMeta(t, root)
	a.Pack = original
	configPut(t, root, filename, "local")
	configPut(t, root, "mods/obsolete.jar", "old")
	token, err := s.Snapshot("backup", "alpha", "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	configPut(t, dst, "server.properties", "server-port=25565")
	configPut(t, dst, filename, "original")
	configPut(t, dst, "defaultconfigs/new.toml", "new")
	next := configMeta(t, dst)
	backup := filepath.Join(s.root, "alpha", "backups", token)
	if err = mergeConfigs(t.Context(), backup, dst, "world", original, next); err != nil {
		t.Fatal(err)
	}
	generation, err := s.Snapshot("update", "alpha", dst, token, &Entry{Server: a.Server, Pack: next})
	if err != nil {
		t.Fatal(err)
	}
	check := func(pack json.RawMessage, exists, missing string) {
		t.Helper()
		p, e := s.Path("alpha")
		if e != nil {
			t.Fatal(e)
		}
		if string(s.Entries["alpha"].Pack) != string(pack) {
			t.Fatal("wrong baseline")
		}
		if data, e := os.ReadFile(filepath.Join(p, filename)); e != nil || string(data) != "local" {
			t.Fatal(e, string(data))
		}
		if _, e = os.Stat(filepath.Join(p, exists)); e != nil {
			t.Fatal(e)
		}
		if _, e = os.Stat(filepath.Join(p, missing)); !os.IsNotExist(e) {
			t.Fatal(missing, e)
		}
	}
	check(next, "defaultconfigs/new.toml", "mods/obsolete.jar")
	if _, err = s.Rollback("alpha", generation); err != nil {
		t.Fatal(err)
	}
	check(original, "mods/obsolete.jar", "defaultconfigs/new.toml")
}

func TestConfigNestedLink(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	configPut(t, outside, "config/secret", "x")
	if err := os.Symlink(outside, filepath.Join(root, "kubejs")); err != nil {
		t.Fatal(err)
	}
	if _, err := configFiles(t.Context(), root, "world"); err == nil {
		t.Fatal("accepted linked parent")
	}
}
