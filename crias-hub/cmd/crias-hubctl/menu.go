package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/menusearch"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"
)

type option struct{ key, label, hint string }
type picker struct {
	sections                []menuSection
	title, summary          string
	items                   []option
	index, width, height    int
	input, answer           string
	help, color             bool
	details                 *amethyst.Report
	keyboardCommit, classic bool
	finished                <-chan struct{}
	stopping                string
}

func interactiveMenu() bool {
	t := os.Getenv("TERM")
	return t != "" && t != "dumb" && term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func (m picker) Init() tea.Cmd {
	if m.finished != nil {
		return pollGame()
	}
	return nil
}
func (m picker) find(s string) int {
	for i, o := range m.items {
		if o.key == s {
			return i
		}
	}
	for i, o := range m.items {
		if strings.HasPrefix(strings.TrimSpace(o.label), s+"  ") {
			return i
		}
	}
	for i, o := range m.items {
		if strings.HasPrefix(o.key, s) || strings.HasPrefix(strings.ToLower(o.label), strings.ToLower(s)) {
			return i
		}
	}
	if _, err := strconv.Atoi(s); err == nil {
		return -1
	}
	if strings.TrimSpace(s) != "" {
		for i, o := range m.items {
			if menusearch.Matches(o.label, s) {
				return i
			}
		}
	}
	return -1
}
func (m picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, mouse := msg.(tea.MouseMsg); mouse && amethyst.MouseMode() == tea.MouseModeNone {
		return m, nil
	}
	if _, ok := msg.(gamePoll); ok && m.finished != nil {
		select {
		case <-m.finished:
			m.answer = "ended"
			return m, tea.Quit
		default:
			return m, pollGame()
		}
	}
	if m.stopping != "" {
		if size, ok := msg.(tea.WindowSizeMsg); ok {
			m.width, m.height = size.Width, size.Height
			m.stopping = ""
			return m, nil
		}
		return m.reviewStop(msg)
	}
	if m.help && m.details != nil {
		switch v := msg.(type) {
		case tea.WindowSizeMsg:
			m.width, m.height = v.Width, v.Height
			m.details.Resize(v.Width, v.Height)
		case tea.KeyPressMsg:
			switch v.String() {
			case "up", "down", "pgup", "pgdown", "home", "end":
			default:
				m.help = false
				m.details = nil
				return m, nil
			}
		}
		next, cmd := m.details.Update(msg)
		if cmd != nil {
			m.help = false
			m.details = nil
		} else {
			r := next.(amethyst.Report)
			m.details = &r
		}
		return m, nil
	}
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = k.Width, k.Height
	case tea.MouseClickMsg:
		if m.width < 30 || m.height < 8 || k.X < 0 || k.X >= m.width-1 {
			return m, nil
		}
		if k.Button == tea.MouseRight && !m.keyboardCommit {
			return m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
		}
		if k.Button != tea.MouseLeft {
			return m, nil
		}
		if m.help {
			m.help = false
			return m, nil
		}
		row := k.Y - 2
		index := m.firstRow() + row
		if m.modern() {
			f := m.frame()
			id := f.Hit(k.X, k.Y)
			switch id {
			case "back":
				return m, tea.Quit
			case "help":
				m.openHelp()
				return m, nil
			}
			n, err := strconv.Atoi(id)
			if err != nil {
				return m, nil
			}
			index = n
		} else if row < 0 || row >= m.rows() {
			return m, nil
		}
		if index >= 0 && index < len(m.items) {
			m.index = index
			m.input = ""
			if m.keyboardCommit {
				return m, nil
			}
			return m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		}
	case tea.MouseWheelMsg:
		if !m.help {
			if k.Button == tea.MouseWheelDown {
				return m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
			}
			if k.Button == tea.MouseWheelUp {
				return m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
			}
		}
	case tea.KeyPressMsg:
		key := k.String()
		if m.finished != nil && !m.help && (key == "esc" || key == "ctrl+c" || key == "q" && m.input == "") {
			m.input = ""
			if m.width >= 30 && m.height >= 8 {
				m.stopping = "6"
			}
			return m, nil
		}
		if key == "ctrl+c" && !m.help {
			return m, tea.Quit
		}
		if key == "?" || key == "f1" {
			if m.help {
				m.help = false
			} else {
				m.openHelp()
			}
			return m, nil
		}
		if m.help {
			m.help = false
			return m, nil
		}
		if key == "esc" || key == "q" && m.input == "" && !m.hasQShortcut() {
			return m, tea.Quit
		}
		if m.width < 30 || m.height < 8 {
			return m, nil
		}
		n := len(m.items)
		switch key {
		case "left", "right":
			if m.modern() && len(m.sections) > 0 {
				m.index = m.index ^ 1
				if m.index >= n {
					m.index = n - 1
				}
			}
		case "up", "shift+tab":
			step := 1
			if key == "up" && m.modern() && len(m.sections) > 0 {
				step = 2
			}
			m.index = (m.index + n - step) % n
		case "down", "tab":
			step := 1
			if key == "down" && m.modern() && len(m.sections) > 0 {
				step = 2
			}
			m.index = (m.index + step) % n
		case "home":
			m.index = 0
		case "end":
			m.index = n - 1
		case "pgup":
			m.index = max(0, m.index-m.rows())
		case "pgdown":
			m.index = min(n-1, m.index+m.rows())
		case "enter":
			if m.title == "Ferramentas" {
				if _, ok := findAction(m.input); ok {
					m.answer = m.input
					return m, tea.Quit
				}
			}
			if m.input != "" && m.find(m.input) < 0 {
				return m, nil
			}
			choice := m.items[m.index].key
			if m.finished != nil && (choice == "6" || choice == "7") {
				m.stopping = choice
				m.input = ""
				return m, nil
			}
			m.answer = choice
			return m, tea.Quit
		default:
			if key == "backspace" {
				if m.input != "" {
					r := []rune(m.input)
					m.input = string(r[:len(r)-1])
				}
			} else if k.Text != "" && len(m.input) < 64 {
				m.input += k.Text
			} else {
				return m, nil
			}
			if i := m.find(m.input); i >= 0 {
				m.index = i
			}
			return m, nil
		}
		m.input = ""
	}
	return m, nil
}
func (m picker) rows() int      { return max(1, m.height-7) }
func cleanText(s string) string { return amethyst.Clean(s) }
func (m picker) firstRow() int  { return max(0, min(m.index-m.rows()/2, len(m.items)-m.rows())) }
func (m picker) View() tea.View {
	if m.help && m.details != nil {
		return m.details.View()
	}
	if m.modern() && !m.help {
		f := m.frame()
		return f.View()
	}
	w := max(0, m.width-1)
	var lines []string
	add := func(s string, active bool) {
		s = ansi.Truncate(cleanText(s), w, "…")
		if active && m.color {
			s = "\x1b[1;38;5;183m" + s + "\x1b[0m"
		}
		lines = append(lines, s)
	}
	if m.width < 30 || m.height < 8 {
		if m.finished != nil {
			add("Amplie para 30x8", false)
		} else {
			add("Amplie para 30x8 • Esc sai", false)
		}
	} else if m.stopping != "" {
		add(m.title, true)
		add(m.summary, false)
		if m.stopping == "7" {
			add("Salvar e reiniciar?", true)
		} else {
			add("Salvar e parar?", true)
		}
		add("Enter confirma · Esc cancela", false)
	} else {
		add("CRIAS HUB  /  "+m.title, true)
		add(m.summary, false)
		cur := m.items[m.index]
		if m.help {
			for _, detail := range []string{cur.label, cur.hint} {
				for _, line := range strings.Split(ansi.Hardwrap(cleanText(detail), w, false), "\n") {
					if len(lines) >= m.height-4 {
						break
					}
					add(line, detail == cur.label)
				}
			}
			add("Digite o número ou o nome", false)
			add("Enter escolhe • Esc volta", false)
			add("Qualquer tecla fecha a ajuda", false)
		} else {
			start := m.firstRow()
			for i := start; i < min(start+m.rows(), len(m.items)); i++ {
				o := m.items[i]
				mark := "  "
				if i == m.index {
					mark = "› "
				}
				add(mark+o.label, i == m.index)
			}
			add("", false)
			hint := cur.hint
			if m.input != "" {
				hint = "Busca • " + m.input
				if a, ok := findAction(m.input); ok && m.title == "Ferramentas" {
					hint = "hub " + m.input + " • " + a.label
				} else if m.find(m.input) < 0 {
					hint = "Sem resultado • " + m.input
				}
			}
			add(fmt.Sprintf("%d/%d  %s", m.index+1, len(m.items), hint), false)
			if m.finished != nil {
				add("Enter abre · Esc revisa saída", false)
			} else if w >= 58 {
				add("↑↓ mover  Digite para buscar  Enter abrir  Esc voltar  ?", false)
			} else if w < 44 {
				add("↑↓  Enter  Esc  ? ajuda", false)
			} else {
				add("↑↓ mover  Enter abrir  Esc voltar  ? ajuda", false)
			}
		}
	}
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	v.MouseMode = amethyst.MouseMode()
	return v
}

