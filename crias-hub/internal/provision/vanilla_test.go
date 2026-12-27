package provision

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func fixtureGame(t *testing.T, entries map[string]string) GameSpec {
	t.Helper()
	base := t.TempDir()
	if e := os.Chmod(base, 0700); e != nil {
		t.Fatal(e)
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for k, v := range entries {
		w, e := z.CreateHeader(&zip.FileHeader{Name: k, Method: zip.Store})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write([]byte(v)); e != nil {
			t.Fatal(e)
		}
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(base, "local.zip")
	if e := os.WriteFile(file, buf.Bytes(), 0600); e != nil {
		t.Fatal(e)
	}
	return GameSpec{Game: "terraria", Output: filepath.Join(base, "server lab"), File: file, SHA256: fmt.Sprintf("%x", sha256.Sum256(buf.Bytes()))}
}

var labHost = instances.Hardware{MemoryMiB: 4096, MinecraftPlayers: 8, TerrariaPlayers: 8, ViewDistance: 6, SimulationDistance: 4, TerrariaNPCStream: 30}

const labBin = "1449/Linux/TerrariaServer.bin.x86_64"

func labELF(t *testing.T) string {
	b, e := os.ReadFile("/bin/true")
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}

func TestVanillaTerraria(t *testing.T) {
	s := fixtureGame(t, map[string]string{labBin: labELF(t), "1449/Linux/lib/test": "library", "1449/Windows/ignored": "no"})
	if r, e := InstallVanilla(s, labHost, false); e != nil || r.Applied || r.Port != 7777 {
		t.Fatal(r, e)
	}
	if _, e := os.Stat(s.Output); !os.IsNotExist(e) {
		t.Fatal("preview wrote output")
	}
	r, e := InstallVanilla(s, labHost, true)
	if e != nil || !r.Applied {
		t.Fatal(r, e)
	}
	l, e := gameadmin.TerrariaLaunch(s.Output, fstest.MapFS{"net/tcp": {Data: []byte("local_address\n")}})
	if e != nil || l.Mode != "vanilla" || l.Port != 7777 {
		t.Fatal(l, e)
	}
	if _, e = os.Stat(s.Output + "/lib/test"); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(s.Output + "/ignored"); !os.IsNotExist(e) {
		t.Fatal("wrong platform")
	}
	cfg := s.Output + "/config/serverconfig.txt"
	b, e := os.ReadFile(cfg)
	if e != nil || !bytes.Contains(b, []byte("password=")) {
		t.Fatal("config")
	}
	if _, e = InstallVanilla(s, labHost, true); e == nil {
		t.Fatal("overwrite")
	}
	after, e := os.ReadFile(cfg)
	if e != nil || !bytes.Equal(b, after) {
		t.Fatal("config changed")
	}
}

func TestVanillaReject(t *testing.T) {
	elf := labELF(t)
	for _, entries := range []map[string]string{
		{labBin: "not ELF"}, {labBin: elf, "../outside": "x"}, {labBin: elf, "1449/Linux/runtime.env": "x"},
		{labBin: elf, "1449/Linux/a": "x", "1449/Linux/a/b": "y"}, {labBin: elf, "other/TerrariaServer.bin.x86_64": elf},
	} {
		s := fixtureGame(t, entries)
		for _, apply := range []bool{false, true} {
			if _, e := InstallVanilla(s, labHost, apply); e == nil {
				t.Fatal("invalid package accepted")
			}
		}
		files, e := os.ReadDir(filepath.Dir(s.Output))
		if e != nil || len(files) != 1 {
			t.Fatal("leftovers")
		}
	}
}

func TestVanillaMinecraft(t *testing.T) {
	s := fixtureGame(t, map[string]string{"META-INF/MANIFEST.MF": "Manifest-Version: 1.0\r\nMain-Class: Probe\r\n", "Probe.class": "fixture-content"})
	s.Game = "minecraft"
	s.Version = "1.20.1"
	s.Port = 25575
	wrong := s
	wrong.SHA256 = strings.Repeat("0", 64)
	if _, e := InstallVanilla(wrong, labHost, true); e == nil {
		t.Fatal("wrong hash")
	}
	results := make(chan bool, 2)
	for range 2 {
		go func() { r, e := InstallVanilla(s, labHost, true); results <- e == nil && r.Applied && r.Java == 17 }()
	}
	a, b := <-results, <-results
	if a == b {
		t.Fatal("expected one successful installation")
	}
	for k, v := range map[string]string{"server.properties": "server-port=25575", "runtime.env": "MAX_RAM=2048M", "eula.txt": "eula=false"} {
		data, e := os.ReadFile(filepath.Join(s.Output, k))
		if e != nil || !strings.Contains(string(data), v) {
			t.Fatal(k, e)
		}
	}
	raw, e := os.ReadFile(s.File)
	if e != nil {
		t.Fatal(e)
	}
	raw[bytes.Index(raw, []byte("fixture-content"))] ^= 1
	s.Output += "2"
	s.SHA256 = fmt.Sprintf("%x", sha256.Sum256(raw))
	if e = os.WriteFile(s.File, raw, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = InstallVanilla(s, labHost, true); e == nil {
		t.Fatal("bad CRC")
	}
}

func TestMinecraftInitialHostReserve(t *testing.T) {
	s := fixtureGame(t, map[string]string{"META-INF/MANIFEST.MF": "Manifest-Version: 1.0\r\nMain-Class: Probe\r\n", "Probe.class": "fixture-content"})
	s.Game = "minecraft"
	s.Version = "1.20.1"
	for _, tc := range []struct{ memory, heap int }{{1024, 0}, {1536, 512}, {2048, 1024}, {4096, 2048}} {
		h := labHost
		h.MemoryMiB = tc.memory
		r, e := InstallVanilla(s, h, false)
		if tc.heap == 0 {
			if e == nil {
				t.Fatal("insufficient RAM")
			}
			continue
		}
		if e != nil || r.HeapMiB != tc.heap || r.HeapMiB+512 > h.GameBudget() {
			t.Fatal(tc, r, e)
		}
	}
}
