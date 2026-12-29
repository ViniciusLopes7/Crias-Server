package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

type settings struct {
	previous, detail string
	game             instances.GameSettings
	checks           []instances.Check
	mode             string
	before, after    instances.Server
	fields           [4]string
	java             string
	cursor, offset   int
	reviewing        bool
	plan             instances.Retention
	typed            string
}
type settingsResult struct {
	token  string
	game   instances.GameSettings
	checks []instances.Check
	plan   instances.Retention
	err    error
}

func openSettings(mode string, s instances.Server) settings {
	w := settings{java: s.JavaLabel(), mode: mode, before: s, fields: [4]string{s.Name, strconv.Itoa(s.Heap), strconv.Itoa(s.Limit), strconv.Itoa(s.CPU)}}
	if mode == "p" {
		w.fields = [4]string{"3", "2"}
	}
	return w
}
func (w settings) labels() []string {
	if w.mode == "a" {
		return []string{"Intervalo"}
	}
	if w.mode == "j" {
		return []string{"Jogadores", "Visão (chunks)", "Simulação (chunks)", "Dificuldade"}
	}
	if w.mode == "p" {
		return []string{"Backups a manter", "Gerações anteriores a manter"}
	}
	return []string{"Nome", "Heap da JVM (MiB)", "RAM planejada (MiB)", "CPU planejada (%)", "Java (0 = padrão)"}
}
func (m liveModel) runSettings() tea.Msg {
	m.state.mu.Lock()
	defer m.state.mu.Unlock()
	if m.state.closed {
		return nil
	}
	j, w := m.state.java, m.edit
	if w.mode == "a" {
		return settingsResult{err: j.SetPolicy(w.before.ID, w.fields[0])}
	}
	if running, _ := j.Active(); len(running) > 0 {
		return settingsResult{err: fmt.Errorf("pare as JVMs locais")}
	}
	if w.mode == "f" {
		c, e := j.Store.Diagnose(w.before.ID)
		return settingsResult{checks: c, err: e}
	}
	if w.mode == "j" {
		if !w.reviewing {
			g, e := j.Store.Game(w.before.ID)
			return settingsResult{game: g, err: e}
		}
		token, e := j.Store.SaveGame(j.Ctx, w.before.ID, w.game, w.fields)
		return settingsResult{token: token, err: e}
	}
	if w.mode == "e" {
		h, err := instances.DetectHardware()
		if err != nil {
			return settingsResult{err: err}
		}
		budget := m.fleet.Budget
		budget.Memory = min(budget.Memory, h.GameBudget())
		budget.CPU = min(budget.CPU, h.CPUPercent)
		if err := profileCapacity(w.before, w.after, budget); err != nil {
			return settingsResult{err: err}
		}
		return settingsResult{err: j.Store.Configure(w.before, w.after)}
	}
	if w.plan.DuplicatesOnly {
		p, err := j.Store.Compact(j.Ctx, w.before.ID, w.plan.Confirmation)
		return settingsResult{plan: p, err: err}
	}
	p, err := j.Store.Prune(j.Ctx, w.before.ID, w.plan.KeepBackups, w.plan.KeepHistory, w.plan.Confirmation)
	return settingsResult{plan: p, err: err}
}
func (m liveModel) settingsKey(v tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := v.String()
	w := &m.edit
	if k == "esc" || k == "ctrl+c" {
		m.edit = settings{}
		m.msg = ""
		return m, nil
	}
	if m.width < 64 || m.height < 17 {
		return m, nil
	}
	m.msg = ""
	if w.mode == "p" && !w.reviewing && k == "f4" {
		w.plan = instances.Retention{DuplicatesOnly: true}
		m.busy = true
		return m, m.runSettings
	}
	if w.mode == "f" {
		if !m.classic {
			w.offset = scrollReport(k, w.offset, len(m.diagnosticLines()), m.pageSize())
		}
		return m, nil
	}
	if w.reviewing {
		if w.mode == "p" {
			switch k {
			case "up":
				w.offset = max(0, w.offset-1)
			case "down":
				w.offset = min(max(0, len(w.plan.Remove)-4), w.offset+1)
			case "backspace":
				w.typed = w.typed[:max(0, len(w.typed)-1)]
			case "enter":
				if w.plan.Confirmation == "" || w.typed != "EXCLUIR" {
					return m, nil
				}
				m.busy = true
				return m, m.runSettings
			default:
				if v.Text != "" && strings.HasPrefix("EXCLUIR", w.typed+v.Text) {
					w.typed += v.Text
				}
			}
			return m, nil
		}
		if k == "enter" {
			m.busy = true
			return m, m.runSettings
		}
		return m, nil
	}
	n := len(w.labels())
	field := &w.java
	if w.cursor < 4 {
		field = &w.fields[w.cursor]
	}
	switch k {
	case "up", "shift+tab":
		w.cursor = (w.cursor + n - 1) % n
	case "down", "tab":
		w.cursor = (w.cursor + 1) % n
	case "ctrl+u":
		*field = ""
	case "backspace":
		_, size := utf8.DecodeLastRuneInString(*field)
		*field = (*field)[:len(*field)-size]
	case "enter":
		if w.mode == "a" {
			if w.fields[0] != "off" {
				d, err := instances.Interval(w.fields[0])
				if err != nil {
					m.msg = err.Error()
					return m, nil
				}
				w.fields[0] = d.String()
			}
			w.reviewing = true
			return m, nil
		}
		if w.mode == "j" {
			if err := instances.ValidateGame(w.fields); err != nil {
				m.msg = err.Error()
				return m, nil
			}
			if w.fields == w.game.Values {
				m.msg = "Nenhuma alteração."
				return m, nil
			}
			w.reviewing = true
			return m, nil
		}
		var numbers [4]int
		for i := 0; i < min(4, n); i++ {
			if w.mode == "e" && i == 0 {
				continue
			}
			val, err := strconv.Atoi(w.fields[i])
			if err != nil || val < 1 {
				m.msg = "Use números inteiros positivos."
				return m, nil
			}
			numbers[i] = val
			w.fields[i] = strconv.Itoa(val)
		}
		if w.mode == "p" {
			w.plan = instances.Retention{KeepBackups: numbers[0], KeepHistory: numbers[1]}
			m.busy = true
			return m, m.runSettings
		}
		x := w.before
		major, err := strconv.Atoi(strings.TrimSuffix(w.java, "-deb"))
		x.JavaMajor = major
		x.JavaLayout = ""
		if strings.HasSuffix(w.java, "-deb") {
			x.JavaLayout = "debian-amd64"
		}
		if err != nil || x.JavaLabel() != w.java {
			m.msg = "Use 0, 8, 16, 17, 21 ou 25. Exemplo Debian: 21-deb"
			return m, nil
		}
		x.Name, x.Heap, x.Limit, x.CPU = strings.TrimSpace(w.fields[0]), numbers[1], numbers[2], numbers[3]
		if x == w.before {
			m.msg = "Nenhuma alteração."
			return m, nil
		}
		if err := (instances.Fleet{Servers: []instances.Server{x}}).Validate(); err != nil {
			m.msg = err.Error()
			return m, nil
		}
		if err := profileCapacity(w.before, x, m.fleet.Budget); err != nil {
			m.msg = err.Error()
			return m, nil
		}
		w.fields[0] = x.Name
		w.after = x
		w.reviewing = true
	default:
		if v.Text != "" && printable(v.Text) == v.Text && len(*field+v.Text) <= 32 {
			*field += v.Text
		}
	}
	return m, nil
}
func (m liveModel) settingsLines() []string {
	w := m.edit
	if w.mode == "a" {
		lines := []string{"AGENDAMENTO LOCAL | " + w.before.ID, "Política salva | " + w.previous, w.detail, "", "Intervalo > " + w.fields[0], "", "1m a 168h | exemplos 30m, 2h | off desativa", "A política se aplica ao iniciar a JVM pelo Hub.", "Cada disparo cria uma cópia completa sem limpeza automática."}
		if m.busy {
			return append(lines, "Salvando...")
		}
		if w.reviewing {
			return append(lines, "Enter confirma e reinicia o timer | Esc cancela")
		}
		return append(lines, "Ctrl+U limpa | Enter revisa | Esc cancela", m.msg)
	}
	title := "PERFIL LOCAL"
	if w.mode == "j" {
		title = "JOGO | server.properties"
	}
	if w.mode == "f" {
		title = "DIAGNÓSTICO LOCAL"
	}
	if w.mode == "p" {
		title = "RETENÇÃO LOCAL"
	}
	lines := []string{title + " | " + w.before.ID, ""}
	if m.busy {
		return append(lines, "Aguarde a conclusão...")
	}
	if w.mode == "f" {
		for _, c := range w.checks {
			line := "OK  " + c.Name
			if c.Issue != "" {
				line = "! " + c.Name + " | " + c.Issue
			}
			lines = append(lines, line)
		}
		return append(lines, "Esc volta ao painel")
	}
	if w.reviewing && w.mode == "p" {
		p := w.plan
		if p.DuplicatesOnly {
			lines = append(lines, "Somente gerações idênticas a backups verificados", "Preserva todos os backups e a última geração anterior")
		} else {
			lines = append(lines, fmt.Sprintf("Manter %d backups e %d gerações anteriores", p.KeepBackups, p.KeepHistory), fmt.Sprintf("Legados protegidos %d | rollback protegido %t", p.Legacy, p.Rollback != ""))
		}
		if len(p.Remove) == 0 {
			return append(lines, "Nada para excluir. Esc volta ao painel.")
		}
		lines = append(lines, fmt.Sprintf("Excluir %d cópias | %.2f MiB lógicos", len(p.Remove), float64(p.Bytes)/(1<<20)))
		for _, c := range p.Remove[w.offset:min(w.offset+4, len(p.Remove))] {
			kind := "backup"
			if c.Kind == "history" {
				kind = "geração"
			}
			lines = append(lines, fmt.Sprintf("%-8s %s %6.1f MiB", kind, c.Token, float64(c.Bytes)/(1<<20)))
		}
		return append(lines, "↑ ↓ percorrer | Esc cancela", "Exclusão permanente. Digite EXCLUIR e pressione Enter.", "> "+w.typed)
	}
	old := openSettings(w.mode, w.before)
	if w.mode == "j" {
		old.fields = w.game.Values
	}
	for i, label := range w.labels() {
		mark := "  "
		if w.cursor == i && !w.reviewing {
			mark = "> "
		}
		value, previous := w.java, old.java
		if i < 4 {
			value, previous = w.fields[i], old.fields[i]
		}
		if w.reviewing && value != previous {
			if w.mode == "e" && i > 0 {
				lines = append(lines, label+"  "+previous+" -> "+value)
			} else {
				lines = append(lines, label, "  antes  "+previous, "  depois "+value)
			}
		} else {
			lines = append(lines, mark+label+"  "+value)
		}
	}
	if w.reviewing {
		if w.mode == "j" {
			return append(lines, "Enter cria backup e salva | Esc cancela")
		}
		return append(lines, "Enter salva | Esc cancela")
	}
	if w.mode == "j" {
		lines = append(lines, "Jogadores 1–1000 | distâncias 3–32", "Dificuldade peaceful, easy, normal ou hard")
	}
	if w.mode == "p" {
		lines = append(lines, "F4 revisa apenas duplicatas de backups")
	}
	lines = append(lines, "↑ ↓ campo | Ctrl+U limpa | Enter revisa | Esc cancela")
	if w.mode == "e" {
		lines = append(lines, "RAM deve superar o heap em pelo menos 512 MiB.", "CPU 100% equivale a um núcleo.", "Java Arch 8, 16, 17, 21, 25 | Debian amd64 21-deb")
	}
	return append(lines, m.msg)
}

// Existing profiles may come from a larger machine. Allow unrelated changes.
func profileCapacity(before, after instances.Server, budget instances.Budget) error {
	if after.Limit != before.Limit && after.Limit > budget.Memory {
		return fmt.Errorf("RAM acima do orçamento de %d MiB", budget.Memory)
	}
	if after.CPU != before.CPU && after.CPU > budget.CPU {
		return fmt.Errorf("CPU acima do limite de %d%%", budget.CPU)
	}
	return nil
}
