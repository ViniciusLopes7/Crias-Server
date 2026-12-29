package main

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/charmbracelet/x/ansi"
)

// Keep the review data immutable. Reflow long local paths only when entering
// the report or resizing, not on every wheel event or telemetry pulse.
func (m *liveModel) reflowChanges() {
	if m.pack.step != "details" || m.width < 64 || m.height < 17 {
		return
	}
	if m.classic {
		m.pack.lines = m.pack.plan.details
	} else {
		m.pack.lines = wrapReport(m.pack.plan.details, min(m.width-1, 112))
	}
	m.pack.offset = min(m.pack.offset, max(0, len(m.pack.lines)-m.pageSize()))
}
func wrapReport(lines []string, width int) []string {
	var out []string
	for _, l := range lines {
		out = append(out, strings.Split(ansi.Hardwrap(amethyst.Clean(l), width, false), "\n")...)
	}
	return out
}
func (m liveModel) pageSize() int { return max(1, m.height-4) }
func scrollReport(k string, offset, n, page int) int {
	last := max(0, n-page)
	switch k {
	case "up", "k":
		offset--
	case "down", "j":
		offset++
	case "pgup":
		offset -= page
	case "pgdown":
		offset += page
	case "home":
		offset = 0
	case "end":
		offset = last
	}
	return max(0, min(offset, last))
}
func (m liveModel) reportFrame(f *amethyst.Frame, title string, lines []string, offset int) {
	start := min(offset, max(0, len(lines)-m.pageSize()))
	end := min(len(lines), start+m.pageSize())
	f.Text(fmt.Sprintf(" ◆ %s   ·   %d–%d/%d", title, min(start+1, end), end, len(lines)))
	for _, line := range lines[start:end] {
		f.Text(line)
	}
	f.Text(" ↑↓ ou roda para rolar · Home / End para início e fim")
	f.Buttons("", button("pgup", "PgUp Anterior"), button("pgdown", "PgDown Próxima"), button("back", "Esc Voltar"))
}

