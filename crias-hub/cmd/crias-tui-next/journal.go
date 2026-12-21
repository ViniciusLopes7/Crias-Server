package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/journal"
	"strings"
)

// Retain a small tail, including when the JVM prints very long stack traces.
type logTail []byte

func (b *logTail) Write(p []byte) (int, error) {
	const limit = 32768
	n := len(p)
	if n >= limit {
		*b = append((*b)[:0], p[n-limit:]...)
	} else {
		drop := max(0, len(*b)+n-limit)
		*b = append((*b)[drop:], p...)
	}
	return n, nil
}

type logView struct {
	mode   string
	lines  []string
	offset int
}

func (m liveModel) readJournal() tea.Msg {
	var out, diag logTail
	mode := m.logs.mode
	err := journal.Read(m.state.java.Ctx, m.fleet.Servers[m.index].Unit(), mode, &out, &diag)
	body := strings.TrimSpace(string(out))
	if len(diag) > 0 {
		body += "\n" + strings.TrimSpace(string(diag))
	}
	if err != nil {
		body += "\n" + err.Error()
	}
	if body == "" {
		body = "Sem mensagens acessíveis."
	}
	return logView{mode: mode, lines: strings.Split(strings.TrimSpace(body), "\n")}
}
func (m liveModel) logLines() []string {
	lines := []string{m.fleet.Servers[m.index].Unit() + " | " + m.logs.mode, "l recentes  e alertas  b boot  ↑ ↓ rolar  Esc voltar"}
	if m.busy {
		return append(lines, "Consultando journal...")
	}
	end := len(m.logs.lines) - m.logs.offset
	return append(lines, m.logs.lines[max(0, end-max(1, m.height-4)):end]...)
}
