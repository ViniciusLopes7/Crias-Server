package gameadmin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigReviewAndUndo(t *testing.T) {
	for _, c := range []struct{ target, key, from, to string }{
		{"voice", "whisper_distance", "24", "15"},
		{"minecraft", "difficulty", "easy", "hard"},
		{"terraria", "maxplayers", "8", "16"},
	} {
		t.Run(c.target, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, configFiles[c.target])
			content := "# original\r\n" + c.key + "=" + c.from + "\r\npassword=secret\r\n"
			put(t, dir, configFiles[c.target], content)
			read := func() string {
				data, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				return string(data)
			}
			q := Edit{Dir: dir, Target: c.target, Key: c.key, Value: c.to}
			r, e := q.Run()
			if e != nil || r.Applied || r.Confirm == "" || read() != content {
				t.Fatal(r, e)
			}
			q.Confirm = r.Confirm
			put(t, dir, configFiles[c.target], content+"# concurrent")
			if _, e = q.Run(); e == nil {
				t.Fatal("accepted stale review")
			}
			put(t, dir, configFiles[c.target], content)
			r, e = q.Run()
			if e != nil || !r.Applied || read() != strings.Replace(content, c.key+"="+c.from, c.key+"="+c.to, 1) {
				t.Fatal(r, e)
			}
			vault := filepath.Join(dir, ".crias-config", r.Undo)
			st, e := os.Stat(vault)
			if e != nil || st.Mode().Perm() != 0600 {
				t.Fatal(e)
			}
			undo := Edit{Dir: dir, Target: c.target, Undo: r.Undo}
			preview, e := undo.Run()
			if e != nil {
				t.Fatal(e)
			}
			undo.Confirm = preview.Confirm
			if _, e = undo.Run(); e != nil || read() != content {
				t.Fatal(e)
			}
			if _, e = undo.Run(); e == nil {
				t.Fatal("repeated undo")
			}
		})
	}
}
func TestBadConfig(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "server.properties", "server-port=25565\nenable-query=true\nquery.port=24455\n")
	put(t, dir, configFiles["voice"], "port=24454\n")
	for _, port := range []string{"24455", "25565", "1023", "65536", "2000\nport=3000"} {
		if _, e := (Edit{Dir: dir, Target: "voice", Key: "port", Value: port}).Run(); e == nil {
			t.Fatal(port)
		}
	}
	for _, raw := range []string{"k=1\nk=2", "k:1", "k=1\\", "k=1\r\nk=2\n", "k=\x00"} {
		if _, e := patch([]byte(raw), "k", "2"); e == nil {
			t.Fatal("ambiguous input")
		}
	}
	q := Edit{Dir: dir, Target: "minecraft", Key: "rcon.password", Value: "123"}
	if _, e := q.Run(); e == nil {
		t.Fatal("unapproved key")
	}
	q.Key = "view-distance"
	q.Value = "8"
	if e := os.Link(filepath.Join(dir, "server.properties"), filepath.Join(dir, "alias")); e != nil {
		t.Fatal(e)
	}
	if _, e := q.Run(); e == nil {
		t.Fatal("hardlink")
	}
}