func (m liveModel) packFrame(f *amethyst.Frame) {
	w := m.pack
	back := button("back", "Esc Cancelar")
	switch w.step {
	case "id":
		f.Text(" ◆ Minecraft   /   Nova instância")
		f.Box("1 · Identificação", "ID local · comece por uma letra minúscula.", "Use até 24 letras minúsculas, números e hífens.", "> "+w.input)
		f.Text(m.msg)
		f.Buttons("", button("next", "Enter Continuar"), button("erase", "Ctrl+U Limpar"), back)
	case "file":
		label := "Arquivo .mrpack ou modrinth:slug@versão"
		if w.current == "" {
			f.Text(" ◆ Nova instância   /   " + w.spec.ID)
			for i := 0; i < len(sources); i += 3 {
				var cells []amethyst.Button
				for j := i; j < min(i+3, len(sources)); j++ {
					cells = append(cells, button("src"+strconv.Itoa(j), sources[j]))
				}
				f.Buttons("src"+strconv.Itoa(w.source), cells...)
			}
			if w.source != 0 {
				label = "Versão do Minecraft, por exemplo 1.21.1"
			}
		} else {
			f.Text(" ◆ Atualizar modpack   /   " + w.spec.ID)
			f.Box("Geração atual", w.current, "O Hub verifica as mudanças antes de aplicar.")
		}
		text := w.input
		if ansi.StringWidth(text) > f.Width-6 {
			text = ansi.TruncateLeft(text, ansi.StringWidth(text)-(f.Width-7), "…")
		}
		f.Box(label, "> "+text)
		if w.current == "" {
			f.Text(fmt.Sprintf(" Porta %d  ·  Heap %d  ·  RAM %d MiB  ·  CPU %d%%", w.spec.Game, w.spec.Heap, w.spec.Limit, w.spec.CPU))
			buttons := []amethyst.Button{button("advanced", "F3 Avançado")}
			if w.source == 0 {
				buttons = append(buttons, button("optional", "F4 Opcionais · "+map[bool]string{true: "sim", false: "não"}[w.optional]))
			}
			f.Buttons("", buttons...)
		}
		if w.current == "" {
			f.Text(" Digite ou cole a origem · ← → troca a distribuição")
		} else {
			f.Text(" Digite ou cole a origem do pacote atualizado")
		}
		messages := wrapReport([]string{m.msg}, f.Width)
		for _, line := range messages[:min(4, len(messages))] {
			f.Text(line)
		}
		f.Buttons("", button("next", "Enter Revisar"), button("erase", "Ctrl+U Limpar"), back)
	case "advanced":
		f.Text(" ◆ Avançado   /   " + w.spec.ID)
		f.Buttons(strconv.Itoa(w.field), button("0", fmt.Sprintf("Porta e consulta %d", w.spec.Game)), button("1", fmt.Sprintf("Heap %d MiB", w.spec.Heap)))
		unit := "1"
		if w.field == 1 {
			unit = "256 MiB"
		}
		f.Buttons("", button("left", "← Diminuir "+unit), button("right", "→ Aumentar "+unit))
		f.Box("Orçamento da sessão", fmt.Sprintf("RAM %d / %d MiB", w.spec.Limit, m.fleet.Budget.Memory), fmt.Sprintf("RCON %d · Voz %d", w.spec.RCON, w.spec.Voice))
		f.Buttons("", button("next", "Enter Voltar à origem"), back)
	case "versions":
		lines := m.packLines()
		f.Text(" ◆ " + lines[0])
		f.Box("Catálogo local", lines[1:5]...)
		for _, line := range lines[5 : len(lines)-1] {
			f.Text(line)
		}
		buttons := []amethyst.Button{button("update", "U Atualizar")}
		if len(m.state.java.Store.Entries[w.spec.ID].History) > 0 {
			buttons = append(buttons, button("history", "H Histórico"))
		}
		if m.state.java.Store.Entries[w.spec.ID].Rollback != "" {
			buttons = append(buttons, button("rollback", "V Reverter"))
		}
		f.Buttons("", append(buttons, button("back", "Esc Voltar"))...)
	case "history":
		m.reportFrame(f, "Gerações anteriores · "+w.spec.ID, w.lines, w.offset)
	case "details":
		m.reportFrame(f, "Mudanças", w.lines, w.offset)
	case "review":
		// Retain both full digests, the Java choice and EULA even at 64×17.
		lines := m.packLines()
		for _, line := range lines[:len(lines)-2] {
			f.Text(line)
		}
		if m.msg == "" {
			f.Text(" Enter confirma · Esc cancela")
		} else {
			f.Text(m.msg)
		}
		var controls []amethyst.Button
		if len(w.plan.details) > 0 {
			controls = append(controls, button("details", "D Mudanças"))
		}
		if w.current == "" && w.review.Java.Suggested != nil {
			controls = append(controls, button("java", "J Java"))
		}
		if w.guided && w.current == "" && w.plan.report != nil && w.plan.report.Downloads >= 100 {
			controls = append(controls, button("suggest", "F5 Sugerir"))
		}
		f.Buttons("", append(controls, back)...)
	}
}

func (m liveModel) packPointer(id string) (tea.Model, tea.Cmd) {
	send := func(k rune) (tea.Model, tea.Cmd) { return m.packKey(tea.KeyPressMsg{Code: k}) }
	switch id {
	case "next":
		if m.pack.step == "id" || m.pack.step == "file" || m.pack.step == "advanced" {
			return send(tea.KeyEnter)
		}
	case "erase":
		m.pack.input = ""
		m.msg = ""
	case "details":
		return send('d')
	case "history":
		return send('h')
	case "java":
		return send('j')
	case "suggest":
		return send(tea.KeyF5)
	case "advanced":
		return send(tea.KeyF3)
	case "optional":
		return send(tea.KeyF4)
	case "left":
		return send(tea.KeyLeft)
	case "right":
		return send(tea.KeyRight)
	case "0", "1":
		m.pack.field = int(id[0] - '0')
	case "update", "rollback":
		m.pack = packScreen{}
		code := 'u'
		if id == "rollback" {
			code = 'v'
		}
		return m.Update(tea.KeyPressMsg{Code: code})
	default:
		if raw, ok := strings.CutPrefix(id, "src"); ok {
			if n, e := strconv.Atoi(raw); e == nil && n >= 0 && n < len(sources) {
				m.pack.selectSource(n)
				m.msg = ""
			}
		}
	}
	return m, nil
}
