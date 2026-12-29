package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/hubversion"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/metrics"
)

type dashboard struct {
	root                    string
	cpu                     metrics.CPUCollector
	usage, disk             string
	pending, stale          bool
	width, height           int
	system, color           bool
	focus, selected, answer string
	query                   string
	searching               bool
	host                    instances.ResourceReport
	catalog                 []instances.Server
	backups                 map[string]int
	problem                 string
}

func (m *dashboard) load(root string, h instances.ResourceReport) {
	m.host = h
	m.root = root
	m.pending = false
	m.stale = false
	m.sample()
	m.catalog = nil
	m.problem = ""
	m.backups = nil
	m.answer = ""
	area := filepath.Join(root, "instances")
	// Merely opening the dashboard must not initialize a game catalog.
	if _, err := os.Lstat(filepath.Join(area, "registry.json")); os.IsNotExist(err) {
		m.selected = ""
		return
	}
	st, err := instances.Open(area)
	if err != nil {
		m.problem = "Catálogo indisponível • " + err.Error()
		return
	}
	defer st.Close()
	m.catalog = st.Fleet(0).Servers
	m.backups = make(map[string]int)
	for id, e := range st.Entries {
		m.backups[id] = len(e.Backups)
	}
	if _, ok := st.Entries[m.selected]; !ok {
		m.selected = ""
		if len(m.catalog) > 0 {
			m.selected = m.catalog[0].ID
		}
	}
}
func (m dashboard) selectedServer() (instances.Server, bool) {
	for _, s := range m.catalog {
		if s.ID == m.selected {
			return s, true
		}
	}
	return instances.Server{}, false
}

type dashboardTick struct{}

