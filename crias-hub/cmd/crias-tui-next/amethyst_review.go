package main

import (
	"fmt"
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
		if strings.HasPrefix(line, "Falha:") && len(line)+3 <= f.Width {
			f.Warning(line)
		} else {
			f.Text(line)
		}
	}
}
func (m liveModel) openMessage() (tea.Model, tea.Cmd) {
	if m.width < 64 || m.height < 17 || m.classic || m.busy || m.menu != nil || m.pending != "" || m.help || m.hostView != nil || m.graph {
		return m, nil
	}
	r := amethyst.Report{Title: "Mensagem do Hub", Body: []string{m.msg}, Color: m.color}
	switch {
	case m.logs.mode != "":
		r.Title = "Diário · trecho capturado"
		r.Body = m.logs.lines
	case m.panel.kind == "logs":
		r.Title = "Logs · trecho capturado"
		r.Body = []string{m.panel.output}
	case m.backupPanel.open:
		r.Title = "Agendas · diretório e diagnóstico"
		r.Body = []string{m.fleet.Servers[m.index].TimerOutput() + "/archives"}
		if err := m.backupPanel.err; err != nil {
			r.Body = append(r.Body, err.Error())
		}
	case m.msg == "":
		return m, nil
	}
	r.Resize(m.width, m.height)
	m.message = &r
	return m, nil
}

func (m liveModel) reviewFrame(f *amethyst.Frame, lines []string, navigate bool) {
	f.Title(" ◆ " + lines[0])
	// The last line always describes the confirmation or the blocker.
	available := m.height - 3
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

// Busy operations never expose the controls of the previous screen.
func (m liveModel) progressFrame() amethyst.Frame {
	f := amethyst.Frame{Width: min(112, m.width-1), Color: m.color}
	title := "Minecraft"
	if m.index >= 0 && m.index < len(m.fleet.Servers) {
		title += " · " + m.fleet.Servers[m.index].ID
	}
	label := map[string]string{
		"start":     "Iniciando servidor",
		"stop":      "Salvando e parando servidor",
		"restart":   "Reiniciando serviço",
		"backup":    "Criando backup",
		"restore":   "Restaurando backup",
		"rollback":  "Revertendo atualização",
		"command":   "Enviando comando",
		"sync":      "Sincronizando arquivos",
		"provision": "Preparando instâncias",
		"storage":   "Conferindo armazenamento",
		"tune":      "Salvando ajustes",
	}[m.pending]
	switch {
	case m.automatic != "":
		title = "Backup agendado"
		label = "Criando cópia de " + m.automatic
	case m.pack.step != "":
		title = "Minecraft · " + m.pack.spec.ID
		label = "Verificando origem e distribuição"
		if m.pending == "install" || m.pending == "update" {
			label = "Instalando a nova geração"
		}
	case label != "":
	case m.logs.mode != "":
		label = "Consultando diário do serviço"
	case m.backupPanel.open:
		label = "Consultando agendas de backup"
	case m.services:
		label = "Consultando serviços do sistema"
	case m.edit.mode == "f":
		label = "Executando diagnóstico"
	case m.edit.mode == "p" && !m.edit.reviewing:
		label = "Conferindo cópias e gerações"
	case m.edit.mode == "p":
		label = "Aplicando retenção"
	case m.edit.mode == "j" && !m.edit.reviewing:
		label = "Lendo configurações do jogo"
	case m.edit.mode != "":
		label = "Salvando configuração"
	default:
		label = "Processando solicitação"
	}
	f.Title(" ◆ " + title)
	f.Box("Em andamento", label, fmt.Sprintf("Tempo decorrido · %d s", m.busyTicks))
	return f
}
