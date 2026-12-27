package instances

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVoiceIsolation(t *testing.T) {
	dir := t.TempDir()
	c, e := net.ListenUDP("udp4", &net.UDPAddr{})
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	s := Server{Voice: c.LocalAddr().(*net.UDPAddr).Port}
	if err := os.MkdirAll(filepath.Join(dir, "mods"), 0700); err != nil {
		t.Fatal(err)
	}
	put := func(path, data string) {
		t.Helper()
		if e := os.WriteFile(filepath.Join(dir, path), []byte(data), 0600); e != nil {
			t.Fatal(e)
		}
	}
	put("mods/voicechat-addon.jar", "")
	if ok, e := voicePort(dir, s, true); ok || e != nil {
		t.Fatal(ok, e)
	}
	put("mods/voicechat-forge-1.20.jar", "")
	if ok, e := voicePort(dir, s, true); !ok || e != nil {
		t.Fatal(ok, e)
	}
	if e := CheckVoice(dir, s); e == nil || !strings.Contains(e.Error(), "UDP") {
		t.Fatal(e)
	}
	put(voiceConfig, "# port=0\nport=-1\nmax_voice_distance=40\n")
	if _, e := voicePort(dir, s, false); e == nil {
		t.Fatal("mismatch")
	}
	if _, e := voicePort(dir, s, true); e != nil {
		t.Fatal(e)
	}
	if _, e := voicePort(dir, s, false); e != nil {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(filepath.Join(dir, voiceConfig)); e != nil || !strings.Contains(string(b), "max_voice_distance=40") {
		t.Fatal(e, string(b))
	}
	put(voiceConfig, "port=1\nport=2\n")
	if _, e := voicePort(dir, s, true); e == nil {
		t.Fatal("duplicate")
	}
	name := filepath.Join(dir, voiceConfig)
	if e := os.Remove(name); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(filepath.Join(dir, "mods/voicechat-addon.jar"), name); e != nil {
		t.Fatal(e)
	}
	if _, e := voicePort(dir, s, true); e == nil {
		t.Fatal("link")
	}
}

func TestForgeSaveLog(t *testing.T) {
	for _, tag := range []string{"", " [minecraft/MinecraftServer]", " [minecraft/DedicatedServer]", " [other/chat]"} {
		m := serverLine.FindStringSubmatch("[10:14:28] [Server thread/INFO]" + tag + ": Saved the game")
		if (len(m) == 2 && m[1] == "Saved the game") == strings.Contains(tag, "other") {
			t.Fatal(tag, m)
		}
	}
}
