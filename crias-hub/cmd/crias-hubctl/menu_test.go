package main

import (
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestPickerNavigation(t *testing.T) {
	m := picker{items: homeMenu, width: 64, height: 10}
	press := func(code rune, text string) tea.Cmd {
		next, cmd := m.Update(tea.KeyPressMsg{Code: code, Text: text})
		m = next.(picker)
		return cmd
	}
	press(tea.KeyUp, "")
	if m.index != 9 || !strings.Contains(m.View().Content, "Todas as ferramentas") {
		t.Fatal(m.View().Content)
	}
	press('?', "?")
	if !m.help {
		t.Fatal("help")
	}
	if press(tea.KeyEnter, "") != nil || m.answer != "" || m.help {
		t.Fatal("help leaked Enter")
	}
	press(tea.KeyHome, "")
	press('4', "4")
	if press(tea.KeyEnter, "") == nil || m.answer != "4" {
		t.Fatal(m.answer)
	}
	m = picker{title: "Ferramentas", items: numbered("Servidores", "Arquivos"), height: 12, width: 54}
	for _, r := range "backup" {
		press(r, string(r))
	}
	if press(tea.KeyEnter, "") == nil || m.answer != "backup" {
		t.Fatal(m.answer)
	}
	m = picker{items: []option{{"alpha", "alpha", ""}, {"zulu", "zulu", ""}}, height: 12, width: 54}
	press('z', "z")
	if m.index != 1 {
		t.Fatal("prefix")
	}
	press('x', "x")
	if press(tea.KeyEnter, "") != nil || m.answer != "" {
		t.Fatal("invalid search selected a server")
	}
	if press(tea.KeyEsc, "") == nil || m.answer != "" {
		t.Fatal("cancel")
	}
}
func TestPickerSizeAndSanitization(t *testing.T) {
	for _, width := range []int{0, 1, 24, 30, 48, 80, 110} {
		for _, height := range []int{1, 7, 8, 12, 24} {
			m := picker{title: "Servidor\n\x1b]2;bad\a", items: numbered(strings.Repeat("漢ç", 90)), width: width, height: height}
			v := m.View().Content
			if !utf8.ValidString(v) || strings.ContainsAny(v, "\x1b\a") || len(strings.Split(v, "\n")) > height {
				t.Fatal(width, height, v)
			}
			for _, line := range strings.Split(v, "\n") {
				if ansi.StringWidth(line) > max(0, width-1) {
					t.Fatal(width, line)
				}
			}
			_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if (width < 30 || height < 8) && cmd != nil {
				t.Fatal("accepted hidden choice")
			}
		}
	}
}
func TestPanelReport(t *testing.T) {
	data := `{"MemoryMiB":2048,"server":{"Name":"abc\u001b[31m\n","Applied":false},"copies":[{"bytes":9007199254740993}],"empty":[]}`
	var b strings.Builder
	if err := renderJSON(&b, strings.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Memória total (MiB)", "2048", "Servidor", "Nome", "não", "9007199254740993", "nenhum item"} {
		if !strings.Contains(b.String(), s) {
			t.Fatal(s, b.String())
		}
	}
	if strings.ContainsAny(b.String(), "\x1b{}") {
		t.Fatal(b.String())
	}
	for _, bad := range []string{`{"x":`, `[] []`, strings.Repeat("[", 80) + strings.Repeat("]", 80)} {
		if renderJSON(&b, strings.NewReader(bad)) == nil {
			t.Fatal("invalid report accepted")
		}
	}
}

func TestPortugueseMenuSearch(t *testing.T) {
	m := picker{items: homeMenu}
	for query, want := range map[string]int{"MIGRACAO": 8, "minecraft instancias": 2, "guiada": 0, "desempenho": 4, "xyz": -1} {
		if got := m.find(query); got != want {
			t.Errorf("%s: %d", query, got)
		}
	}
	m.width, m.height, m.help = 30, 8, true
	m.items = numbered(strings.Repeat("漢ç", 120))
	lines := strings.Split(m.View().Content, "\n")
	if len(lines) > 7 || !strings.Contains(lines[len(lines)-1], "fecha") {
		t.Fatal(lines)
	}
}

func TestServiceSummary(t *testing.T) {
	got := serviceSummary("Restart=on-failure\nUnitFileState=enabled\nActiveState=failed\n")
	if got != "Falhou • Boot sim • Recuperação após falha" {
		t.Fatal(got)
	}
	if got := serviceSummary("ActiveState=maintenance"); got != "maintenance • Boot ? • Recuperação ?" {
		t.Fatal(got)
	}
}
