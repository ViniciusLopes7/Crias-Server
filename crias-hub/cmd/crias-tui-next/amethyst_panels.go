package main

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/charmbracelet/x/ansi"
)

func button(id, label string) amethyst.Button { return amethyst.Button{ID: id, Label: label} }

// Draw and hit-test the same frame. Never place a commit action in a mouse region.
func (m liveModel) subframe() (amethyst.Frame, bool) {
	f := amethyst.Frame{Width: min(112, m.width-1), Color: m.color}
	if m.classic || m.busy || m.width < 64 || m.height < 17 || m.menu != nil || m.automatic != "" {
		return f, false
	}
	if m.infoFrame(&f) {
		return f, true
	}
	if m.services && len(m.fleet.Servers) > 0 {
		m.serviceFrame(&f)
		return f, true
	}
	if m.pending != "" {
		switch m.pending {
		case "tune":
			m.reviewFrame(&f, m.tuneLines(), false)
			return f, true
		case "provision":
			m.reviewFrame(&f, m.provisionLines(), true)
			return f, true
		case "sync":
			m.reviewFrame(&f, m.syncLines(), true)
			return f, true
		case "start", "stop", "backup", "rollback", "quit":
			if len(m.fleet.Servers) == 0 {
				return f, false
			}
			s := m.fleet.Servers[m.index]
			notice, hint := m.confirmationText()
			f.Title(" ◆ Minecraft   /   Revisão")
			f.Buttons("", button("back", "Esc Cancelar"))
			if m.pending == "quit" {
				f.Text(fmt.Sprintf(" Instâncias ativas   %d", len(m.fleet.Running)))
			} else {
				f.Text(" Instância   " + s.ID + "   ·   Mundo   " + s.World)
			}
			if m.pending == "rollback" {
				notice = append(notice, "Geração atual   "+m.rollbackFrom, "Backup          "+m.state.java.Store.Entries[s.ID].Rollback)
			}
			f.Box("Confirmação", append(notice, hint)...)
			f.Text(" Enter confirma  ·  Esc cancela")
			return f, true
		default:
			return f, false
		}
	}
	if m.pack.step != "" {
		m.packFrame(&f)
		return f, true
	}
	if len(m.fleet.Servers) == 0 {
		f.Title(" ◆ Minecraft")
		f.Box("Catálogo local", "Nenhuma instância cadastrada")
		m.messageLines(&f, 3)
		f.Buttons("", button("install", "I Instalar"), button("host", "F6 Host"), button("exit", "Q Sair"))
		return f, true
	}
	switch m.edit.mode {
	case "f":
		lines := m.diagnosticLines()
		m.reportFrame(&f, "Diagnóstico · "+m.edit.before.ID, lines, m.edit.offset)
	case "e", "a", "j", "p":

		m.formFrame(&f)
	default:
		if m.panel.kind == "" || len(m.fleet.Servers) == 0 {
			return f, false
		}
		m.outputFrame(&f)
	}
	return f, true
}

func (m liveModel) formFrame(f *amethyst.Frame) {
	w := m.edit
	title := map[string]string{"e": "Perfil local", "j": "Jogo · server.properties", "a": "AGENDAMENTO LOCAL", "p": "Retenção local"}[w.mode]
	f.Title(" ◆ " + title + "  /  " + w.before.ID)
	if w.reviewing {
		// Keep the keyboard's before/after diff, including the backup notice.
		for _, line := range m.settingsLines()[1:] {
			if strings.HasPrefix(line, "Exclusão permanente") {
				f.Warning(line)
			} else {
				f.Text(line)
			}
		}
		if w.mode == "p" && len(w.plan.Remove) > 4 {
			f.Buttons("", button("up", "↑ Anterior"), button("down", "↓ Próxima"), button("back", "Esc Cancelar"))
		} else {
			f.Buttons("", button("back", "Esc Cancelar"))
		}
		return
	}
	if m.height >= 20 {
		f.Text("")
	}
	f.Focus = strconv.Itoa(w.cursor)
	for i, label := range w.labels() {
		value := w.java
		if i < len(w.fields) {
			value = w.fields[i]
		}
		f.Buttons("", button(strconv.Itoa(i), label+"   "+value))
	}
	switch w.mode {
	case "a":
		f.Buttons(w.fields[0], button("30m", "30 min"), button("2h", "2 horas"), button("off", "Desativar"))
		f.Box("Política atual · "+w.previous, w.detail, "1m a 168h · cada disparo cria uma cópia completa.", "A agenda local não apaga backups antigos.")
	case "j":
		f.Buttons(w.fields[3], button("peaceful", "Pacífica"), button("easy", "Fácil"), button("normal", "Normal"), button("hard", "Difícil"))
		f.Text(" Jogadores 1–1000 · distâncias 3–32 · backup ao salvar")
	case "e":
		f.Text(" Heap + 512 MiB ≤ RAM · 100% de CPU equivale a um núcleo")
		f.Text(" Java 0 = padrão · 8, 16, 17, 21, 25 ou versão-deb")
	case "p":
		f.Buttons("", button("duplicates", "F4 Comparar gerações com backups verificados"))
	}
	m.messageLines(f, 1)
	f.Buttons("", button("clear", "Limpar campo"), button("review", "Enter Revisar"), button("back", "Esc Voltar"))
	f.Text(" Tab ou roda seleciona · Ctrl+U limpa · digite para editar")
}

