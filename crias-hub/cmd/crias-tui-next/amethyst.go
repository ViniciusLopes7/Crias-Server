package main

import (
	"fmt"
	"os"
	"strconv"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func (m liveModel) showOverview() bool {
	return !m.classic && m.width >= 64 && m.height >= 17 && !m.busy && m.pending == "" && m.automatic == "" && !m.graph && !m.services && !m.help && m.hostView == nil && m.edit.mode == "" && m.pack.step == "" && m.panel.kind == "" && m.menu == nil && len(m.fleet.Servers) > 0
}
func (m liveModel) overview() amethyst.Frame {
	f := amethyst.Frame{Width: min(m.width-1, 112), Color: m.color}
	b := func(id, label string) amethyst.Button { return amethyst.Button{ID: id, Label: label} }
	s := m.fleet.Servers[m.index]
	mode := "Exclusivo"
	if m.fleet.Mode == instances.Parallel {
		mode = "Simultâneo"
	}
	f.Title(fmt.Sprintf(" ◆ CRIAS HUB   /   Minecraft   ·   %s   ·   Ativos %d", mode, len(m.fleet.Running)))
	f.Buttons("", b("up", "↑ Anterior"), b("down", "↓ Próximo"), b("tab", "Tab Ações"))
	if m.height >= 20 {
		f.Text("")
	}
	power, status := "Iniciar", "parado"
	if m.fleet.Running[s.ID] {
		power, status = "Parar", "ativo"
	}
	info := []string{"Mundo   " + s.World, fmt.Sprintf("Porta %d   ·   Java %s   ·   Perfil %d MiB", s.Game, amethyst.JavaLabel(s.JavaLabel()), s.Limit), fmt.Sprintf("Heap %d MiB   ·   CPU planejada %d%%", s.Heap, s.CPU)}
	if m.telemetry {
		cpu, rss := "—", "—"
		if u, ok := m.usage[s.ID]; ok && m.fleet.Running[s.ID] {
			if u.Alert != "" {
				status = "! " + u.Alert
			}
			rss = fmt.Sprintf("%.1f", float64(u.RSSBytes)/(1<<20))
			if u.CPUPercent != nil {
				cpu = fmt.Sprintf("%.1f", *u.CPUPercent)
			}
		}
		info = append(info, "CPU %   "+cpu+"     RSS MiB   "+rss)
	}
	f.Box(fmt.Sprintf("%d/%d  %s  ·  %s", m.index+1, len(m.fleet.Servers), s.ID, status), info...)
	if m.height >= 20 {
		f.Text("")
	}
	f.Buttons("enter", b("enter", "Enter "+power), b("c", "C Console"), b("b", "B Backup"))
	telemetry := ""
	if m.telemetry {
		telemetry = "t"
	}
	f.Buttons(telemetry, b("e", "E Perfil"), b("t", "T Telemetria"), b("l", "L Logs"))
	f.Buttons("", b("f6", "F6 Sistema"), b("s", "S Serviços"), b("q", "Q Sair"))
	f.Buttons("", b("j", "J Jogo"), b("a", "A Agenda"), b("r", "R Restaurar"))
	m.messageLines(&f, 1)
	f.Text(" ↑↓ selecionar   ? ajuda   Q sair encerra os jogos locais")
	return f
}

// Do not map a click to Enter on a confirmation. In particular, a second
// mouse press at the same cell must never start a game or accept a backup.
func (m liveModel) pointer(v tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.classic || m.busy || m.width < 64 || m.height < 17 || amethyst.MouseMode() == tea.MouseModeNone {
		return m, nil
	}
	key := func(code rune) (tea.Model, tea.Cmd) { return m.Update(tea.KeyPressMsg{Code: code}) }
	if c, ok := v.(tea.MouseClickMsg); ok && c.Button == tea.MouseRight {
		if m.services || m.pack.step != "" || m.panel.kind != "" || m.edit.mode != "" || m.pending != "" || m.menu != nil || m.help || m.hostView != nil || m.graph {
			return key(tea.KeyEsc)
		}
		return m, nil
	}
	if m.menu != nil {
		if c, ok := v.(tea.MouseClickMsg); ok && c.Button == tea.MouseLeft {
			f := m.actionsFrame()
			id := f.Hit(c.X, c.Y)
			switch id {
			case "back":
				return key(tea.KeyEsc)
			case "clear":
				m.menu = &actionMenu{}
				return m, nil
			}
			if index, err := strconv.Atoi(id); err == nil {
				m.menu.index = index
				return key(tea.KeyEnter)
			}
			return m, nil
		}
	}
	if f, ok := m.subframe(); ok {
		return m.subPointer(f, v)
	}
	if !m.showOverview() && m.menu == nil {
		return m, nil
	}
	switch c := v.(type) {
	case tea.MouseWheelMsg:
		if c.Button == tea.MouseWheelUp {
			return key(tea.KeyUp)
		}
		if c.Button == tea.MouseWheelDown {
			return key(tea.KeyDown)
		}
	case tea.MouseClickMsg:
		if c.Button != tea.MouseLeft || c.X < 0 || c.X >= m.width-1 {
			return m, nil
		}
		f := m.overview()
		id := f.Hit(c.X, c.Y)
		if len(id) == 1 {
			return key(rune(id[0]))
		}
		switch id {
		case "up":
			return key(tea.KeyUp)
		case "down":
			return key(tea.KeyDown)
		case "tab":
			return key(tea.KeyTab)
		case "enter":
			return key(tea.KeyEnter)
		case "message":
			return m.openMessage()
		case "f6":
			return key(tea.KeyF6)
		}
	}
	return m, nil
}

func (m *liveModel) terminalOptions() {
	_, plain := os.LookupEnv("NO_COLOR")
	m.color = !plain
	m.classic = os.Getenv("HUB_UI") == "classic"
}

func (m liveModel) actionsFrame() amethyst.Frame {
	f := amethyst.Frame{Width: min(m.width-1, 112), Color: m.color, Focus: strconv.Itoa(m.menu.index)}
	title := "Minecraft"
	if m.services {
		title = "Serviços"
	}
	if len(m.fleet.Servers) > 0 {
		title += "  /  " + m.fleet.Servers[m.index].ID
	}
	f.Title(" ◆ Ações  /  " + title)
	f.Text(" Buscar • " + m.menu.query)
	f.Text("")
	found := m.matches()
	start := m.menuStart(len(found))
	if len(found) == 0 {
		f.Text(" Nenhuma ação encontrada. Ctrl+U limpa a busca.")
	}
	for i := start; i < min(len(found), start+m.height-7); i++ {
		f.Buttons("", button(strconv.Itoa(i), fmt.Sprintf("%-6s %s", found[i].key, found[i].label)))
	}
	f.Text(fmt.Sprintf(" %d/%d   ↑↓ escolher · Enter abrir · digite para filtrar", min(m.menu.index+1, len(found)), len(found)))
	f.Buttons("", button("clear", "Ctrl+U Limpar"), button("back", "Esc Voltar"))
	return f
}
