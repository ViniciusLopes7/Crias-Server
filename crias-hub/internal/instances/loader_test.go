package instances

import (
	"archive/zip"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestManagedForgeArgs(t *testing.T) {
	for _, c := range []struct{ mode, mc, v, base string }{
		{"forge", "1.20.1", "47.4.28", "libraries/net/minecraftforge/forge/1.20.1-47.4.28"},
		{"neoforge", "1.21.1", "21.1.172", "libraries/net/neoforged/neoforge/21.1.172"},
	} {
		t.Run(c.mode, func(t *testing.T) {
			root := t.TempDir()
			put := func(name, data string) {
				p := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			major, _ := RecommendedJava(c.mc)
			check := func(ok bool) {
				t.Helper()
				args, err := ForgeArgs(root, c.mode, c.mc, c.v, major)
				if (err == nil) != ok {
					t.Fatal(args, err)
				}
				if ok && !slices.Equal(args, []string{"@user_jvm_args.txt", "@" + c.base + "/unix_args.txt", "nogui"}) {
					t.Fatal(args)
				}
			}
			put("server.jar", "vanilla")
			check(false)
			put(c.base+"/unix_args.txt", "--launchTarget forgeserver")
			check(false)
			put(c.base+"/"+c.mode+"-"+filepath.Base(c.base)+"-universal.jar", "loader")
			put("user_jvm_args.txt", "# -Xmx8G")
			check(true)
			if _, err := ForgeArgs(root, c.mode, c.mc, "99.0.0", major); err == nil {
				t.Fatal("wrong version")
			}
			put("user_jvm_args.txt", "-Xmx8G")
			check(false)
			put("user_jvm_args.txt", "")
			put(filepath.Dir(c.base)+"/other/unix_args.txt", "other")
			check(false)
		})
	}
}

func TestManagedForgeUnitIsolation(t *testing.T) {
	s := fixtureStore(t)
	s.Entries["alpha"].Pack = []byte(`{"native":true,"dependencies":{"forge":"47.4.28","minecraft":"1.20.1"}}`)
	s.Entries["beta"].Pack = []byte(`{"dependencies":{"forge":"47.4.28"}}`)
	f, err := s.UnitFleet(4096)
	if err != nil || f.Servers[0].UnitLoader != "forge:1.20.1:47.4.28" || f.Servers[1].UnitLoader != "" {
		t.Fatal("unit selection")
	}
}

func TestMissingDifficulty(t *testing.T) {
	s := fixtureStore(t)
	dir, _ := s.Path("alpha")
	for _, extra := range []string{"", "difficulty=\n"} {
		if err := os.WriteFile(filepath.Join(dir, "server.properties"), []byte("max-players=16\nview-distance=8\nsimulation-distance=5\n"+extra), 0600); err != nil {
			t.Fatal(err)
		}
		g, err := s.Game("alpha")
		if err != nil || (ValidateGame(g.Values) == nil) != (extra == "") {
			t.Fatal(g, err)
		}
	}
}

func TestManagedQuiltLauncher(t *testing.T) {
	root := t.TempDir()
	writeJar := func(name string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		z := zip.NewWriter(f)
		w, err := z.Create("META-INF/MANIFEST.MF")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte("Manifest-Version: 1.0\nMain-Class: Test\n")); err != nil {
			t.Fatal(err)
		}
		if err = z.Close(); err != nil {
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	writeJar("server.jar")
	writeJar("libraries/org/quiltmc/quilt-loader/0.27.1/quilt-loader-0.27.1.jar")
	if _, err := QuiltArgs(root, "0.27.1"); err == nil {
		t.Fatal("unexpected vanilla fallback")
	}
	writeJar("quilt-server-launch.jar")
	args, err := QuiltArgs(root, "0.27.1")
	if err != nil || !slices.Equal(args, []string{"-jar", "quilt-server-launch.jar", "nogui"}) {
		t.Fatal(args, err)
	}
	for _, version := range []string{"0.27.2", "../0.27.1", ""} {
		if _, err = QuiltArgs(root, version); err == nil {
			t.Fatal(version)
		}
	}
	if err = os.WriteFile(filepath.Join(root, "quilt-server-launch.jar"), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = QuiltArgs(root, "0.27.1"); err == nil {
		t.Fatal("corrupt launcher")
	}
	s := fixtureStore(t)
	s.Entries["alpha"].Pack = []byte(`{"native":true,"dependencies":{"quilt-loader":"0.27.1","minecraft":"1.21"}}`)
	if v, err := s.UnitProfile("alpha"); err != nil || v.UnitLoader != "quilt-loader:1.21:0.27.1" {
		t.Fatal("vanilla unit allowed")
	}
}
