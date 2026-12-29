package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type panel struct {
	keys                []string
	kind, input, output string
	offset              int
	confirm             bool
}

func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, s)
}
func (m *liveModel) readLogs() {
	id := m.fleet.Servers[m.index].ID
	text, err := m.state.java.Logs(id)
	if err != nil {
		text = "Sem log disponível"
	}
	m.panel.output = text
}
func (m liveModel) panelKey(v tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := v.String()
	if k == "esc" || k == "ctrl+c" {
		if m.panel.confirm {
			m.panel.confirm = false
		} else {
			m.panel = panel{}
			m.msg = ""
		}
		return m, nil
	}
	if m.width < 64 || m.height < 17 {
		return m, nil
	}
	if m.panel.kind == "restaurar" {
		switch k {
		case "up", "down":
			m.panel.confirm = false
			d := 1
			if k == "up" {
				d = -1
			}
			m.panel.offset = (m.panel.offset + len(m.panel.keys) + d) % len(m.panel.keys)
		case "enter":
			if m.panel.confirm {
				m.pending = "restore"
				m.busy = true
				return m, m.perform
			}
			m.panel.confirm = true
		}
		return m, nil
	}
	if m.panel.kind == "logs" {
		switch k {
		case "up":
			m.panel.offset = min(m.panel.offset+1, strings.Count(strings.TrimRight(m.panel.output, "\n"), "\n"))
		case "down":
			m.panel.offset = max(0, m.panel.offset-1)
		case "end":
			m.panel.offset = 0
		}
		return m, nil
	}
	if m.panel.confirm {
		if k == "enter" && lipgloss.Width(m.panel.input) <= m.width-6 {
			m.pending = "command"
			m.busy = true
			m.panel.confirm = false
			m.msg = "Enviando..."
			return m, m.perform
		}
		return m, nil
	}
	switch k {
	case "enter":
		m.panel.input = strings.TrimSpace(m.panel.input)
		if m.panel.input != "" && lipgloss.Width(m.panel.input) <= m.width-6 {
			m.panel.confirm = true
		}
	case "backspace":
		_, n := utf8.DecodeLastRuneInString(m.panel.input)
		m.panel.input = m.panel.input[:len(m.panel.input)-n]
	default:
		if v.Text != "" && printable(v.Text) == v.Text && lipgloss.Width(m.panel.input+v.Text) <= m.width-6 && len(m.panel.input+v.Text) <= 256 {
			m.panel.input += v.Text
		}
	}
	return m, nil
}
func (m liveModel) panelLines() []string {
	id := m.fleet.Servers[m.index].ID
	lines := []string{"CRIAS HUB  /  " + id + "  /  " + m.panel.kind}
	if m.width < 64 || m.height < 17 {
		return append(lines, "Amplie para 64x17 | Esc voltar")
	}
	if m.panel.kind == "restaurar" {
		lines = append(lines, "Mundo: "+m.fleet.Servers[m.index].World, fmt.Sprintf("Backup %d/%d", m.panel.offset+1, len(m.panel.keys)), m.panel.keys[m.panel.offset])
		if m.busy {
			return append(lines, "Verificando e restaurando...")
		}
		if m.panel.confirm {
			return append(lines, "Publicar nova geração? Enter confirma | Esc cancela")
		}
		return append(lines, "↑ ↓ escolher | Enter revisar | Esc voltar")
	}
	rows := strings.Split(strings.TrimRight(m.panel.output, "\n"), "\n")
	end := max(0, len(rows)-m.panel.offset)
	for _, line := range rows[max(0, end-(m.height-8)):end] {
		lines = append(lines, printable(line))
	}
	if m.panel.kind == "logs" {
		return append(lines, "", fmt.Sprintf("↑ ↓ navegar | End seguir | Esc voltar | recuo %d", m.panel.offset))
	}
	lines = append(lines, "", m.msg, "> "+m.panel.input)
	if m.panel.confirm {
		return append(lines, "Enter envia a "+id+" | Esc cancela")
	}
	return append(lines, "Comando sem /  |  Enter revisar  |  Esc voltar")
}
