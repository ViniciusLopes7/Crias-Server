package main

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

type packTransport func(*http.Request) (*http.Response, error)

func (f packTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Exercise the menu through its real commands without network access or a game JVM.
func TestLiveNativePack(t *testing.T) {
	var jar bytes.Buffer
	launcher := zip.NewWriter(&jar)
	for name, value := range map[string]string{
		"META-INF/MANIFEST.MF": "Main-Class: net.fabricmc.installer.ServerLauncher\nImplementation-Version: 1.0.3\n",
		"install.properties":   "game-version=1.21\nfabric-loader-version=0.16.14\n",
	} {
		out, err := launcher.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(out, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := launcher.Close(); err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	changed := false
	http.DefaultTransport = packTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "meta.fabricmc.net" {
			t.Fatal(req.URL.Host)
		}
		data := jar.Bytes()
		if changed {
			data = []byte("different distribution")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
	})

	root := t.TempDir()
	t.Setenv("PATH", root+":"+os.Getenv("PATH"))
	sentinel := root + "/called"
	if err := os.WriteFile(root+"/mrpack-install", []byte("#!/bin/sh\ntouch "+sentinel+"\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	file := root + "/qa.mrpack"
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, _ := z.Create("modrinth.index.json")
	w.Write([]byte(`{"formatVersion":1,"game":"minecraft","name":"QA","versionId":"1","dependencies":{"minecraft":"1.21","fabric-loader":"0.16.14"},"files":[]}`))
	w, _ = z.Create("server-overrides/config/example.txt")
	w.Write([]byte("ok"))
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	s, err := instances.Open(root + "/store")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	m := liveModel{width: 64, height: 17, state: &liveState{java: &instances.Java{Ctx: t.Context(), Store: s}}, fleet: s.Fleet(4096)}
	key := func(k rune, txt string) {
		n, c := m.Update(tea.KeyPressMsg{Code: k, Text: txt})
		m = n.(liveModel)
		if c != nil {
			n, _ = m.Update(c())
			m = n.(liveModel)
		}
	}
	key('i', "")
	key('a', "alpha")
	key(tea.KeyEnter, "")
	key('/', file)
	key(tea.KeyEnter, "")
	if m.pack.step != "review" {
		t.Fatal(m.msg, m.pack)
	}
	if !strings.Contains(m.View().Content, "SHA-256 da distribuição") {
		t.Fatal(m.View().Content)
	}
	key(tea.KeyEnter, "")
	if m.busy || s.Entries["alpha"] != nil {
		t.Fatal("consent")
	}
	key('e', "")
	key(tea.KeyEnter, "")
	if s.Entries["alpha"] == nil {
		t.Fatal(m.msg)
	}
	dir, _ := s.Path("alpha")
	b, _ := os.ReadFile(filepath.Join(dir, "config/example.txt"))
	if string(b) != "ok" {
		t.Fatal("override")
	}
	if err = os.Remove(filepath.Join(root, "mrpack-install")); err != nil {
		t.Fatal(err)
	}
	spec, err := s.Profile("beta")
	if err != nil {
		t.Fatal(err)
	}
	m.proposal, err = instances.Review(spec, file, "", false)
	if err != nil {
		t.Fatal(err)
	}
	key('i', "")
	if m.pack.step != "review" || m.pack.plan.base == "" {
		t.Fatal(m.msg)
	}
	key(tea.KeyEsc, "")
	if s.Entries["beta"] != nil || m.pack.step != "" {
		t.Fatal("cancelled review published")
	}
	old := s.Entries["alpha"].Current
	if err = os.MkdirAll(dir+"/mods", 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(dir+"/mods/old.jar", []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(dir+"/config/example.txt", []byte("local"), 0600); err != nil {
		t.Fatal(err)
	}
	key('u', "")
	key('/', file)
	key(tea.KeyEnter, "")
	if m.pack.step != "review" {
		t.Fatal(m.msg)
	}
	key('e', "")
	key('d', "")
	for _, label := range []string{"Removido mods/old.jar", "Preservar config/example.txt", "Backup", "Java recomendado", "Novo fabric"} {
		if !strings.Contains(m.View().Content, label) {
			t.Fatal(label, m.View().Content)
		}
	}
	key(tea.KeyEnter, "")
	if m.busy || m.pack.step != "details" {
		t.Fatal("unexpected confirmation")
	}
	key(tea.KeyEsc, "")
	if !m.pack.review.Accept {
		t.Fatal("lost review")
	}
	changed = true
	key(tea.KeyEnter, "")
	if s.Entries["alpha"].Current != old || !strings.Contains(m.msg, "SHA-256 divergente") {
		t.Fatal(m.msg)
	}
	changed = false
	key('u', "")
	key('/', file)
	key(tea.KeyEnter, "")
	if m.pack.step != "review" {
		t.Fatal(m.msg)
	}
	key('e', "")
	if err = os.WriteFile(file, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	key(tea.KeyEnter, "")
	if s.Entries["alpha"].Current != old || !strings.Contains(m.msg, "alterado") {
		t.Fatal(m.msg)
	}
	if _, err = os.Stat(sentinel); !os.IsNotExist(err) {
		t.Fatal("external installer invoked")
	}
}
