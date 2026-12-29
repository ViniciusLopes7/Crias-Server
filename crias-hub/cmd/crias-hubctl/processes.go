package main

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
)

type processInfo struct {
	pid              int
	name, state, uid string
	rssKiB           int64
}

func readProcesses(proc fs.FS) ([]processInfo, error) {
	entries, err := fs.ReadDir(proc, ".")
	if err != nil {
		return nil, err
	}
	var rows []processInfo
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if !entry.IsDir() || err != nil || pid < 1 {
			continue
		}
		// A process can exit between enumeration and the read. No cmdline or environment.
		raw, err := fs.ReadFile(proc, entry.Name()+"/status")
		if err != nil {
			continue
		}
		p := processInfo{pid: pid, rssKiB: -1, uid: "?", state: "?"}
		for _, line := range strings.Split(string(raw), "\n") {
			k, value, _ := strings.Cut(line, ":")
			fields := strings.Fields(value)
			if len(fields) == 0 {
				continue
			}
			switch k {
			case "Name":
				p.name = cleanText(strings.TrimSpace(value))
			case "State":
				p.state = fields[0]
			case "Uid":
				p.uid = fields[0]
			case "VmRSS":
				if n, e := strconv.ParseInt(fields[0], 10, 64); e == nil && n >= 0 && len(fields) == 2 && fields[1] == "kB" {
					p.rssKiB = n
				}
			}
		}
		if p.name != "" {
			rows = append(rows, p)
		}
	}
	slices.SortFunc(rows, func(a, b processInfo) int {
		if a.rssKiB > b.rssKiB {
			return -1
		}
		if a.rssKiB < b.rssKiB {
			return 1
		}
		return a.pid - b.pid
	})
	return rows, nil
}

// Keep a stable snapshot while the user searches. Refresh never follows
// a reused PID into a new process automatically.
type processList struct {
	all, rows            []processInfo
	index, width, height int
	query, problem       string
	color                bool
}

func (p *processList) filter() {
	p.index = 0
	p.rows = nil
	q := strings.ToLower(p.query)
	for _, r := range p.all {
		if strings.Contains(strings.ToLower(r.name), q) || strings.Contains(strconv.Itoa(r.pid), q) {
			p.rows = append(p.rows, r)
		}
	}
}
func (p *processList) refresh() {
	rows, err := readProcesses(os.DirFS("/proc"))
	if err != nil {
		p.problem = "Falha ao atualizar · exibindo amostra anterior"
		return
	}
	p.problem = ""
	p.all = rows
	p.filter()
}
func (p processList) Init() tea.Cmd { return nil }
func (p processList) page() int     { return max(1, min(40, p.height-9)) }
func (p processList) frame() amethyst.Frame {
	f := amethyst.Frame{Width: max(0, min(112, p.width-1)), Color: p.color, Focus: strconv.Itoa(p.index)}
	if p.width < 64 || p.height < 17 {
		f.Text("Amplie para 64×17 · Esc voltar")
		return f
	}
	f.Title(" ◆ Sistema  /  Processos  ·  somente leitura")
	f.Text(fmt.Sprintf(" %d de %d visíveis • PID / RSS / nome", len(p.rows), len(p.all)))
	f.Text(" Filtrar por PID ou nome  › " + p.query)
	start := max(0, min(p.index-p.page()/2, len(p.rows)-p.page()))
	for i := start; i < min(len(p.rows), start+p.page()); i++ {
		r := p.rows[i]
		rss := "n/d"
		if r.rssKiB >= 0 {
			rss = fmt.Sprintf("%.1f MiB", float64(r.rssKiB)/1024)
		}
		f.Buttons("", amethyst.Button{ID: strconv.Itoa(i), Label: fmt.Sprintf("%7d   %12s   %s", r.pid, rss, r.name)})
	}
	if len(p.rows) == 0 {
		f.Text(" Nenhum processo encontrado")
	}
	for len(f.Lines) < p.page()+3 {
		f.Text("")
	}
	detail := "↑↓ selecionar · PgUp/PgDown navegar"
	if len(p.rows) > 0 {
		r := p.rows[p.index]
		detail = fmt.Sprintf("%d/%d  ·  PID %d  ·  UID %s  ·  estado %s", p.index+1, len(p.rows), r.pid, r.uid, r.state)
	}
	if p.problem != "" {
		f.Warning(p.problem)
	} else {
		f.Text(" " + detail)
	}
	f.Buttons("", amethyst.Button{ID: "f5", Label: "F5 Atualizar"}, amethyst.Button{ID: "ctrl+u", Label: "Ctrl+U Limpar"}, amethyst.Button{ID: "esc", Label: "Esc Voltar"})
	f.Text(" ↑↓ ou roda seleciona · PgUp/PgDown muda a página")
	return f
}
func (p processList) View() tea.View { f := p.frame(); return f.View() }
func (p processList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(tea.MouseMsg); ok && amethyst.MouseMode() == tea.MouseModeNone {
		return p, nil
	}
	var key, input string
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		p.width, p.height = v.Width, v.Height
		return p, nil
	case tea.KeyPressMsg:
		key, input = v.String(), v.Text
	case tea.MouseWheelMsg:
		if v.Button == tea.MouseWheelDown {
			key = "down"
		} else if v.Button == tea.MouseWheelUp {
			key = "up"
		}
	case tea.MouseClickMsg:
		if v.Button == tea.MouseRight {
			key = "esc"
		} else if v.Button == tea.MouseLeft {
			f := p.frame()
			key = f.Hit(v.X, v.Y)
			if i, e := strconv.Atoi(key); e == nil {
				p.index = i
				return p, nil
			}
		}
	}
	if key == "esc" || key == "ctrl+c" {
		return p, tea.Quit
	}
	if p.width < 64 || p.height < 17 {
		return p, nil
	}
	switch key {
	case "up", "shift+tab":
		p.index--
	case "down", "tab":
		p.index++
	case "pgup":
		p.index -= p.page()
	case "pgdown":
		p.index += p.page()
	case "home":
		p.index = 0
	case "end":
		p.index = len(p.rows) - 1
	case "f5":
		p.refresh()
	case "ctrl+u":
		p.query = ""
		p.filter()
	case "backspace":
		r := []rune(p.query)
		p.query = string(r[:max(0, len(r)-1)])
		p.filter()
	default:
		if input != "" && len(p.query+input) <= 32 {
			p.query += input
			p.filter()
		}
	}
	p.index = max(0, min(len(p.rows)-1, p.index))
	return p, nil
}
func processMenu() error {
	rows, err := readProcesses(os.DirFS("/proc"))
	if err != nil {
		return err
	}
	_, plain := os.LookupEnv("NO_COLOR")
	_, err = tea.NewProgram(processList{all: rows, rows: rows, color: !plain}).Run()
	return err
}
