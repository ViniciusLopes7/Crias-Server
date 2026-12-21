package rcon

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestRestore(t *testing.T) {
	for _, name := range []string{"valid", "../escape", "world/../escape", "world/session.lock", "world/level.dat/file", "world/level.dat", "beta/level.dat", "wrongHash", "badCRC"} {
		t.Run(name, func(t *testing.T) {
			var b bytes.Buffer
			z := zip.NewWriter(&b)
			for _, path := range []string{"world/level.dat", name} {
				if path == "valid" || path == "wrongHash" || path == "badCRC" {
					path = "world_nether/region/r.0"
				}
				w, e := z.CreateHeader(&zip.FileHeader{Name: path})
				if e != nil {
					t.Fatal(e)
				}
				if _, e = w.Write([]byte("fixture-data")); e != nil {
					t.Fatal(e)
				}
			}
			if e := z.Close(); e != nil {
				t.Fatal(e)
			}
			if name == "badCRC" {
				b.Bytes()[bytes.Index(b.Bytes(), []byte("fixture-data"))] ^= 1
			}
			hash := fmt.Sprintf("%x", sha256.Sum256(b.Bytes()))
			if name == "wrongHash" {
				hash = fmt.Sprintf("%x", sha256.Sum256(nil))
			}
			root := t.TempDir()
			src, dst := filepath.Join(root, "copy.zip"), filepath.Join(root, "new")
			if e := os.WriteFile(src, b.Bytes(), 0600); e != nil {
				t.Fatal(e)
			}
			ctx := t.Context()
			report, e := Restore(ctx, src, "world", hash, dst, false)
			if _, err := os.Stat(dst); !os.IsNotExist(err) {
				t.Fatal("published preview")
			}
			if name != "valid" {
				if e == nil {
					t.Fatal("accepted invalid preview")
				}
				if _, err := Restore(ctx, src, "world", hash, dst, true); err == nil {
					t.Fatal("accepted invalid zip")
				}
				if _, err := os.Stat(dst); !os.IsNotExist(err) {
					t.Fatal("published invalid zip")
				}
				return
			}
			if e != nil || report.Files != 2 || report.Published {
				t.Fatal(report, e)
			}
			r, e := Restore(ctx, src, "world", hash, dst, true)
			if e != nil || !r.Published {
				t.Fatal(r, e)
			}
			if _, e = Restore(ctx, src, "world", hash, dst, true); e == nil {
				t.Fatal("overwrite")
			}
			if data, e := os.ReadFile(filepath.Join(dst, "world/level.dat")); e != nil || string(data) != "fixture-data" {
				t.Fatal(e)
			}
		})
	}
}
