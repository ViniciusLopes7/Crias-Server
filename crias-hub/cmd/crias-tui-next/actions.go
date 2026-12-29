package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/menusearch"
)

type actionMenu struct {
	query string
	index int
}
type shortcut struct{ key, label string }

func (m liveModel) actions() []shortcut {
	if m.services {
		return []shortcut{
			{"s", "Atualizar estado dos serviços"}, {"c", "Conferir perfil"},
			{"a", "Iniciar serviço"}, {"p", "Parar serviço"}, {"r", "Reiniciar serviço"},
			{"l", "Logs recentes"}, {"e", "Alertas"}, {"b", "Logs do boot"}, {"v", "Backups e agendas"},
		}
	}
	if len(m.fleet.Servers) == 0 {
		return []shortcut{{"i", "Instalar a primeira instância"}, {"f6", "Recursos do host"}}
	}
	start := "Iniciar instância"
	if m.fleet.Running[m.fleet.Servers[m.index].ID] {
		start = "Salvar e parar instância"
	}
	telemetry := "Ativar telemetria"
	if m.telemetry {
		telemetry = "Desativar telemetria"
	}
	return []shortcut{
		{"enter", start}, {"c", "Console do jogo"}, {"l", "Logs recentes"},
		{"b", "Criar backup"}, {"r", "Restaurar backup"}, {"a", "Agenda de backups"}, {"p", "Retenção de backups"},
		{"i", "Instalar instância"}, {"h", "Versões do modpack"}, {"u", "Atualizar modpack"}, {"v", "Reverter atualização"},
		{"e", "Editar perfil"}, {"j", "Configuração do jogo"}, {"f", "Diagnóstico local"},
		{"m", "Alternar modo exclusivo ou simultâneo"}, {"o", "Ajustar recursos"},
		{"t", telemetry}, {"g", "Histórico de uso"}, {"d", "Uso de disco"}, {"f6", "Recursos do host"},
		{"s", "Serviços do host (systemd)"}, {"n", "Provisionar serviços"}, {"y", "Sincronizar serviços"}, {"w", "Diagnóstico de serviços"},
	}
}

func (m liveModel) matches() []shortcut {
	var found []shortcut
	for _, a := range m.actions() {
		if menusearch.Matches(a.label, m.menu.query) {
			found = append(found, a)
		}
	}
	return found
}

// Resolve to the same key as the direct shortcut. Only the panel handles
// confirmations, preconditions and commands.
func (m *liveModel) menuKey(v tea.KeyPressMsg) string {
	k := v.String()
	if k == "esc" || k == "ctrl+c" {
		m.menu = nil
		return ""
	}
	if m.width < 64 || m.height < 17 {
		return ""
	}
	menu := m.menu
	found := m.matches()
	n := len(found)
	switch k {
	case "enter":
		if menu.index < n {
			key := found[menu.index].key
			m.menu = nil
			return key
		}
	case "down", "tab", "up", "shift+tab":
		delta := 1
		if k == "up" || k == "shift+tab" {
			delta = -1
		}
		if n > 0 {
			menu.index = (menu.index + n + delta) % n
		}
	case "home":
		menu.index = 0
	case "end":
		menu.index = max(0, n-1)
	case "backspace":
		r := []rune(menu.query)
		if len(r) > 0 {
			menu.query = string(r[:len(r)-1])
			menu.index = 0
		}
	case "ctrl+u":
		*menu = actionMenu{}
	default:
		if v.Text != "" && len(menu.query) < 48 {
			menu.query += v.Text
			menu.index = 0
		}
	}
	return ""
}

func (m liveModel) menuStart(n int) int {
	rows := m.height - 7
	return max(0, min(m.menu.index-rows/2, n-rows))
}
func (m liveModel) menuLines() []string {
	target := "Local"
	if m.services {
		target = "Serviço"
	}
	if len(m.fleet.Servers) > 0 {
		target += " • " + m.fleet.Servers[m.index].ID
	}
	lines := []string{"CRIAS HUB  /  Ações  /  " + target, "Buscar • " + m.menu.query, ""}
	found := m.matches()
	rows := m.height - 7
	pos := m.menu.index
	start := m.menuStart(len(found))
	if len(found) == 0 {
		lines = append(lines, "Nenhuma ação encontrada. Ctrl+U limpa a busca.")
	}
	for i := start; i < min(len(found), start+rows); i++ {
		mark := " "
		if i == pos {
			mark = "›"
		}
		lines = append(lines, fmt.Sprintf("%s %-6s %s", mark, found[i].key, found[i].label))
	}
	return append(lines, "", fmt.Sprintf("%d/%d  ↑↓ escolher  Enter abrir  Esc voltar", min(pos+1, len(found)), len(found)), "Digite para filtrar  •  Ctrl+U limpar")
}