// Return to cooked mode before asking for paths, confirmations or sudo.
func pick(title, summary string, items []option, ask func(string) string) string {
	return pickFrom(title, summary, items, ask, nil)
}

// Keep selection only while the parent menu is open. Dynamic lists may change order.
func pickFrom(title, summary string, items []option, ask func(string) string, last *string) string {
	return pickOptions(title, summary, items, ask, last, false)
}
func pickOptions(title, summary string, items []option, ask func(string) string, last *string, keyboardCommit bool) string {
	return pickSections(title, summary, items, ask, last, keyboardCommit, nil)
}
func pickSections(title, summary string, items []option, ask func(string) string, last *string, keyboardCommit bool, sections []menuSection) string {
	if len(items) == 0 {
		return ""
	}
	if !interactiveMenu() {
		fmt.Println(title, summary)
		for _, o := range items {
			fmt.Println(o.label)
		}
		return ask("Opção • Enter volta")
	}
	_, plain := os.LookupEnv("NO_COLOR")
	m := picker{sections: sections, classic: os.Getenv("HUB_UI") == "classic", title: title, summary: summary, items: items, color: !plain, keyboardCommit: keyboardCommit}
	if last != nil {
		for i, item := range items {
			if item.key == *last {
				m.index = i
				break
			}
		}
	}
	out, err := tea.NewProgram(m).Run()
	if err != nil {
		fmt.Printf("Menu interrompido • %q\n", err.Error())
		return ""
	}
	answer := out.(picker).answer
	if last != nil && answer != "" {
		*last = answer
	}
	return answer
}