func (m liveModel) outputFrame(f *amethyst.Frame) {
	p := m.panel
	s := m.fleet.Servers[m.index]
	f.Title(" ◆ Minecraft  /  " + s.ID + "  /  " + p.kind)
	back := button("back", "Esc Voltar")
	if p.kind == "restaurar" {
		f.Box(fmt.Sprintf("Backup %d/%d", p.offset+1, len(p.keys)), "Mundo   "+s.World, p.keys[p.offset])
		if p.confirm {
			f.Text(" Publicar nova geração? Enter confirma · Esc cancela")
			f.Buttons("", button("back", "Cancelar revisão"))
		} else {
			f.Buttons("", button("up", "↑ Anterior"), button("down", "↓ Próximo"), button("review", "Revisar"), back)
		}
		return
	}
	lines := strings.Split(strings.TrimRight(p.output, "\n"), "\n")
	end := max(0, len(lines)-p.offset)
	rows := min(40, m.height-8)
	for _, line := range lines[max(0, end-rows):end] {
		f.Text(printable(line))
	}
	for len(f.Lines) < rows+1 {
		f.Text("")
	}
	if p.kind == "logs" {
		f.Text(fmt.Sprintf(" Recuo %d linhas · roda navega · End segue o fim", p.offset))
		f.Buttons("", button("message", "F8 Ler trecho sem cortes"))
		f.Buttons("", button("up", "↑ Acima"), button("down", "↓ Abaixo"), button("end", "End Seguir"), back)
		return
	}
	m.messageLines(f, 1)
	// Use the full terminal for commands so a long command cannot be confirmed clipped.
	f.Width = min(m.width-1, max(f.Width, ansi.StringWidth(p.input)+2))
	f.Text("> " + p.input)
	if p.confirm {
		f.Text(" Enter envia a " + s.ID + " · Esc cancela")
		f.Text(" Aguardando confirmação pelo teclado")
		f.Buttons("", button("back", "Cancelar revisão"))
	} else {
		f.Text(" Comando sem /")
		f.Buttons("", button("review", "Enter Revisar"), back)
	}
}

func (m liveModel) subPointer(f amethyst.Frame, v tea.MouseMsg) (tea.Model, tea.Cmd) {
	id := ""
	switch c := v.(type) {
	case tea.MouseWheelMsg:
		if m.help || m.hostView != nil || m.graph || (m.pending != "" && m.pending != "sync" && m.pending != "provision") || m.panel.kind == "console" || m.panel.confirm || (m.edit.reviewing && m.edit.mode != "p") {
			return m, nil
		}
		if c.Button == tea.MouseWheelUp {
			id = "up"
		} else if c.Button == tea.MouseWheelDown {
			id = "down"
		}
	case tea.MouseClickMsg:
		if c.Button == tea.MouseLeft {
			id = f.Hit(c.X, c.Y)
		}
	}
	key := func(code rune) (tea.Model, tea.Cmd) { return m.Update(tea.KeyPressMsg{Code: code}) }
	if m.services {
		if id == "tab" {
			return key(tea.KeyTab)
		}
		if len(id) == 1 {
			return key(rune(id[0]))
		}
	}
	switch id {
	case "duplicates":
		return key(tea.KeyF4)
	case "message":
		return m.openMessage()
	case "install":
		return key('i')
	case "host":
		return key(tea.KeyF6)
	case "exit":
		return key('q')
	case "pgdown":
		return key(tea.KeyPgDown)
	case "pgup":
		return key(tea.KeyPgUp)
	case "back":
		return key(tea.KeyEsc)
	case "up":
		return key(tea.KeyUp)
	case "down":
		return key(tea.KeyDown)
	case "end":
		return key(tea.KeyEnd)
	case "review":
		if !m.panel.confirm && !m.edit.reviewing {
			return key(tea.KeyEnter)
		}
	case "clear":
		return m.settingsKey(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	case "30m", "2h", "off":
		m.edit.fields[0] = id
		m.msg = ""
	case "peaceful", "easy", "normal", "hard":
		m.edit.fields[3] = id
		m.edit.cursor = 3
		m.msg = ""
	default:
		if m.pack.step != "" {
			return m.packPointer(id)
		}
		if i, err := strconv.Atoi(id); err == nil && i >= 0 && i < len(m.edit.labels()) {
			m.edit.cursor = i
		}
	}
	return m, nil
}

func (m liveModel) diagnosticLines() []string {
	lines := m.settingsLines()
	return wrapReport(lines[2:len(lines)-1], min(m.width-1, 112))
}
