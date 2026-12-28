package instances

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNetworkModes(t *testing.T) {
	for ip, kind := range map[string]string{"127.0.0.1": "Local", "192.168.1.2": "LAN", "10.0.2.15": "LAN", "100.64.1.1": "Tailscale", "100.128.0.1": "", "0.0.0.0": "", "::": "", "8.8.8.8": "", "localhost": ""} {
		if networkKind(ip) != kind {
			t.Fatal(ip)
		}
	}
	st := fixtureStore(t)
	old, _ := st.Path("alpha")
	for _, ip := range []string{"0.0.0.0", "8.8.8.8", "127.0.0.2", "::1"} {
		if st.Network("alpha", ip) == nil {
			t.Fatal(ip)
		}
	}
	if path, _ := st.Path("alpha"); path != old {
		t.Fatal("changed on error")
	}
	if err := st.Network("alpha", Loopback); err != nil {
		t.Fatal(err)
	}
	dir, _ := st.Path("alpha")
	if dir == old || properties(dir, st.Entries["alpha"].Server, true) != nil {
		t.Fatal("missing generation")
	}
	data, _ := os.ReadFile(filepath.Join(old, "server.properties"))
	if string(data) != "server-port=25565\n" {
		t.Fatal("mutated old generation")
	}
	token, err := st.Snapshot("backup", "alpha", "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	list, err := Endpoints()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range list[1:] {
		if err = st.Network("alpha", a.IP); err != nil {
			t.Fatal(err)
		}
		if _, err = st.Snapshot("restore", "alpha", "", token, nil); err != nil {
			t.Fatal(err)
		}
		dir, _ = st.Path("alpha")
		if st.Entries["alpha"].Server.Bind != a.IP || properties(dir, st.Entries["alpha"].Server, true) != nil {
			t.Fatal("restore changed network")
		}
	}
}

func TestLegacyMigration(t *testing.T) {
	src := t.TempDir()
	old := "server-ip=\nserver-port=25576\nenable-query=true\nenable-rcon=true\nlevel-name=survival\nmotd=Amigos\n"
	for name, value := range map[string]string{"server.properties": old, "eula.txt": "# accepted previously\neula=true\n", "survival/level.dat": "world", "config/local.toml": "custom", "ops.json": "[]", "mods/exemplo.jar": "mod"} {
		path := filepath.Join(src, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.Create(filepath.Join(src, "server.jar"))
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	tmp := t.TempDir()
	archive, err := os.CreateTemp(t.TempDir(), "stream-")
	if err != nil {
		t.Fatal(err)
	}
	if err = packPrefix(t.Context(), src, archive, "data/"); err != nil {
		t.Fatal(err)
	}
	archive.Close()
	if err = ExtractGame(t.Context(), archive.Name(), tmp); err != nil {
		t.Fatal(err)
	}
	copy := filepath.Join(tmp, "data")
	st := fixtureStore(t)
	e, err := st.Legacy(copy, "legacy", "")
	if err != nil {
		t.Fatal(err)
	}
	if e.Server.World != "survival" || e.Server.Game != 25576 {
		t.Fatal(e)
	}
	if _, err = st.Migrate(t.Context(), copy, e); err != nil {
		t.Fatal(err)
	}
	if _, err = st.Migrate(t.Context(), copy, e); err == nil {
		t.Fatal("overwrite")
	}
	dir, _ := st.Path("legacy")
	if err = properties(dir, e.Server, true); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"survival/level.dat": "world", "config/local.toml": "custom", "mods/exemplo.jar": "mod", "ops.json": "[]", "server.properties": "motd=Amigos"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !strings.Contains(string(b), want) {
			t.Fatal(name, err)
		}
	}
	b, _ := os.ReadFile(filepath.Join(copy, "server.properties"))
	if string(b) != old {
		t.Fatal("source changed")
	}
	if err = os.Symlink("ops.json", filepath.Join(copy, "link")); err != nil {
		t.Fatal(err)
	}
	e.Server.ID = "other"
	if _, err = st.Migrate(t.Context(), copy, e); err == nil || st.Entries["other"] != nil {
		t.Fatal("link accepted")
	}
}
