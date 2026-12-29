package ui

import (
	"fmt"
	"strconv"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/app"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/metrics"
)

// MonitorFrame uses the same immutable snapshot and page boundaries as the
// compact monitor. Rendering must never query the machine or start a collector.
func MonitorFrame(s app.State, snap metrics.Snapshot, m MonitorView, color bool) amethyst.Frame {
	f := amethyst.Frame{Width: min(112, s.Width-1), Color: color}
	b := func(id, label string) amethyst.Button { return amethyst.Button{ID: id, Label: label} }
	back := b("esc", "Esc Voltar")
	f.Title(" ◆ Sistema   /   Monitor   ·   " + s.Section())
	if s.Overlay == app.OverlayHelp {
		f.Box("Como navegar", "1–6 ou Tab muda a área · / busca · Q sai", "H altera o histórico · P alterna o perfil de coleta", "Em Hardware, Enter abre detalhes e ↑↓ muda a página.", "A roda percorre abas, resultados ou páginas.", "O monitor não inicia nem encerra serviços.")
		f.Buttons("", back)
		return f
	}
	if s.Overlay == app.OverlaySearch {
		f.Text(" Buscar · " + s.Query)
		f.Focus = "result" + strconv.Itoa(s.Selection)
		results := s.SearchResults()
		if len(results) == 0 {
			f.Text(" Nenhum resultado")
		}
		for i, n := range results {
			f.Buttons("", b("result"+strconv.Itoa(i), app.Sections()[n]))
		}
		f.Buttons("", back)
		return f
	}
	for i := 0; i < 6; i += 3 {
		var row []amethyst.Button
		for j := i; j < i+3; j++ {
			k := strconv.Itoa(j + 1)
			row = append(row, b(k, k+" "+app.Sections()[j]))
		}
		f.Buttons(strconv.Itoa(s.Tab+1), row...)
	}
	show := func(rows []line) {
		for _, l := range rows {
			if l.role == heading {
				f.Title(" " + l.text)
			} else {
				f.Text(" " + l.text)
			}
		}
	}
	var controls []amethyst.Button
	switch s.Tab {
	case 0:
		f.Text(" " + hostSummary(snap))
		f.Text(" " + thermalSummary(snap.Hardware.Sensors))
		show(memoryRows(snap))
		show(historyRows(m))
		controls = []amethyst.Button{b("h", "H Janela")}
	case 1:
		games := snap.Services
		games.Data = nil
		for _, unit := range snap.Services.Data {
			if unit.Unit == "minecraft.service" || unit.Unit == "terraria.service" {
				games.Data = append(games.Data, unit)
			}
		}
		show(serviceRows(games))
		f.Box("Instâncias locais", "Esta consulta cobre apenas os serviços padrão.", "Para ver os jogos locais, saia do monitor e abra", "Servidores → Abrir painel.")
	case 2:
		if s.Detail {
			view := m.Hardware
			if view == nil {
				view = NewHardwareView(snap)
			}
			show(view.page(m.HardwarePage))
			controls = []amethyst.Button{b("up", "↑ Anterior"), b("down", "↓ Próxima"), back}
		} else {
			f.Title(" Temperatura e energia")
			f.Text(" " + cpuTemperature(snap.Hardware.Sensors))
			f.Text(" " + batteryHeader(snap.Hardware.Supplies))
			f.Text(" " + packagePower(snap.Hardware.Domains))
			show(inventoryRows(snap))
			controls = []amethyst.Button{b("enter", "Enter Detalhes")}
		}
	case 3:
		f.Box("Backups · onde consultar", "No painel do Minecraft, use A para a agenda local", "ou S → V para as agendas dos serviços.", "A opção R lista as cópias disponíveis para restaurar.")
		f.Text(" " + spaceRow(snap).text)
		f.Text(" O espaço de / pode diferir do volume dos backups.")
	case 4:
		show(serviceRows(snap.Services))
	case 5:
		show(monitorSettings(m.Profile))
		controls = []amethyst.Button{b("p", "P Perfil")}
	}
	if s.ContextVisible() {
		f.Text(fmt.Sprintf(" Foco · %s   F6 alterna   F2 oculta contexto", focusLabel(s.Focus)))
	}
	// A new sample can add history rows. Keep the mouse targets stationary.
	for len(f.Lines) < min(18, s.Height-3) {
		f.Text("")
	}
	if len(controls) > 0 {
		f.Buttons("", controls...)
	} else {
		f.Text(" Tab ou roda muda a área · somente leitura")
	}
	f.Buttons("", b("/", "/ Buscar"), b("?", "? Ajuda"), b("q", "Q Sair"))
	return f
}
