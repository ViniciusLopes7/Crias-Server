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

func TestWizardCleanInstallRetryAndIsolation(t *testing.T) {
	root := filepath.Join(t.TempDir(), "fleet")
	store, err := instances.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { store.Close() }()
	var jar bytes.Buffer
	z := zip.NewWriter(&jar)
	for name, text := range map[string]string{"META-INF/MANIFEST.MF": "Main-Class: net.fabricmc.installer.ServerLauncher\nImplementation-Version: 1.0.3\n", "install.properties": "game-version=1.21\nfabric-loader-version=0.16.14\n"} {
		w, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = io.WriteString(w, text); e != nil {
			t.Fatal(e)
		}
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	changed := false
	http.DefaultTransport = packTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "meta.fabricmc.net" {
			t.Fatal(req.URL)
		}
		data := jar.Bytes()
		if strings.HasSuffix(req.URL.Path, "/loader/1.21") {
			data = []byte(`[{"loader":{"version":"0.16.14","stable":true}}]`)
		} else if changed {
			data = []byte("changed")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
	})
	m := liveModel{width: 64, height: 17, state: &liveState{java: &instances.Java{Ctx: t.Context(), Store: store}}, fleet: store.Fleet(4096)}
	key := func(code rune, text string) {
		n, c := m.Update(tea.KeyPressMsg{Code: code, Text: text})
		m = n.(liveModel)
		if c != nil {
			n, _ = m.Update(c())
			m = n.(liveModel)
		}
	}
	for _, id := range []string{"alpha", "beta"} {
		key('i', "")
		key('a', id)
		key(tea.KeyEnter, "")
		key('x', "modrinth:demo")
		key(tea.KeyF4, "")
		if !m.pack.optional {
			t.Fatal("optional")
		}
		key(tea.KeyRight, "")
		key('1', "1.21")
		key(tea.KeyRight, "")
		if m.pack.input != "1.21" || m.pack.source != 2 {
			t.Fatal(m.pack)
		}
		key(tea.KeyF3, "")
		if id == "alpha" {
			key(tea.KeyRight, "")
		}
		key(tea.KeyDown, "")
		key(tea.KeyRight, "")
		key(tea.KeyEnter, "")
		key(tea.KeyEnter, "")
		if m.pack.step != "review" || !strings.Contains(m.View().Content, "fabric 0.16.14") || m.pack.plan.optional {
			t.Fatal(m.View().Content)
		}
		key(tea.KeyEnter, "")
		if store.Entries[id] != nil {
			t.Fatal("no EULA")
		}
		if id == "alpha" {
			changed = true
			key('e', "")
			key(tea.KeyEnter, "")
			if store.Entries[id] != nil || m.pack.step != "file" || m.pack.input != "1.21" || m.pack.review != nil {
				t.Fatal("failed retry", m.msg)
			}
			changed = false
			store.Close()
			store, err = instances.Open(root)
			if err != nil {
				t.Fatal(err)
			}
			m = liveModel{width: 64, height: 17, state: &liveState{java: &instances.Java{Ctx: t.Context(), Store: store}}, fleet: store.Fleet(4096)}
			m.pack, err = setupScreen([]string{"-version", "1.20.1"})
			if err != nil {
				t.Fatal(err)
			}
			key('a', id)
			key(tea.KeyEnter, "")
			if m.pack.input != "1.21" || m.pack.source != 2 || m.pack.spec.Heap != 1280 || !strings.Contains(m.msg, "interrompida") {
				t.Fatal(m.pack, m.msg)
			}
			key(tea.KeyEnter, "")
			if m.pack.review == nil || m.pack.review.Accept {
				t.Fatal("stale acceptance")
			}
		}
		key('e', "")
		key(tea.KeyEnter, "")
		if _, err := os.Stat(filepath.Join(root, ".setup-"+id+".json")); !os.IsNotExist(err) {
			t.Fatal("draft not removed", err)
		}
		spec, e := store.UnitProfile(id)
		if e != nil || spec.UnitLoader != "fabric-loader:1.21:0.16.14" || spec.Heap != 1280 || !strings.Contains(m.msg, "127.0.0.1:") {
			t.Fatal(spec, e, m.msg)
		}
		path, e := store.Path(id)
		if e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(path, "eula.txt"))
		if e != nil || string(b) != "eula=true\n" {
			t.Fatal(e)
		}
	}
	a, _ := store.Path("alpha")
	b, _ := store.Path("beta")
	if a == b || store.Entries["alpha"].Server.Game == store.Entries["beta"].Server.Game {
		t.Fatal("isolation")
	}
	spec, _ := store.Profile("third")
	spec.Game = store.Entries["beta"].Server.Game
	if m.checkInstallProfile(spec) == nil {
		t.Fatal("reserved port")
	}
	spec.Game = 25569
	spec.Limit = 8192
	if m.checkInstallProfile(spec) == nil {
		t.Fatal("memory budget")
	}
}

func TestSetupSeed(t *testing.T) {
	store, e := instances.Open(filepath.Join(t.TempDir(), "catalog"))
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	for _, args := range [][]string{{"-version", "1.20.1"}, {"-mrpack", "/tmp/pacote local.mrpack"}} {
		screen, e := setupScreen(args)
		if e != nil {
			t.Fatal(e)
		}
		screen.input = "lab"
		m := liveModel{width: 64, height: 17, pack: screen, state: &liveState{java: &instances.Java{Store: store}}, fleet: store.Fleet(4096)}
		next, cmd := m.packKey(tea.KeyPressMsg{Code: tea.KeyEnter})
		w := next.(liveModel).pack
		if cmd != nil || w.input != args[1] || w.step != "file" || w.review != nil || (w.source == 1) != (args[0] == "-version") {
			t.Fatal(w)
		}
	}
	for _, args := range [][]string{{"-version", "x"}, {"-mrpack", "x.mrpack"}, {"-mrpack", "/tmp/\n.mrpack"}, {"--accept-eula", "1.21"}} {
		if _, e := setupScreen(args); e == nil {
			t.Fatal(args)
		}
	}
}

func TestResumeSmallerSession(t *testing.T) {
	store, e := instances.Open(filepath.Join(t.TempDir(), "store"))
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	d := instances.SetupDraft{Source: "fabric", Input: "1.20.1", CPU: 300, Heap: 4096, Limit: 6144, Game: 25565}
	if e = store.SaveDraft("lab", d); e != nil {
		t.Fatal(e)
	}
	m := liveModel{width: 64, height: 17, state: &liveState{java: &instances.Java{Store: store}}, fleet: store.Fleet(1024), pack: packScreen{step: "id", input: "lab"}}
	m.fleet.Budget.CPU = 75
	next, cmd := m.packKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	n := next.(liveModel)
	s := n.pack.spec
	if cmd != nil || s.CPU != 75 || s.Limit != 1024 || s.Heap != 512 || n.pack.review != nil || n.pack.input != d.Input || !strings.Contains(n.msg, "ajustado") {
		t.Fatal(n.pack, n.msg)
	}
	if saved, e := store.ReadDraft("lab"); e != nil || saved == nil || *saved != d {
		t.Fatal(saved, e)
	}
	s.CPU++
	if n.checkInstallProfile(s) == nil {
		t.Fatal("oversized CPU")
	}
}
