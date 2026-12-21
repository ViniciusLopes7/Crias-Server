package gameadmin

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/worldzip"
)

func TestTerrariaModes(t *testing.T) {
	for _, tc := range []struct {
		mode, env    string
		mods, noMods bool
	}{
		{"vanilla", "TERRARIA_USE_TMODLOADER=false", false, false},
		{"tml", "", true, false},
		{"tml", "TERRARIA_USE_TMODLOADER=\"true\"\nBACKUP_INCLUDE_MODS=false", false, false},
		{"tml", "TERRARIA_USE_TMODLOADER=true", false, true},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			dir, out := t.TempDir(), t.TempDir()
			if e := os.Chmod(out, 0700); e != nil {
				t.Fatal(e)
			}
			for _, name := range []string{"worlds/legacy.wld", "Worlds/test.wld", "Worlds/test.twld", "Mods/mod.tmod", "config/serverconfig.txt", "server/LaunchUtils/ScriptCaller.sh"} {
				put(t, dir, name, "fixture")
			}
			if e := os.Chmod(filepath.Join(dir, "server/LaunchUtils/ScriptCaller.sh"), 0700); e != nil {
				t.Fatal(e)
			}
			put(t, dir, "runtime.env", tc.env)
			p, e := TerrariaBackup(t.Context(), dir, out, 1, tc.noMods)
			if e != nil || p.Mode != tc.mode || p.IncludeMods != tc.mods {
				t.Fatal(p, e)
			}
			z, e := zip.OpenReader(p.Archive)
			if e != nil {
				t.Fatal(e)
			}
			got := map[string]bool{}
			for _, f := range z.File {
				got[f.Name] = true
			}
			z.Close()
			if !got["worlds/legacy.wld"] || got["Worlds/test.twld"] != (tc.mode == "tml") || got["Mods/mod.tmod"] != tc.mods || got["runtime.env"] {
				t.Fatal(got)
			}
			data, e := os.ReadFile(p.Archive)
			if e != nil {
				t.Fatal(e)
			}
			layout := worldzip.Layout{Terraria: true, Modded: tc.mode == "tml", IncludeMods: true}
			dst := filepath.Join(t.TempDir(), "new")
			hash := fmt.Sprintf("%x", sha256.Sum256(data))
			r, e := layout.Restore(t.Context(), p.Archive, hash, dst, true)
			if e != nil || !r.Published || r.Files != len(got) {
				t.Fatal(r, e)
			}
			if _, e = layout.Restore(t.Context(), p.Archive, hash, dst, true); e == nil {
				t.Fatal("overwriting")
			}
			if _, e = TerrariaBackup(t.Context(), dir, out, 1, tc.noMods); e != nil {
				t.Fatal(e)
			}
			if _, e = os.Stat(p.Archive); !os.IsNotExist(e) {
				t.Fatal("retention")
			}
		})
	}
}
func TestTerrariaRefusals(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	if e := os.Chmod(out, 0700); e != nil {
		t.Fatal(e)
	}
	put(t, dir, "config/serverconfig.txt", "port=7777")
	put(t, dir, "worlds/old.wld", "x")
	put(t, dir, "runtime.env", "TERRARIA_USE_TMODLOADER=true")
	refuse := func() {
		t.Helper()
		if _, e := TerrariaBackup(t.Context(), dir, out, 1, false); e == nil {
			t.Fatal("unsafe archive")
		}
	}
	refuse()
	put(t, dir, "Worlds/test.wld", "")
	refuse()
	put(t, dir, "Worlds/test.wld", "world")
	put(t, dir, "config/serverconfig.txt", "worldpath=../outside")
	refuse()
	put(t, dir, "config/serverconfig.txt", "port=7777")
	if e := os.Symlink("/etc", filepath.Join(dir, "Mods")); e != nil {
		t.Fatal(e)
	}
	refuse()
	if files, e := os.ReadDir(out); e != nil || len(files) != 0 {
		t.Fatal(files, e)
	}
}
