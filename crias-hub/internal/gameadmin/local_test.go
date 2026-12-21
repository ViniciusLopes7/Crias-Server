package gameadmin

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func put(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, []byte(content), 0600); e != nil {
		t.Fatal(e)
	}
}

func TestPort(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		game, path, content string
		want                int
	}{
		{"terraria", "config/serverconfig.txt", "# port=12\r\nport = 7778\r\n", 7778},
		{"terraria", "config/serverconfig.txt", "world=x", 7777},
		{"minecraft", "server.properties", "level-name=world", 25565},
		{"minecraft", "server.properties", "server-port=25566", 25566},
		{"minecraft", "server.properties", "server-port=1\nserver-port=2", 0},
		{"minecraft", "server.properties", "server-port:25566", 0},
		{"minecraft", "server.properties", "server-port=65536", 0},
	} {
		put(t, dir, c.path, c.content)
		n, e := Port(dir, c.game)
		if n != c.want || (e == nil) != (c.want != 0) {
			t.Fatal(c, n, e)
		}
	}
}

func TestSockets(t *testing.T) {
	proc := fstest.MapFS{"net/tcp": {Data: []byte("local_address\n0: 0100007F:63DD 0000:0000 01\n")}, "net/tcp6": {Data: []byte("local_address\n0: 00000000:63DE 0000:0000 0A\n")}}
	if ok, e := Listening(proc, 25565); ok || e != nil {
		t.Fatal(ok, e)
	}
	if ok, e := Listening(proc, 25566); !ok || e != nil {
		t.Fatal(ok, e)
	}
	if _, e := Listening(fstest.MapFS{}, 7777); e == nil {
		t.Fatal("missing proc")
	}
}

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "server.properties", "level-name=Mundo Azul")
	put(t, dir, "Mundo Azul/level.dat", "xyz")
	put(t, dir, "worlds/test.wld", "xyz")
	if e := os.Symlink("/tmp", filepath.Join(dir, "Mundo Azul", "link")); e != nil {
		t.Fatal(e)
	}
	for _, game := range []string{"minecraft", "terraria"} {
		rows, e := Files(dir, game, "world")
		if e != nil || len(rows) != 1 || rows[0].Bytes != 3 {
			t.Fatal(rows, e)
		}
	}
	for _, name := range []string{"..", "../escape", "/tmp", "link"} {
		put(t, dir, "server.properties", "level-name="+name)
		if _, e := Files(dir, "minecraft", "world"); e == nil {
			t.Fatal(name)
		}
	}
	if e := os.Symlink("Mundo Azul", filepath.Join(dir, "mods")); e != nil {
		t.Fatal(e)
	}
	if _, e := Files(dir, "minecraft", "mods"); e == nil {
		t.Fatal("linked area")
	}
}

func TestVoice(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "server.properties", "server-port=25565")
	put(t, dir, "config/voicechat/voicechat-server.properties", "port=-1\nwhisper_distance=15\n")
	put(t, dir, "mods/SimpleVoiceChat.jar", "fixture")
	proc := fstest.MapFS{"net/udp": {Data: []byte("local_address\n0: 00000000:63DD 0000:0000 07\n")}}
	r, e := Voice(dir, proc)
	if e != nil || !r.JarDetected || !r.BoundUDP || r.Port != 25565 || r.WhisperDistance != "15" || r.MaxDistance != "48" {
		t.Fatal(r, e)
	}
}
