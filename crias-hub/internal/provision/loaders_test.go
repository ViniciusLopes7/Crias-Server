package provision

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoaderSources(t *testing.T) {
	for _, tc := range []struct{ mode, loader, installer, host string }{
		{"fabric", "0.16.14", "1.0.3", "meta.fabricmc.net"},
		{"quilt", "0.27.1", "0.9.2", "maven.quiltmc.org"},
		{"forge", "47.4.28", "", "maven.minecraftforge.net"},
		{"neoforge", "21.1.172", "", "maven.neoforged.net"},
	} {
		s := GameSpec{Game: "minecraft", Version: "1.21", Loader: tc.mode, LoaderVersion: tc.loader, InstallerVersion: tc.installer}
		u, e := loaderURL(s)
		if e != nil || !strings.HasPrefix(u, "https://"+tc.host+"/") {
			t.Fatal(u, e)
		}
		for _, bad := range []string{"", "../1.2", "1.2/3", "1.2?redirect", "latest"} {
			s.LoaderVersion = bad
			if _, e = loaderURL(s); e == nil {
				t.Fatal("invalid version", bad)
			}
		}
	}
}

func TestLoaderPreviews(t *testing.T) {
	for _, mode := range []string{"fabric", "quilt", "forge", "neoforge"} {
		t.Run(mode, func(t *testing.T) {
			main := "net.minecraftforge.installer.SimpleInstaller"
			entries := map[string]string{}
			switch mode {
			case "fabric":
				main = "net.fabricmc.installer.ServerLauncher"
				entries["install.properties"] = "game-version=1.21\nfabric-loader-version=1.2.3"
			case "quilt":
				main = "org.quiltmc.installer.Main"
			case "forge":
				entries["install_profile.json"] = `{"minecraft":"1.21","version":"1.21-forge-1.2.3"}`
			case "neoforge":
				entries["install_profile.json"] = `{"minecraft":"1.21","version":"neoforge-1.2.3"}`
			}
			entries["META-INF/MANIFEST.MF"] = "Main-Class: " + main + "\r\nImplementation-Version: 1.0.0\r\n"
			s := fixtureGame(t, entries)
			raw, e := os.ReadFile(s.File)
			if e != nil {
				t.Fatal(e)
			}
			s.Game = "minecraft"
			s.Version = "1.21"
			s.Loader = mode
			s.LoaderVersion = "1.2.3"
			s.File = ""
			if mode == "fabric" || mode == "quilt" {
				s.InstallerVersion = "1.0.0"
			}
			load := func(*InstallReport) ([]byte, error) { return raw, nil }
			r, e := installGame(t.Context(), s, labHost, false, load)
			if e != nil || r.Applied {
				t.Fatal(r, e)
			}
			if _, e = os.Stat(s.Output); !os.IsNotExist(e) {
				t.Fatal("preview published")
			}
			bad := s
			bad.SHA256 = strings.Repeat("0", 64)
			if _, e = installGame(t.Context(), bad, labHost, true, load); e == nil {
				t.Fatal("wrong digest")
			}
			if mode == "fabric" {
				if _, e = installGame(t.Context(), s, labHost, true, load); e != nil {
					t.Fatal(e)
				}
				b, e := os.ReadFile(filepath.Join(s.Output, "runtime.env"))
				if e != nil || !strings.Contains(string(b), "MINECRAFT_LOADER=fabric") {
					t.Fatal(e)
				}
			} else {
				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				if _, e = installGame(ctx, s, labHost, true, load); e == nil {
					t.Fatal("cancelled installer published")
				}
				if _, e = os.Stat(s.Output); !os.IsNotExist(e) {
					t.Fatal("partial output")
				}
			}
			if mode == "quilt" {
				s.InstallerVersion = "2.0.0"
			} else {
				s.LoaderVersion = "2.0.0"
			}
			if _, e = installGame(t.Context(), s, labHost, false, load); e == nil {
				t.Fatal("profile mismatch")
			}
		})
	}
}

func TestLoaderOutput(t *testing.T) {
	dir := t.TempDir()
	r := InstallReport{GameSpec: GameSpec{Loader: "forge", Version: "1.20.1", LoaderVersion: "47.4.28"}, Java: 17}
	base := filepath.Join(dir, "libraries/net/minecraftforge/forge/1.20.1-47.4.28")
	if e := os.MkdirAll(base, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(base+"/unix_args.txt", []byte("Main"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := checkLoaderOutput(r, dir); e == nil {
		t.Fatal("missing universal")
	}
	if e := os.WriteFile(base+"/forge-1.20.1-47.4.28-universal.jar", []byte("fixture"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := checkLoaderOutput(r, dir); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink("/tmp", dir+"/link"); e != nil {
		t.Fatal(e)
	}
	if _, e := checkLoaderOutput(r, dir); e == nil {
		t.Fatal("link allowed")
	}
}

func TestDiscardInstallerLog(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, ".installer.jar.log")
	args := filepath.Join(dir, "user_jvm_args.txt")
	for _, f := range []string{name, args} {
		if err := os.WriteFile(f, []byte("keep"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := discardInstallerLog(dir); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(args, name); err != nil {
		t.Fatal(err)
	}
	if err := discardInstallerLog(dir); err == nil {
		t.Fatal("unexpected link")
	}
	if b, err := os.ReadFile(args); err != nil || string(b) != "keep" {
		t.Fatal(err)
	}
}