func numbered(labels ...string) []option {
	items := make([]option, len(labels))
	for i, label := range labels {
		key := strconv.Itoa(i + 1)
		items[i] = option{key, key + "  " + label, label}
	}
	return items
}

const skipField = "\x00"

func chooseValue(title string, values []string, optional bool, ask func(string) string) string {
	var items []option
	if optional {
		items = append(items, option{skipField, "Usar padrão", "Prosseguir sem informar este campo"})
	}
	for _, v := range values {
		items = append(items, option{v, v, title})
	}
	return pick(title, "Selecione uma opção", items, ask)
}

var homeMenu = []option{
	{"0", "0  Primeira instalação guiada", "Revisar o host, as dependências e o jogo"},
	{"1", "1  Novo Minecraft ou modpack", "Vanilla, loaders, arquivo .mrpack ou Modrinth"},
	{"2", "2  Instâncias Minecraft", "Iniciar, trocar e acompanhar servidores locais"},
	{"3", "3  Terraria", "Instalar ou abrir o servidor dedicado"},
	{"4", "4  Recursos e desempenho", "Conferir CPU, memória e ajustes disponíveis"},
	{"5", "5  Limpeza do host", "Revisar pacotes e serviços antes de remover"},
	{"6", "6  Auditoria do host", "Consultar serviços, timers e uso de disco"},
	{"7", "7  Telemetria ao vivo", "Monitorar recursos em tempo real"},
	{"8", "8  Rede, serviços e migração", "Migrar do Bash, publicar Minecraft, configurar boot e recuperação"},
	{"9", "9  Todas as ferramentas", "Backups, versões, arquivos, Modrinth e manutenção"},
}

func (m picker) hasQShortcut() bool {
	for _, item := range m.items {
		if strings.HasPrefix(item.key, "q") || strings.HasPrefix(strings.ToLower(item.label), "q") {
			return true
		}
	}
	return false
}
