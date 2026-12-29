package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestAmethystInputReview(t *testing.T) {
	t.Setenv("HUB_MOUSE", "1")
	t.Setenv("HUB_UI", "amethyst")
	s := inputSheet{typed: true, secret: true, value: "segredo", context: strings.Repeat("revisar\n", 29)}
	for _, w := range []int{40, 64, 80, 160} {
		s.resize(w, 12)
		f := s.frame()
		if len(f.Lines) > 12 {
			t.Fatal("height")
		}
		for _, l := range f.Lines {
			if strings.Contains(l, "segredo") || ansi.StringWidth(l) >= w {
				t.Fatal("leak or overflow")
			}
		}
		for _, r := range f.Regions {
			if r.ID == "enter" {
				t.Fatal("mouse confirmation")
			}
		}
	}
	update := func(msg tea.Msg) { m, _ := s.Update(msg); s = m.(inputSheet) }
	update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if s.accepted || s.offset == 0 {
		t.Fatal("skipped review")
	}
	update(tea.KeyPressMsg{Code: tea.KeyEnd})
	update(tea.PasteMsg{Content: "bad\nline"})
	update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if s.accepted || s.issue == "" || s.value != "segredo" {
		t.Fatal("invalid paste")
	}
	update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if s.value != "" || s.accepted {
		t.Fatal("secret not cleared")
	}
}

func TestAmethystInputEdit(t *testing.T) {
	t.Setenv("HUB_MOUSE", "1")
	t.Setenv("HUB_UI", "amethyst")
	s := inputSheet{value: "áé"}
	s.resize(64, 17)
	for _, msg := range []tea.Msg{tea.KeyPressMsg{Code: tea.KeyLeft}, tea.KeyPressMsg{Code: tea.KeyBackspace}, tea.PasteMsg{Content: "ç"}} {
		m, _ := s.Update(msg)
		s = m.(inputSheet)
	}
	if s.value != "çé" {
		t.Fatal(s.value)
	}
	for _, r := range s.frame().Regions {
		if r.ID == "enter" {
			m, _ := s.Update(tea.MouseClickMsg{X: r.X, Y: r.Y, Button: tea.MouseLeft})
			if !m.(inputSheet).accepted {
				t.Fatal("click")
			}
			return
		}
	}
	t.Fatal("missing button")
}

func TestModConfigBackupAndConflict(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "mod.json")
	old, newData := []byte(`{"n":1}`), []byte(`{"n":2}`)
	if err := os.WriteFile(path, old, 0600); err != nil {
		t.Fatal(err)
	}
	if _, e := saveConfig(root, root, path, old, []byte("{")); e == nil {
		t.Fatal("invalid JSON")
	}
	dst, e := saveConfig(root, root, path, old, newData)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = saveConfig(root, root, path, old, old); e == nil {
		t.Fatal("stale edit")
	}
	for p, want := range map[string][]byte{path: newData, dst: old} {
		if b, e := os.ReadFile(p); e != nil || !bytes.Equal(b, want) {
			t.Fatal(p, e)
		}
	}
	link := filepath.Join(root, "link.json")
	if e = os.Symlink(path, link); e != nil {
		t.Fatal(e)
	}
	if _, e = readConfig(root, link); e == nil {
		t.Fatal("link")
	}
	for _, p := range []string{"../mod.json", ".env.json", "server.properties", "enabled.json"} {
		if configPath(root, filepath.Join(root, p)) == nil {
			t.Fatal(p)
		}
	}
}
func TestAmethystNetworkScope(t *testing.T) {
	if rule, e := gameRule("192.168.0.8", "25565", "tcp"); e != nil || !strings.Contains(rule, "192.168.0.8/32") {
		t.Fatal(rule, e)
	}
	for _, arg := range [][3]string{{"1.1.1.1", "25565", "tcp"}, {"10.0.0.2", "65536", "udp"}, {"10.0.0.2", "22", "tcp"}, {"10.0.0.1", "7777", "tcp; echo"}} {
		if _, e := gameRule(arg[0], arg[1], arg[2]); e == nil {
			t.Fatal(arg)
		}
	}
	if installComponent("--invalid", nil) == nil {
		t.Fatal("unexpected package")
	}
}
func TestDiscordLocalUnits(t *testing.T) {
	a, b, e := discordUnits("/home/demo/.local/share/hub/discord-123")
	if e != nil || !strings.Contains(a, "-config ") || !strings.Contains(b, "EnvironmentFile=") || strings.Contains(a+b, "TOKEN") || !strings.Contains(b, "After=crias-discord-123-agent.service") {
		t.Fatal(a, b, e)
	}
	for _, dir := range []string{"/home/%h/discord-1", "/tmp/discord-1\nExecStart=x", "../discord-1"} {
		if _, _, e := discordUnits(dir); e == nil {
			t.Fatal(dir)
		}
	}
}
func TestAmethystOutputLimit(t *testing.T) {
	var buf displayBuffer
	b := make([]byte, 2<<20)
	if n, e := buf.Write(b); n != len(b) || e != nil || buf.Len() != 1<<20 || !buf.truncated {
		t.Fatal("unbounded or short write")
	}
}

func TestAmethystJournalBounded(t *testing.T) {
	tail := new(journalTail)
	for _, n := range []int{0, 1, 8192, 32767, 65537, 10} {
		b := bytes.Repeat([]byte("x"), n)
		if m, e := tail.Write(b); e != nil || m != n || len(tail.data) > 32<<10 {
			t.Fatal(n, m, e)
		}
	}
	if len(tail.data) != 32<<10 {
		t.Fatal(len(tail.data))
	}
}

func TestAmethystModCopiesScopedToPath(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "a.toml")
	second := filepath.Join(root, "b.toml")
	if modPrefix(root, first) == modPrefix(root, second) {
		t.Fatal("shared backup prefix")
	}
	if e := os.WriteFile(first, []byte("old"), 0600); e != nil {
		t.Fatal(e)
	}
	dst, e := saveConfig(root, root, first, []byte("old"), []byte("new"))
	if e != nil {
		t.Fatal(e)
	}
	if !strings.HasPrefix(filepath.Base(dst), modPrefix(root, first)) {
		t.Fatal(dst)
	}
}

func TestAmethystDiscordRejectsSourceLink(t *testing.T) {
	root := t.TempDir()
	dest := t.TempDir()
	if err := os.Symlink(dest, filepath.Join(root, "discord-agent")); err != nil {
		t.Fatal(err)
	}
	if err := buildDiscord(root, dest); err == nil {
		t.Fatal("indirect source")
	}
	if _, err := os.Stat(filepath.Join(dest, "runtime")); !os.IsNotExist(err) {
		t.Fatal("left partial build")
	}
}

func TestAmethystNoReviewWithoutOperator(t *testing.T) {
	t.Setenv("HUB_UI", "classic")
	if reviewInput(nil, "test", "confirm") != "" {
		t.Fatal("noninteractive approval")
	}
}
