package main

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/systembus"
)

type serviceResult struct {
	rows    []systembus.UnitReport
	message string
}

func (m liveModel) readServices() tea.Msg {
	rows, err := instances.Units(m.state.java.Ctx, m.fleet.Servers)
	if err != nil {
		return serviceResult{message: err.Error()}
	}
	return serviceResult{rows: rows, message: "Estado consultado no host"}
}

func allowed(u systembus.UnitReport, action string) bool {
	if u.Load != "loaded" {
		return false
	}
	switch action {
	case "start":
		return u.Active == "inactive" || u.Active == "failed"
	case "stop", "restart":
		return u.Active == "active"
	}
	return false
}

func (m liveModel) changeService() tea.Msg {
	m.state.mu.Lock()
	defer m.state.mu.Unlock()
	if m.state.closed {
		return nil
	}
	j := m.state.java
	s := m.fleet.Servers[m.index]
	rows, err := instances.Units(j.Ctx, m.fleet.Servers)
	if err != nil {
		return serviceResult{message: err.Error()}
	}
	if !m.currentTarget(rows) {
		return serviceResult{rows, "Estado mudou. Revise antes de confirmar."}
	}
	if active, _ := j.Active(); len(active) > 0 {
		return serviceResult{rows, "Pare as JVMs locais primeiro."}
	}
	if m.pending != "stop" {
		if s, err = j.Store.UnitProfile(s.ID); err != nil {
			return serviceResult{rows, err.Error()}
		}
	}
	_, err = instances.ControlService(j.Ctx, s, m.pending, rows[m.index].Unit)
	out := m.readServices().(serviceResult)
	if err != nil {
		out.message = err.Error()
	} else if out.rows != nil {
		out.message = "Operação concluída em " + s.Unit()
	}
	return out
}

func (m liveModel) serviceKey(k string) (tea.Model, tea.Cmd) {
	if m.backupPanel.open {
		switch k {
		case "q", "ctrl+c", "esc":
			m.backupPanel = backupResult{}
		case "s", "v":
			m.busy = true
			return m, m.readBackup
		}
		return m, nil
	}
	if k == "v" && m.pending == "" && m.logs.mode == "" && m.width >= 64 && m.height >= 17 {
		m.backupPanel.open = true
		m.busy = true
		return m, m.readBackup
	}
	if m.pending == "" && m.width >= 64 && m.height >= 17 {
		if mode := map[string]string{"l": "recent", "e": "alerts", "b": "boot"}[k]; mode != "" {
			m.logs = logView{mode: mode}
			m.busy = true
			return m, m.readJournal
		}
	}
	if m.logs.mode != "" {
		switch k {
		case "esc", "q", "ctrl+c":
			m.logs = logView{}
		case "up":
			m.logs.offset = min(m.logs.offset+1, max(0, len(m.logs.lines)-max(1, m.height-4)))
		case "down":
			m.logs.offset = max(0, m.logs.offset-1)
		}
		return m, nil
	}
	if k == "esc" || k == "q" || k == "ctrl+c" {
		if m.pending == "" {
			if m.hostOnly {
				return m, tea.Quit
			}
			m.services = false
		}
		m.pending = ""
		m.msg = ""
		return m, nil
	}
	if m.width < 64 || m.height < 17 {
		return m, nil
	}
	if m.pending != "" {
		if k == "enter" {
			m.busy = true
			m.msg = "Aguardando systemd..."
			return m, m.changeService
		}
		m.pending = ""
		return m, nil
	}
	switch k {
	case "up":
		m.index = (m.index + len(m.fleet.Servers) - 1) % len(m.fleet.Servers)
	case "down":
		m.index = (m.index + 1) % len(m.fleet.Servers)
	case "s":
		m.busy = true
		m.msg = "Consultando systemd..."
		return m, m.readServices
	case "c":
		m.busy = true
		m.msg = "Conferindo perfil..."
		return m, m.checkProfile
	case "a", "p", "r":
		action := map[string]string{"a": "start", "p": "stop", "r": "restart"}[k]
		if len(m.fleet.Running) > 0 {
			m.msg = "Pare as JVMs locais primeiro."
			break
		}
		if len(m.units) != len(m.fleet.Servers) || m.units[m.index].Unit != m.fleet.Servers[m.index].Unit() || !allowed(m.units[m.index], action) {
			m.msg = "Ação indisponível. Use s para atualizar."
			break
		}
		m.pending = action
	}
	return m, nil
}

