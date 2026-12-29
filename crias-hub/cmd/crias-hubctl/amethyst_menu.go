package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
)

type gamePoll struct{}
type menuSection struct {
	start int
	title string
}

func pollGame() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return gamePoll{} })
}

func (m picker) modern() bool { return !m.classic && m.width >= 64 && m.height >= 17 }
func (m *picker) openHelp() {
	m.help = true
	if !m.modern() {
		return
	}
	cur := m.items[m.index]
	r := amethyst.Report{Title: "Detalhes · " + m.title, Color: m.color, Body: []string{cur.label, cur.hint, "", m.summary, "", "Esc volta à lista. Enter na lista abre a opção."}}
	r.Resize(m.width, m.height)
	m.details = &r
}
func (m picker) frame() amethyst.Frame {
	f := amethyst.Frame{Width: min(112, m.width-1), Color: m.color, Focus: strconv.Itoa(m.index)}
	f.Title(" ◆ CRIAS HUB   /   " + m.title)
	f.Text(" " + m.summary)
	if m.stopping != "" {
		prompt := "Salvar e parar o servidor?"
		if m.stopping == "7" {
			prompt = "Salvar e encerrar para reiniciar?"
		}
		f.Box("Terraria · sessão local", prompt, "Enter envia exit ao jogo · Esc mantém o servidor ativo")
		f.Buttons("", amethyst.Button{ID: "cancel", Label: "Continuar jogando"})
		return f
	}
	item := func(i int) amethyst.Button { return amethyst.Button{ID: strconv.Itoa(i), Label: m.items[i].label} }
	if len(m.sections) > 0 {
		for i := 0; i < len(m.items); i += 2 {
			for _, section := range m.sections {
				if section.start == i {
					f.Text(" " + section.title)
				}
			}
			cells := []amethyst.Button{item(i)}
			if i+1 < len(m.items) {
				cells = append(cells, item(i+1))
			}
			f.Buttons("", cells...)
		}
	} else {
		start := m.firstRow()
		for i := start; i < min(start+m.rows(), len(m.items)); i++ {
			f.Buttons("", item(i))
		}
	}
	hint := m.items[m.index].hint
	if m.input != "" {
		hint = "Busca • " + m.input
		if a, ok := findAction(m.input); ok && m.title == "Ferramentas" {
			hint = "hub " + m.input + " • " + a.label
		} else if m.find(m.input) < 0 {
			hint = "Sem resultado • " + m.input
		}
	}
	f.Text(fmt.Sprintf(" %d/%d  %s", m.index+1, len(m.items), hint))
	if m.keyboardCommit {
		f.Text(" Clique seleciona · Enter abre · Esc revisa a saída")
	} else {
		f.Buttons("", amethyst.Button{ID: "help", Label: "? Detalhes"}, amethyst.Button{ID: "back", Label: "Esc Voltar"})
		f.Text(" ↑↓ ou roda move · digite para buscar · clique ou Enter abre")
	}
	return f
}

func (m picker) reviewStop(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.KeyPressMsg:
		switch v.String() {
		case "enter":
			if m.width >= 30 && m.height >= 8 {
				m.answer = m.stopping
				return m, tea.Quit
			}
		case "esc", "q", "ctrl+c":
			m.stopping = ""
		}
	case tea.MouseClickMsg:
		if v.Button == tea.MouseRight {
			m.stopping = ""
		} else if m.modern() && v.Button == tea.MouseLeft {
			f := m.frame()
			if f.Hit(v.X, v.Y) == "cancel" {
				m.stopping = ""
			}
		}
	}
	return m, nil
}

func serverSessionChoice(mode string, pid, port int, finished <-chan struct{}, ask func(string) string) string {
	opts := numbered("Ver console", "Jogadores", "Salvar", "Enviar aviso", "Comando do jogo", "Salvar e parar", "Salvar e reiniciar")
	if !interactiveMenu() {
		return pickOptions("Servidor "+mode, fmt.Sprintf("PID %d • TCP %d • Enter salva e encerra", pid, port), opts, ask, nil, true)
	}
	_, plain := os.LookupEnv("NO_COLOR")
	m := picker{title: "Terraria · " + mode, summary: fmt.Sprintf("Sessão local • PID %d • TCP %d", pid, port), items: opts, keyboardCommit: true, finished: finished, color: !plain, classic: os.Getenv("HUB_UI") == "classic"}
	out, err := tea.NewProgram(m).Run()
	if err != nil {
		fmt.Printf("Terminal interrompido. Solicitando encerramento do jogo. %q\n", err.Error())
		return "6"
	}
	return out.(picker).answer
}
