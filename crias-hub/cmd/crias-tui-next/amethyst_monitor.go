package main

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/app"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/ui"
)

func (m model) modernMonitor() bool {
	return m.snapshot != nil && m.lab == nil && !m.classic && !m.ascii && !m.basic && m.state.Width >= 64 && m.state.Height >= 17
}
func (m model) monitorFrame() amethyst.Frame {
	return ui.MonitorFrame(m.state, *m.snapshot, m.monitor, m.color)
}
func (m model) monitorPointer(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if !m.modernMonitor() || amethyst.MouseMode() == tea.MouseModeNone {
		return m, nil
	}
	id := ""
	switch v := msg.(type) {
	case tea.MouseClickMsg:
		if v.Button == tea.MouseRight {
			id = "esc"
		} else if v.Button == tea.MouseLeft {
			f := m.monitorFrame()
			id = f.Hit(v.X, v.Y)
		}
	case tea.MouseWheelMsg:
		if m.state.Overlay == app.OverlayHelp {
			return m, nil
		}
		vertical := m.state.Overlay == app.OverlaySearch || m.state.Tab == 2 && m.state.Detail
		if v.Button == tea.MouseWheelUp {
			id = "left"
			if vertical {
				id = "up"
			}
		}
		if v.Button == tea.MouseWheelDown {
			id = "right"
			if vertical {
				id = "down"
			}
		}
	}
	if id == "" {
		return m, nil
	}
	if raw, ok := strings.CutPrefix(id, "result"); ok {
		i, err := strconv.Atoi(raw)
		if err != nil || i < 0 || i >= len(m.state.SearchResults()) {
			return m, nil
		}
		m.state.Selection = i
		id = "enter"
	}
	if id == "p" || id == "h" || id == "enter" || id == "up" || id == "down" {
		m.state.Focus = app.FocusContent
	}
	code := map[string]rune{"esc": tea.KeyEsc, "enter": tea.KeyEnter, "up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight}[id]
	if code == 0 {
		code = rune(id[0])
	}
	return m.Update(tea.KeyPressMsg{Code: code})
}