func (m liveModel) serviceLines() []string {
	if m.backupPanel.open {
		s := m.fleet.Servers[m.index]
		lines := []string{"BACKUPS  /  " + s.ID, "s atualizar  Esc voltar", "Destino RC6", s.TimerOutput() + "/archives"}
		if m.busy {
			return append(lines, "Consultando systemd...")
		}
		if m.backupPanel.err != nil {
			return append(lines, m.backupPanel.err.Error())
		}
		for i, r := range m.backupPanel.rows {
			if i == 0 {
				lines = append(lines, "Agenda do Hub • RC6")
			}
			if i == 2 {
				lines = append(lines, "Agenda opcional via RCON")
			}
			lines = append(lines, r.Unit, r.Load+" "+r.Active+"/"+r.Sub)
		}
		return append(lines, "O estado do timer não confirma a integridade da cópia.")
	}
	if m.logs.mode != "" {
		return m.logLines()
	}
	lines := []string{"SYSTEMD  /  SERVIÇOS DO HOST", "Sair do painel mantém os serviços em execução.", ""}
	start := max(0, m.index-3)
	for i := start; i < min(start+4, len(m.fleet.Servers)); i++ {
		mark := " "
		if i == m.index {
			mark = ">"
		}
		state := "desconhecido"
		if i < len(m.units) {
			u := m.units[i]
			state = u.Load + " " + u.Active + "/" + u.Sub
		}
		lines = append(lines, fmt.Sprintf("%s %-24s %s", mark, m.fleet.Servers[i].ID, state))
	}
	s := m.fleet.Servers[m.index]
	lines = append(lines, "", s.Unit(), s.User()+" | "+s.Root())
	if m.busy {
		return append(lines, m.msg)
	}
	if m.pending != "" {
		return append(lines, map[string]string{"start": "Iniciar", "stop": "Parar", "restart": "Reiniciar"}[m.pending]+" "+s.Unit()+"?", "Enter confirma | Esc cancela")
	}
	return append(lines, m.msg, "↑↓ escolher  Tab ações  s atualizar  Esc voltar", "a iniciar  p parar  r reiniciar  l logs  e alertas  v backups")
}

func (m liveModel) currentTarget(rows []systembus.UnitReport) bool {
	return len(rows) == len(m.fleet.Servers) && slices.Equal(rows, m.units) && rows[m.index].Unit == m.fleet.Servers[m.index].Unit() && allowed(rows[m.index], m.pending)
}

type backupResult struct {
	open bool
	rows []systembus.UnitReport
	err  error
}

func (m liveModel) readBackup() tea.Msg {
	rows, err := systembus.Units(m.state.java.Ctx, backupUnits(m.fleet.Servers[m.index]))
	return backupResult{true, rows, err}
}

func (m liveModel) checkProfile() tea.Msg {
	s := m.fleet.Servers[m.index]
	s, err := m.state.java.Store.UnitProfile(s.ID)
	if err != nil {
		return serviceResult{m.units, err.Error()}
	}
	msg := "Unidade compatível com o perfil " + s.ID
	if err := instances.CheckService(m.state.java.Ctx, s); err != nil {
		msg = err.Error()
	}
	return serviceResult{m.units, msg}
}

func backupUnits(s instances.Server) []string {
	return []string{s.SnapshotBase() + ".timer", s.SnapshotBase() + ".service", s.BackupBase() + ".timer", s.BackupBase() + ".service"}
}
