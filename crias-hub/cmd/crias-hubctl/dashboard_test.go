package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/charmbracelet/x/ansi"
)

func TestDashboardGeometry(t *testing.T) {
	t.Setenv("HUB_MOUSE", "1")
	t.Setenv("HUB_UI", "")
	for _, size := range [][2]int{{1, 1}, {30, 8}, {64, 17}, {80, 24}, {100, 28}, {120, 32}, {160, 40}} {
		for _, system := range []bool{false, true} {
			for _, catalog := range [][]instances.Server{nil, instances.Demo().Fleet.Servers} {
				m := dashboard{width: size[0], height: size[1], catalog: catalog, system: system, color: true}
				if len(catalog) > 0 {
					m.selected = catalog[0].ID
				}
				m.defaultFocus()
				f := m.frame()
				if len(f.Lines) >= m.height && m.height >= 17 {
					t.Fatal(size, f.Lines)
				}
				for _, l := range f.Lines {
					if ansi.StringWidth(l) >= m.width {
						t.Fatal(size, l)
					}
				}
				if m.width < 64 {
					if _, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd != nil || len(f.Regions) > 0 {
						t.Fatal("hidden action")
					}
					continue
				}
				for _, r := range f.Regions {
					for _, x := range []int{r.X, r.X + r.Width - 1} {
						next, cmd := m.Update(tea.MouseClickMsg{X: x, Y: r.Y, Button: tea.MouseLeft})
						got := next.(dashboard)
						if r.ID == "games" || r.ID == "host" {
							if got.system != (r.ID == "host") || (cmd != nil) != got.system {
								t.Fatal(r)
							}
						} else if got.answer != r.ID || cmd == nil {
							t.Fatal(size, r, got.answer)
						}
					}
					if f.Hit(r.X+r.Width, r.Y) != "" {
						t.Fatal("gap", r)
					}
				}
			}
		}
	}
}
func TestDashboardSearchAndFallback(t *testing.T) {
	m := dashboard{width: 80, height: 24}
	m.defaultFocus()
	for _, r := range "instancias" {
		next, _ := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		m = next.(dashboard)
	}
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || next.(dashboard).answer != "2" {
		t.Fatal("search")
	}
	t.Setenv("HUB_MOUSE", "0")
	next, cmd = m.Update(tea.MouseClickMsg{X: 60, Y: 1, Button: tea.MouseLeft})
	if cmd != nil || next.(dashboard).system || m.View().MouseMode != tea.MouseModeNone {
		t.Fatal("mouse disabled")
	}
}
func TestDashboardCatalogLock(t *testing.T) {
	dir := t.TempDir()
	area := filepath.Join(dir, "instances")
	var m dashboard
	m.load(dir, instances.ResourceReport{})
	if _, err := os.Stat(area); !os.IsNotExist(err) {
		t.Fatal("created catalog")
	}
	st, err := instances.Open(area)
	if err != nil {
		t.Fatal(err)
	}
	m.load(dir, instances.ResourceReport{})
	st.Close()
	if !strings.Contains(m.problem, "indisponível") {
		t.Fatal("busy not reported")
	}
	m.load(dir, instances.ResourceReport{})
	st, err = instances.Open(area)
	if err != nil {
		t.Fatal(err)
	}
	st.Close()
}
func TestPickerMouseRows(t *testing.T) {
	t.Setenv("HUB_UI", "")
	t.Setenv("HUB_MOUSE", "1")
	m := picker{width: 64, height: 10, items: homeMenu, index: 8, input: "backup", title: "Ferramentas"}
	click := tea.MouseClickMsg{X: 3, Y: 2, Button: tea.MouseLeft}
	n, cmd := m.Update(click)
	if cmd == nil || n.(picker).answer != "7" {
		t.Fatal(n)
	}
	m.keyboardCommit = true
	n, cmd = m.Update(click)
	if cmd != nil || n.(picker).answer != "" || n.(picker).index != 7 {
		t.Fatal("protected action")
	}
	m.help = true
	if _, cmd = m.Update(click); cmd != nil {
		t.Fatal("help clicked through")
	}
}
func TestProcessSnapshot(t *testing.T) {
	proc := fstest.MapFS{"333/status": {Data: []byte("Name:\tfoo\x1bX\nState:\tS (sleeping)\nUid:\t110 110\nVmRSS:\t256 kB\n")}, "20/status": {Data: []byte("Name: java\nVmRSS: 8192 kB\n")}, "8/status": {Data: []byte("Name: kernel\n")}, "self/status": {Data: []byte("Name: duplicate")}, "404/gone": {}}
	rows, err := readProcesses(proc)
	if err != nil || len(rows) != 3 || rows[0].pid != 20 || rows[1].uid != "110" || strings.Contains(rows[1].name, "\x1b") || rows[2].rssKiB != -1 {
		t.Fatal(rows, err)
	}
}
func TestProcessFilterNavigation(t *testing.T) {
	t.Setenv("HUB_MOUSE", "1")
	t.Setenv("HUB_UI", "")
	p := processList{width: 64, height: 17, all: []processInfo{{pid: 1, name: "init"}, {pid: 23, name: "Java"}, {pid: 45, name: "java"}}}
	p.filter()
	send := func(msg tea.Msg) {
		next, cmd := p.Update(msg)
		if cmd != nil {
			t.Fatal("unexpected exit")
		}
		p = next.(processList)
	}
	send(tea.KeyPressMsg{Code: 'j', Text: "j"})
	if len(p.rows) != 2 || p.rows[0].pid != 23 {
		t.Fatal(p.rows)
	}
	send(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if p.index != 1 {
		t.Fatal(p.index)
	}
	send(tea.MouseClickMsg{X: 2, Y: 3, Button: tea.MouseLeft})
	if p.index != 0 {
		t.Fatal("click")
	}
	send(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if len(p.rows) != 0 || !strings.Contains(p.View().Content, "Nenhum processo") {
		t.Fatal("empty")
	}
	send(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	send(tea.KeyPressMsg{Code: '5', Text: "5"})
	if len(p.rows) != 1 || p.rows[0].pid != 45 {
		t.Fatal(p.rows)
	}
}

func TestExplicitSearchKeepsShortcutsAsText(t *testing.T) {
	for query, want := range map[string]string{"rede": "8", "servicos": "8", "primeira": "0"} {
		m := dashboard{width: 64, height: 17, system: true, catalog: instances.Demo().Fleet.Servers}
		send := func(v tea.Msg) tea.Cmd { n, c := m.Update(v); m = n.(dashboard); return c }
		send(tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl})
		send(tea.KeyPressMsg{Code: tea.KeyBackspace})
		for _, ch := range query {
			if send(tea.KeyPressMsg{Code: ch, Text: string(ch)}) != nil {
				t.Fatal(query)
			}
		}
		send(tea.MouseClickMsg{Button: tea.MouseLeft, X: 0, Y: 0})
		if m.query != query || send(tea.KeyPressMsg{Code: tea.KeyEnter}) == nil || m.answer != want {
			t.Fatal(query, m)
		}
	}
}

func TestPickerDetailsLongHint(t *testing.T) {
	t.Setenv("HUB_UI", "amethyst")
	m := picker{width: 64, height: 17, title: "Teste", items: []option{{"x", "Opção", strings.Repeat("texto ", 400) + "final"}}}
	send := func(k rune) {
		n, c := m.Update(tea.KeyPressMsg{Code: k})
		m = n.(picker)
		if c != nil || m.answer != "" {
			t.Fatal("action leaked")
		}
	}
	send('?')
	send(tea.KeyEnd)
	if !strings.Contains(m.View().Content, "final") {
		t.Fatal(m.View().Content)
	}
	send(tea.KeyEnter)
	if m.help || m.details != nil {
		t.Fatal("report still active")
	}
}

func TestDashboardSearchClick(t *testing.T) {
	t.Setenv("HUB_MOUSE", "1")
	t.Setenv("HUB_UI", "amethyst")
	m := dashboard{width: 64, height: 17, system: true, query: "recursos", focus: "ram"}
	for _, b := range m.frame().Regions {
		if b.ID == "result" {
			n, c := m.Update(tea.MouseClickMsg{X: b.X, Y: b.Y, Button: tea.MouseLeft})
			if c == nil || n.(dashboard).answer != "4" {
				t.Fatal(n)
			}
			return
		}
	}
	t.Fatal("missing search result")
}
