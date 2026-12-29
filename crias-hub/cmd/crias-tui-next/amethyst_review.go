package main

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
)

// Preserve room for the controls even when an operation returns a long path.
func (m liveModel) messageLines(f *amethyst.Frame, limit int) {
	lines := wrapReport(strings.Split(m.msg, "\n"), f.Width)
	if len(lines) > limit {
		for _, line := range lines[:limit-1] {
			f.Text(line)
		}
		f.Buttons("", button("message", "F8 Ver tudo · "+lines[limit-1]))
		return
	}
	for _, line := range lines {
		f.Text(line)
	}
}
func (m liveModel) openMessage() (tea.Model, tea.Cmd) {
	if m.msg != "" && m.width >= 64 && m.height >= 17 && !m.classic && !m.busy && m.menu == nil && m.pending == "" && !m.help && m.hostView == nil && !m.graph {
		r := amethyst.Report{Title: "Mensagem do Hub", Body: []string{m.msg}, Color: m.color}
		r.Resize(m.width, m.height)
		m.message = &r
	}
	return m, nil
}

func (m liveModel) reviewFrame(f *amethyst.Frame, lines []string, navigate bool) {
	f.Title(" ◆ " + lines[0])
	// The last line always describes the confirmation or the blocker.
	available := m.height - 4
	for _, line := range lines[1:min(len(lines)-1, available)] {
		f.Text(line)
	}
	f.Text(lines[len(lines)-1])
	if navigate {
		f.Buttons("", button("up", "↑ Anterior"), button("down", "↓ Próximo"), button("back", "Esc Voltar"))
	} else {
		f.Buttons("", button("back", "Esc Voltar"))
	}
}

func (m liveModel) infoFrame(f *amethyst.Frame) bool {
	switch {
	case m.help:
		f.Title(" ◆ Ajuda · Minecraft local")
		f.Box("Servidor", "↑↓ escolher  ·  Enter revisar partida ou parada", "Tab ações  ·  C console  ·  L logs  ·  T telemetria", "E perfil  ·  J jogo  ·  O recursos  ·  G histórico")
		f.Box("Manutenção", "B backup  ·  A agenda  ·  R restaurar  ·  P retenção", "I instalar  ·  H versões  ·  U atualizar  ·  V reverter", "F diagnóstico  ·  D disco  ·  M modo de execução")
		f.Text(" F6 host  ·  S serviços  ·  N preparar  ·  Y sincronizar")
		f.Text(" W diagnóstico dos serviços · F8 mensagem completa")
		f.Text(" Q pede confirmação para parar jogos locais ativos.")
	case m.hostView != nil:
		f.Title(" ◆ Sistema · Recursos do host")
		for _, line := range m.hostView {
			f.Text(line)
		}
	case m.graph:
		lines := m.historyLines()
		f.Title(" ◆ " + lines[0])
		for _, line := range lines[1:] {
			f.Text(line)
		}
	default:
		return false
	}
	f.Buttons("", button("back", "Esc voltar"))
	return true
}