func (m *dashboard) sample() {
	now := time.Now()
	m.usage, m.disk = "…", "n/d"
	if v := m.cpu.Read(os.DirFS("/proc"), now); v.Diagnostic(metrics.Percent) == metrics.Available {
		m.usage = fmt.Sprintf("%.1f%%", v.Value)
	}
	if d := metrics.Space(m.root, now); d.Available.Diagnostic(metrics.Bytes) == metrics.Available {
		m.disk = fmt.Sprintf("%.1f GiB livres", d.Available.Value/(1<<30))
	}
}
func (m dashboard) Init() tea.Cmd {
	if !m.system {
		return nil
	}
	return tea.Tick(2*time.Second, func(time.Time) tea.Msg { return dashboardTick{} })
}
func (m dashboard) frame() amethyst.Frame {
	f := amethyst.Frame{Width: max(0, min(112, m.width-1)), Color: m.color, Focus: m.focus}
	if m.width < 64 || m.height < 17 {
		f.Text("Amplie para 64×17 • F2 menu • Esc sair")
		return f
	}
	b := func(id, label string) amethyst.Button { return amethyst.Button{ID: id, Label: label} }
	if m.searching || m.query != "" {
		f.Focus = ""
	}
	f.Title(" ◆ CRIAS HUB   /   " + hubversion.Candidate + "     ·     Amethyst Grafite")
	active := "games"
	if m.system {
		active = "host"
	}
	f.Buttons(active, b("games", " Servidores"), b("host", " Sistema  F6"))
	space := func() {
		if m.height >= 21 {
			f.Text("")
		}
	}
	space()
	if m.system {
		h := m.host
		title := "Notebook · recursos detectados"
		if m.stale {
			title = "Amostra anterior · falha ao atualizar RAM"
		}
		f.Box(title,
			fmt.Sprintf("RAM total     %6d MiB     Disponível     %6d MiB", h.MemoryMiB, h.AvailableMiB),
			fmt.Sprintf("Reserva       %6d MiB     Margem inicial %6d MiB", h.HostReserve(), h.StartMargin()),
			fmt.Sprintf("Jogos         %6d MiB     Para partida  %6d MiB", h.GameBudgetMiB, h.StartBudget()),
			fmt.Sprintf("CPU host %s  ·  Disco do Hub %s", m.usage, m.disk))
		space()
		f.Buttons("", b("7", "7 Monitor"), b("proc", "P Processos"), b("4", "4 Recursos"))
		f.Buttons("", b("ram", "R Reserva de RAM"))
		f.Buttons("", b("8", "8 Rede e serviços"), b("6", "6 Auditoria"), b("5", "5 Limpeza"))
	} else if s, ok := m.selectedServer(); ok {
		f.Buttons("", b("choose", "S "+s.ID+" ▾"), b("new", "+ Novo / outro jogo"))
		space()
		f.Box("Minecraft · catálogo local",
			"Mundo   "+s.World+"   ·   Porta "+fmt.Sprint(s.Game),
			fmt.Sprintf("RAM planejada  %d MiB   ·   Heap  %d MiB", s.Limit, s.Heap),
			fmt.Sprintf("CPU  %d%%   ·   Java %s   ·   Backups %d", s.CPU, amethyst.JavaLabel(s.JavaLabel()), m.backups[s.ID]))
		space()
		f.Buttons("", b("open", "Abrir painel"), b("ram", "R Editar RAM"), b("8", "Rede e serviços"))
	} else {
		msg := "Nenhum Minecraft no catálogo local."
		if m.problem != "" {
			msg = m.problem
		}
		f.Box("Servidores", msg, "Escolha uma instalação ou abra outro jogo.")
		space()
		f.Buttons("", b("0", "0 Guia inicial"), b("1", "1 Minecraft"), b("3", "3 Terraria"))
		f.Buttons("", b("2", "2 Instâncias"), b("8", "8 Rede e migração"))
	}
	space()
	f.Buttons("", b("classic", "F2 Menu"), b("9", "9 Ferramentas"), b("refresh", "F5 Atualizar"))
	if m.searching || m.query != "" {
		label := "Sem resultado"
		if m.query == "" {
			label = "Digite para buscar · Esc cancela"
		}
		f.Text(" Busca • " + m.query)
		if i := (picker{items: homeMenu}).find(m.query); m.query != "" && i >= 0 {
			f.Buttons("result", b("result", "Enter abrir · "+homeMenu[i].label))
		} else {
			f.Text(" → " + label)
		}
	} else {
		f.Text(" ↑↓ Tab mover   Ctrl+F buscar   Enter abrir   Esc sair")
	}
	return f
}
func (m dashboard) View() tea.View { f := m.frame(); return f.View() }
func (m dashboard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, mouse := msg.(tea.MouseMsg); mouse {
		if amethyst.MouseMode() == tea.MouseModeNone {
			return m, nil
		}
	}
	id := ""
	delta := 0
	switch v := msg.(type) {
	case dashboardTick:
		m.pending = m.system
		if m.system {
			m.sample()
			h, err := instances.Resources()
			m.stale = err != nil
			if err == nil {
				m.host = h
			}
		}
		return m, m.Init()
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
		m.query, m.searching = "", false
		return m, nil
	case tea.MouseClickMsg:
		if v.Button != tea.MouseLeft {
			return m, nil
		}
		f := m.frame()
		id = f.Hit(v.X, v.Y)
		if id == "result" {
			return m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		}
		if id != "" {
			m.query, m.searching = "", false
		}
	case tea.MouseWheelMsg:
		if v.Button == tea.MouseWheelUp {
			delta = -1
		} else if v.Button == tea.MouseWheelDown {
			delta = 1
		}
	case tea.KeyPressMsg:
		if m.width >= 64 && m.height >= 17 {
			if v.String() == "ctrl+f" {
				m.searching = true
				return m, nil
			}
			if m.searching || m.query != "" {
				switch v.String() {
				case "enter":
					if i := (picker{items: homeMenu}).find(m.query); m.query != "" && i >= 0 {
						m.answer = homeMenu[i].key
						m.query, m.searching = "", false
						return m, tea.Quit
					}
					return m, nil
				case "backspace":
					r := []rune(m.query)
					m.query = string(r[:max(0, len(r)-1)])
					return m, nil
				case "esc", "ctrl+u":
					m.query, m.searching = "", false
					return m, nil
				}
				if v.Text != "" {
					if len(m.query) < 32 {
						m.query += v.Text
					}
					return m, nil
				}
				m.query, m.searching = "", false
			}
		}
		switch v.String() {
		case "esc", "q", "ctrl+c":
			return m, tea.Quit
		case "f2", "?", "/":
			id = "classic"
		case "f6":
			id = "host"
			if m.system {
				id = "games"
			}
		case "f5":
			id = "refresh"
		case "up", "left", "shift+tab":
			delta = -1
		case "down", "right", "tab":
			delta = 1
		case "enter":
			id = m.focus
		case "s":
			if !m.system && len(m.catalog) > 0 {
				id = "choose"
			} else if m.width >= 64 && m.height >= 17 {
				m.query = "s"
			}
		case "r":
			if m.system || len(m.catalog) > 0 {
				id = "ram"
			} else if m.width >= 64 && m.height >= 17 {
				m.query = "r"
			}
		case "p":
			if m.system {
				id = "proc"
			} else if m.width >= 64 && m.height >= 17 {
				m.query = "p"
			}
		default:
			if m.width >= 64 && m.height >= 17 && v.Text != "" {
				m.query = v.Text
			}
		}
	}
	if (m.width < 64 || m.height < 17) && id != "classic" {
		return m, nil
	}
	if delta != 0 {
		m.query, m.searching = "", false
		regions := m.frame().Regions
		for i, r := range regions {
			if m.focus == r.ID {
				m.focus = regions[(i+delta+len(regions))%len(regions)].ID
				break
			}
		}
		return m, nil
	}
	switch id {
	case "":
		return m, nil
	case "games", "host":
		m.system = id == "host"
		m.defaultFocus()
		if m.system && !m.pending {
			m.pending = true
			return m, m.Init()
		}
		return m, nil
	default:
		m.answer = id
		return m, tea.Quit
	}
}
func (m *dashboard) defaultFocus() {
	m.focus = "0"
	if m.system {
		m.focus = "7"
	} else if len(m.catalog) > 0 {
		m.focus = "open"
	}
}
func (m *dashboard) choose(root string, h instances.ResourceReport, ask func(string) string) (string, error) {
	m.load(root, h)
	_, plain := os.LookupEnv("NO_COLOR")
	m.color = !plain
	for {
		m.defaultFocus()
		m.pending = m.system
		out, err := tea.NewProgram(*m).Run()
		if err != nil {
			return "", err
		}
		*m = out.(dashboard)
		switch m.answer {
		case "choose":
			ids := make([]string, 0, len(m.catalog))
			for _, s := range m.catalog {
				ids = append(ids, s.ID)
			}
			if id := chooseValue("Minecraft • instância local", ids, false, ask); id != "" {
				m.selected = id
			}
		case "new":
			x := pick("Servidores", "Novo servidor ou outro jogo", []option{{"1", "1  Novo Minecraft", "Vanilla ou modpack"}, {"3", "3  Terraria e tModLoader", "Abrir ou instalar"}, {"0", "0  Instalação guiada", "Verificar o host"}}, ask)
			if x != "" {
				return x, nil
			}
		case "classic":
			x := pick("Início", "Atalhos e busca • Esc volta à dashboard", homeMenu, ask)
			if x != "" {
				return x, nil
			}
		default:
			return m.answer, nil
		}
		m.answer = ""
	}
}
