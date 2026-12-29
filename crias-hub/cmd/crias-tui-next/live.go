package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/systembus"
	"github.com/charmbracelet/x/ansi"
)

type liveState struct {
	downloads string
	java      *instances.Java
	mu        sync.Mutex
	closed    bool
}
type liveModel struct {
	message              *amethyst.Report
	color, classic       bool
	help                 bool
	menu                 *actionMenu
	busyTicks            int
	selectStart          bool
	hostView             []string
	tuning               instances.TunePlan
	backupPanel          backupResult
	logs                 logView
	reconcile            syncReview
	setup                fleetReview
	automatic            string
	graph                bool
	readings             []instances.Reading
	edit                 settings
	telemetry            bool
	usage                map[string]instances.Usage
	pack                 packScreen
	rollbackFrom         string
	hostOnly             bool
	services             bool
	units                []systembus.UnitReport
	proposal             *instances.Proposal
	panel                panel
	state                *liveState
	fleet                instances.Fleet
	width, height, index int
	pending, msg         string
	busy                 bool
}
type result struct {
	running map[string]bool
	message string
}
type pulse struct{}

func tick() tea.Cmd { return tea.Tick(time.Second, func(time.Time) tea.Msg { return pulse{} }) }
func (m liveModel) Init() tea.Cmd {
	if m.hostOnly {
		return m.readServices
	}
	return tick()
}
func (m liveModel) perform() tea.Msg {
	m.state.mu.Lock()
	defer m.state.mu.Unlock()
	if m.state.closed {
		return nil
	}
	j := m.state.java
	before, _ := j.Active()
	if !maps.Equal(before, m.fleet.Running) {
		return result{before, "Estado mudou. Confira e confirme novamente."}
	}
	var s instances.Server
	if m.pending != "install" {
		s = m.fleet.Servers[m.index]
	}
	var err error
	message := "Operação concluída"
	switch m.pending {
	case "tune":
		if len(before) > 0 || m.tuning.Confirm == "" || s != m.tuning.Before {
			return result{before, "Perfil alterado ou ativo. Revise o ajuste."}
		}
		_, err = m.planTune(s, m.tuning.Confirm)
		message = "Ajuste salvo no catálogo local."
	case "sync":
		message, err = m.syncProfiles()
	case "provision":
		message, err = m.applyProvision()
	case "storage":
		inv, e := j.Store.Inventory(j.Ctx, s.ID)
		err = e
		message = fmt.Sprintf("MiB atual %.0f | antigas %.0f | backups %.0f", float64(inv.CurrentBytes)/(1<<20), float64(inv.HistoryBytes)/(1<<20), float64(inv.BackupBytes)/(1<<20))
	case "update":
		if len(before) > 0 {
			err = errors.New("pare todos antes de atualizar")
		} else {
			_, err = applyPack(j.Ctx, j.Store, *m.pack.review, m.pack.plan)
			message = "Atualização concluída em " + s.ID
		}
	case "install":
		if len(before) > 0 {
			err = errors.New("pare todos antes de instalar")
		} else if err = m.checkInstallProfile(m.proposal.Spec); err == nil {
			if m.pack.guided {
				err = m.saveDraft()
			}
			if err == nil {
				_, err = applyPack(j.Ctx, j.Store, *m.proposal, m.pack.plan)
			}
			if err == nil && m.pack.guided {
				if e := j.Store.ClearDraft(m.proposal.Spec.ID); e != nil {
					return result{before, "Instalado, mas o rascunho permanece."}
				}
			}
			message = fmt.Sprintf("%s | %s | parado", m.proposal.Spec.ID, m.proposal.Spec.Endpoint())
		}
	case "rollback":
		if len(before) > 0 {
			err = errors.New("pare todos antes de reverter")
		} else {
			_, err = j.Store.Rollback(s.ID, m.rollbackFrom)
			message = "Backup anterior à atualização restaurado"
		}
	case "restore":
		if len(before) > 0 {
			err = errors.New("pare todos antes de restaurar")
		} else {
			_, err = j.Store.Snapshot("restore", s.ID, "", m.panel.keys[m.panel.offset], nil)
			message = "Restauração concluída. Geração anterior preservada."
		}
	case "command":
		err = j.Send(s.ID, m.panel.input)
		message = "Enviado a " + s.ID + " · confira o log"
	case "stop":
		err = j.SaveStop(s)
	case "start":
		f := j.Store.Fleet(m.fleet.Budget.Memory)
		f.Mode = m.fleet.Mode
		f.Budget.CPU = min(f.Budget.CPU, m.fleet.Budget.CPU)
		err = new(instances.Controller).Apply(f, s.ID, j)
	case "backup":
		var key string
		key, err = j.Backup(s.ID)
		message = "Backup " + key
	}
	if err != nil {
		message = "Falha: " + err.Error()
	}
	active, _ := j.Active()
	return result{active, message}
}
func (m liveModel) Update(event tea.Msg) (tea.Model, tea.Cmd) {
	if m.message != nil {
		switch v := event.(type) {
		case tea.WindowSizeMsg:
			m.message.Resize(v.Width, v.Height)
		case tea.KeyPressMsg, tea.MouseMsg, tea.PasteMsg:
			next, cmd := m.message.Update(event)
			if cmd != nil {
				m.message = nil
			} else {
				r := next.(amethyst.Report)
				m.message = &r
			}
			return m, nil
		}
	}
	switch v := event.(type) {
	case tea.PasteMsg:
		if !m.busy && m.width >= 64 && m.height >= 17 && (m.pack.step == "id" || m.pack.step == "file") {
			if printable(v.Content) != v.Content || amethyst.Clean(v.Content) != v.Content || len(m.pack.input)+len(v.Content) > 4096 {
				m.msg = "Cole uma única linha de até 4096 bytes."
			} else {
				m.pack.input += v.Content
				m.msg = ""
			}
		}
		return m, nil
	case tea.MouseMsg:
		return m.pointer(v)
	case autoResult:
		m.busy = false
		m.automatic = ""
		m.msg = string(v)
		return m, nil
	case pulse:
		if m.busy {
			m.busyTicks++
		} else {
			m.busyTicks = 0
		}
		if m.hostView != nil {
			m.hostView = instances.HostLinesForPanel(m.classic)
		}
		if !m.busy && m.state.mu.TryLock() {
			active, _ := m.state.java.Active()
			id, due := m.state.java.NextBackup()
			if m.telemetry && !m.services {
				m.usage = m.state.java.Usage()
				if m.graph {
					m.readings = m.state.java.History(m.fleet.Servers[m.index].ID)
				}
			}
			if (m.panel.kind == "logs" || m.panel.kind == "console") && m.panel.offset == 0 {
				m.readLogs()
			}
			m.state.mu.Unlock()
			if id != "" && !time.Now().Before(due) && m.pending == "" && !m.edit.reviewing && !m.panel.confirm {
				m.automatic = id
				m.busy = true
				return m, tea.Batch(tick(), m.runAutomatic)
			}
			if !maps.Equal(active, m.fleet.Running) {
				m.graph = false
				m.readings = nil
				m.fleet.Running = active
				m.pending = ""
				m.panel.confirm = false
				m.menu = nil
				m.msg = "Estado alterado. Confira os logs."
			}
		}
		return m, tick()
	case settingsResult:
		m.busy = false
		if v.err != nil {
			m.msg = "Falha: " + v.err.Error()
			m.edit = settings{}
			return m, nil
		}
		if m.edit.mode == "a" {
			m.msg = "Agendamento salvo."
			m.edit = settings{}
			return m, nil
		}
		if m.edit.mode == "f" {
			m.edit.checks = v.checks
			return m, nil
		}
		if m.edit.mode == "j" {
			if !m.edit.reviewing {
				m.edit.game = v.game
				m.edit.fields = v.game.Values
				return m, nil
			}
			m.msg = "Jogo salvo. Backup " + v.token
			m.edit = settings{}
			return m, nil
		}
		if m.edit.mode == "p" && !m.edit.reviewing {
			m.edit.plan = v.plan
			m.edit.reviewing = true
			return m, nil
		}
		if m.edit.mode == "e" {
			m.fleet.Servers = m.state.java.Store.Fleet(m.fleet.Budget.Memory).Servers
			m.msg = "Perfil salvo."
		} else {
			m.msg = fmt.Sprintf("Cópias excluídas: %d | %.1f MiB lógicos", len(v.plan.Remove), float64(v.plan.Bytes)/(1<<20))
		}
		m.edit = settings{}
	case logView:
		m.logs = v
		m.busy = false
	case backupResult:
		m.backupPanel = v
		m.busy = false
	case serviceResult:
		m.units = v.rows
		m.msg = v.message
		m.pending = ""
		m.busy = false
	case reviewed:
		m.busy = false
		if v.err != nil {
			m.msg = v.err.Error()
		} else {
			m.pack.plan = v.plan
			m.pack.review = v.p
			m.pack.step = "review"
		}
	case result:
		if m.pending == "tune" {
			m.fleet.Servers = m.state.java.Store.Fleet(m.fleet.Budget.Memory).Servers
			m.tuning = instances.TunePlan{}
		}
		if m.pending == "update" {
			m.pack = packScreen{}
		}
		if m.pending == "install" {
			if m.state.java.Store.Entries[m.proposal.Spec.ID] != nil {
				m.pack = packScreen{}
				m.fleet.Servers = m.state.java.Store.Fleet(m.fleet.Budget.Memory).Servers
				for i, x := range m.fleet.Servers {
					if x.ID == m.proposal.Spec.ID {
						m.index = i
					}
				}
			} else {
				m.pack.step = "file"
				m.pack.review = nil
				m.pack.plan = packPlan{}
			}
			m.proposal = nil
		}
		if m.pending == "restore" {
			m.panel = panel{}
		}
		if m.pending == "command" {
			m.panel.input = ""
			m.readLogs()
		}
		m.usage = nil
		m.fleet.Running = v.running
		m.msg = v.message
		m.busy = false
		m.pending = ""
	case tea.WindowSizeMsg:
		m.panel.confirm = false
		if !m.busy {
			m.edit.reviewing = false
			m.edit.typed = ""
			m.edit.offset = 0
			m.edit.plan = instances.Retention{}
		}
		m.width, m.height = v.Width, v.Height
		m.reflowChanges()
		if !m.busy {
			m.pending = ""
			if m.selectStart && m.width >= 64 && m.height >= 17 {
				m.pending = "start"
			}
		}
		m.selectStart = false
	case tea.KeyPressMsg:
		k := v.String()
		if k == "f8" && !m.classic && m.pending == "" && m.menu == nil && !m.help {
			return m.openMessage()
		}
		if m.help {
			m.help = false
			return m, nil
		}
		if m.busy {
			return m, nil
		}
		if m.hostView != nil {
			if k == "esc" || k == "f6" || k == "q" || k == "ctrl+c" {
				m.hostView = nil
			}
			return m, nil
		}
		if m.graph {
			if k == "esc" || k == "g" || k == "q" || k == "ctrl+c" {
				m.graph = false
				m.readings = nil
			}
			return m, nil
		}
		if m.edit.mode != "" {
			return m.settingsKey(v)
		}
		if m.pack.step != "" {
			return m.packKey(v)
		}
		if m.menu != nil {
			k = m.menuKey(v)
			if k == "" {
				return m, nil
			}
		} else if (k == "tab" || k == "right") && m.pending == "" && m.logs.mode == "" && !m.backupPanel.open && m.panel.kind == "" && m.width >= 64 && m.height >= 17 {
			m.menu = &actionMenu{}
			return m, nil
		}
		if m.services {
			return m.serviceKey(k)
		}
		if m.panel.kind != "" {
			return m.panelKey(v)
		}
		if k == "q" || k == "ctrl+c" {
			if len(m.fleet.Running) == 0 {
				return m, tea.Quit
			}
			m.pending = "quit"
			m.msg = ""
			return m, nil
		}
		if k == "esc" {
			m.pending = ""
			m.msg = ""
			return m, nil
		}
		if m.width < 64 || m.height < 17 {
			return m, nil
		}
		if m.pending != "" {
			if m.pending == "sync" {
				if k == "up" || k == "down" {
					n := len(m.reconcile.rows)
					delta := 1
					if k == "up" {
						delta = -1
					}
					m.reconcile.index = (m.reconcile.index + delta + n) % n
					return m, nil
				}
				if m.reconcile.token == "" {
					m.pending = ""
					return m, nil
				}
			}
			if m.pending == "provision" && (k == "up" || k == "down") {
				delta := 1
				if k == "up" {
					delta = -1
				}
				m.setup.offset = (m.setup.offset + delta + len(m.setup.servers)) % len(m.setup.servers)
				return m, nil
			}
			if k != "enter" {
				m.pending = ""
				return m, nil
			}
			if m.pending == "provision" && m.setup.summary.Added == 0 {
				m.pending = ""
				return m, nil
			}
			if m.pending == "quit" {
				return m, tea.Quit
			}
			m.busy = true
			m.msg = "Aguarde a confirmação do servidor..."
			return m, m.perform
		}
		m.msg = ""
		if k == "?" || k == "f1" {
			m.help = true
			return m, nil
		}
		if k == "f6" {
			m.hostView = instances.HostLinesForPanel(m.classic)
			return m, nil
		}
		if k == "i" {
			if len(m.fleet.Running) > 0 {
				m.msg = "Pare todos antes de instalar"
			} else if m.proposal == nil {
				m.pack = packScreen{step: "id"}
			} else {
				m.pack = packScreen{step: "file", spec: m.proposal.Spec, input: m.proposal.File}
				m.busy = true
				return m, m.reviewPack(m.proposal)
			}
			return m, nil
		}
		if len(m.fleet.Servers) == 0 {
			return m, nil
		}
		s := m.fleet.Servers[m.index]
		switch k {
		case "y", "w":
			if len(m.fleet.Running) > 0 {
				m.msg = "Pare as JVMs locais primeiro."
				break
			}
			review, err := m.reviewSync(k == "w")
			if err != nil {
				m.msg = err.Error()
				break
			}
			m.reconcile = review
			m.pending = "sync"
		case "n":
			if len(m.fleet.Running) > 0 {
				m.msg = "Pare as JVMs locais primeiro."
				break
			}
			review, err := m.reviewProvision()
			if err != nil {
				m.msg = err.Error()
				break
			}
			m.setup = review
			m.pending = "provision"
		case "a":
			w := openSettings("a", s)
			w.previous = "off"
			if pol := m.state.java.Store.Entries[s.ID].Policy; pol != nil {
				w.previous = pol.Interval
				if pol.Paused {
					w.detail = "Pausado após falha. Confirme para reativar."
				}
			}
			w.fields[0] = w.previous
			if job, ok := m.state.java.Schedules()[s.ID]; ok {
				if job.Failure != "" {
					w.detail = "Falha | " + job.Failure
				} else {
					w.detail = "Próximo backup | " + job.Next.Local().Format("02/01 15:04:05")
				}
			}
			m.edit = w
		case "e", "p", "j", "f":
			if len(m.fleet.Running) > 0 {
				m.msg = "Pare as JVMs locais primeiro."
				break
			}
			m.edit = openSettings(k, s)
			if k == "j" || k == "f" {
				m.busy = true
				return m, m.runSettings
			}
		case "d":
			if len(m.fleet.Running) > 0 {
				m.msg = "Pare todos antes de medir o disco"
				break
			}
			m.busy = true
			m.pending = "storage"
			m.msg = "Calculando espaço..."
			return m, m.perform
		case "g":
			if !m.telemetry {
				m.msg = "Ative a coleta com t."
				break
			}
			if !m.fleet.Running[s.ID] {
				m.msg = "Inicie a instância primeiro."
				break
			}
			m.graph = true
			m.state.mu.Lock()
			m.readings = m.state.java.History(s.ID)
			m.state.mu.Unlock()
		case "o":
			if len(m.fleet.Running) > 0 {
				m.msg = "Pare as JVMs antes do ajuste."
				break
			}
			p, err := m.planTune(s, "")
			if err != nil {
				m.msg = err.Error()
				break
			}
			if p.Confirm == "" {
				m.msg = "Perfil já ajustado."
				break
			}
			m.tuning = p
			m.pending = "tune"
		case "t":
			m.telemetry = !m.telemetry
			m.state.mu.Lock()
			m.state.java.ResetUsage()
			m.state.mu.Unlock()
			m.usage = nil
		case "h":
			m.pack = packScreen{step: "versions", spec: s}
		case "u":
			if len(m.fleet.Running) > 0 {
				m.msg = "Pare todos antes de atualizar"
				break
			}
			m.pack = packScreen{step: "file", spec: s, current: m.state.java.Store.Entries[s.ID].Current}
		case "s":
			m.services = true
			m.units = nil
			m.busy = true
			m.msg = "Consultando systemd..."
			return m, m.readServices
		case "v":
			entry := m.state.java.Store.Entries[s.ID]
			if len(m.fleet.Running) > 0 {
				m.msg = "Pare todos antes de reverter"
				break
			}
			if entry.Rollback == "" {
				m.msg = "Sem atualização para reverter"
				break
			}
			m.rollbackFrom = entry.Current
			m.pending = "rollback"
		case "r":
			if len(m.fleet.Running) > 0 {
				m.msg = "Pare todos antes de restaurar"
				break
			}
			keys := slices.Sorted(maps.Keys(m.state.java.Store.Entries[s.ID].Backups))
			if len(keys) == 0 {
				m.msg = "Nenhum backup disponível"
				break
			}
			m.panel = panel{kind: "restaurar", keys: keys}
		case "l", "c":
			if k == "c" && !m.fleet.Running[s.ID] {
				m.msg = "Inicie a instância antes de abrir o console"
				break
			}
			m.panel.kind = "logs"
			if k == "c" {
				m.panel.kind = "console"
			}
			m.readLogs()
		case "down":
			m.index = (m.index + 1) % len(m.fleet.Servers)
		case "up":
			m.index = (m.index + len(m.fleet.Servers) - 1) % len(m.fleet.Servers)
		case "m":
			if m.fleet.Mode == instances.Parallel && len(m.fleet.Running) > 1 {
				m.msg = "Pare as demais instâncias primeiro"
			} else {
				m.fleet.Mode = 1 - m.fleet.Mode
			}
		case "b":
			m.pending = "backup"
		case "enter":
			if m.fleet.Running[s.ID] {
				m.pending = "stop"
			} else {
				m.pending = "start"
			}
		}
	}
	return m, nil
}
func (m liveModel) View() tea.View {
	if m.message != nil {
		return m.message.View()
	}
	if !m.classic && m.busy && m.width >= 64 && m.height >= 17 {
		f := m.progressFrame()
		return f.View()
	}
	if !m.classic && !m.busy && m.menu != nil && m.width >= 64 && m.height >= 17 {
		f := m.actionsFrame()
		return f.View()
	}
	if f, ok := m.subframe(); ok {
		return f.View()
	}
	if m.showOverview() {
		f := m.overview()
		return f.View()
	}
	if m.automatic != "" {
		v := tea.NewView(fmt.Sprintf("Backup agendado • %s • %ds", m.automatic, m.busyTicks))
		v.AltScreen = true
		return v
	}
	lines := []string{"CRIAS HUB  /  Instâncias locais  /  ? ajuda"}
	if m.width < 64 || m.height < 17 {
		lines = append(lines, "Amplie para 64x17")
	} else if len(m.fleet.Servers) == 0 {
		lines = append(lines, "Nenhuma instância cadastrada", "Tab ações  |  i instalar  |  F6 host  |  q sair", m.msg)
	} else if m.graph {
		lines = m.historyLines()
	} else if m.services {
		lines = m.serviceLines()
	} else {
		mode := "Exclusivo"
		if m.fleet.Mode == instances.Parallel {
			mode = "Simultâneo"
		}
		lines = append(lines, fmt.Sprintf("%s  |  %d MiB  |  %d em execução", mode, m.fleet.Budget.Memory, len(m.fleet.Running)), "")
		if m.telemetry {
			lines[2] = "  Instância                 Estado      CPU %     RSS MiB"
		}
		start := max(0, m.index-3)
		for i := start; i < min(start+4, len(m.fleet.Servers)); i++ {
			s := m.fleet.Servers[i]
			status, mark := "parado", " "
			if m.fleet.Running[s.ID] {
				status = "ativo"
			}
			if i == m.index {
				mark = ">"
			}
			if m.telemetry {
				cpu, rss := "—", "—"
				if u, ok := m.usage[s.ID]; ok && m.fleet.Running[s.ID] {
					if u.Alert != "" {
						status = "!" + u.Alert
					}
					rss = fmt.Sprintf("%.1f", float64(u.RSSBytes)/(1<<20))
					if u.CPUPercent != nil {
						cpu = fmt.Sprintf("%.1f", *u.CPUPercent)
					}
				}
				lines = append(lines, fmt.Sprintf("%s %-24s  %-8s  %7s  %10s", mark, s.ID, status, cpu, rss))
			} else {
				lines = append(lines, fmt.Sprintf("%s %-24s  %-6s  %5d  %d MiB", mark, s.ID, status, s.Game, s.Limit))
			}
		}
		s := m.fleet.Servers[m.index]
		lines = append(lines, "", s.Name+" | mundo "+s.World, "")
		notice, hint := m.confirmationText()
		lines = append(lines, notice...)
		lines = append(lines, hint)
		if !m.busy && m.pending != "" {
			lines = append(lines, "Enter confirma  |  Esc cancela")
		} else if !m.busy {
			lines = append(lines, "↑↓ escolher   Enter iniciar/parar   Tab ações   q sair", "b backup   c console   l logs   s serviços   ? atalhos")
		}
	}
	if m.pending == "tune" && m.width >= 64 && m.height >= 17 {
		lines = m.tuneLines()
	}
	if m.pending == "sync" && m.width >= 64 && m.height >= 17 {
		lines = m.syncLines()
	}
	if m.pending == "provision" && m.width >= 64 && m.height >= 17 {
		lines = m.provisionLines()
	}
	if m.edit.mode != "" && m.width >= 64 && m.height >= 17 {
		lines = m.settingsLines()
	}
	if m.pack.step != "" && m.width >= 64 && m.height >= 17 {
		lines = m.packLines()
	}
	if m.panel.kind != "" {
		lines = m.panelLines()
	}
	if m.hostView != nil && m.width >= 64 && m.height >= 17 {
		lines = append(m.hostView, "Esc voltar")
	}
	if m.menu != nil && m.width >= 64 && m.height >= 17 {
		lines = m.menuLines()
	}
	if m.help && m.width >= 64 && m.height >= 17 {
		lines = []string{
			"CRIAS HUB  /  Ajuda • Instâncias locais", "",
			"↑↓   Mover a seleção      Enter   Revisar início ou parada",
			"m    Exclusivo ou simultâneo     i    Instalar",
			"c    Console    l    Logs        t    Telemetria",
			"b    Backup     r    Restaurar   a    Agenda",
			"h    Versões    u    Atualizar   v    Reverter",
			"e    Perfil     o    Ajustes     j    Jogo",
			"g    Histórico  d    Disco       p    Retenção",
			"n    Provisionar   y   Sincronizar   s   Serviços",
			"F6   Host          w   Diagnóstico   f   Teste", "",
			"Esc cancela a confirmação. q sai e encerra jogos locais.",
			"Qualquer tecla volta ao painel.",
		}
	}
	if m.busy && m.width >= 64 && m.height >= 17 {
		lines = append(lines[:min(len(lines), m.height-2)], fmt.Sprintf("Em andamento  •  %ds", m.busyTicks))
	}
	lines = lines[:min(len(lines), max(0, m.height-1))]
	for i, l := range lines {
		l = amethyst.Clean(l)
		lines[i] = ansi.Truncate(l, max(0, m.width-1), "")
	}
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	if !m.classic && (m.menu != nil || m.pending != "" || m.hostView != nil || m.help || m.graph || m.edit.mode != "") {
		v.MouseMode = amethyst.MouseMode()
	}
	return v
}
func live(ctx context.Context, j *instances.Java, f instances.Fleet, proposal *instances.Proposal, hostOnly bool, wizard packScreen, selected string, start bool) error {
	dir, err := os.MkdirTemp("", "hub-modrinth-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	state := &liveState{java: j, downloads: dir}
	model := liveModel{state: state, fleet: f, proposal: proposal, services: hostOnly, hostOnly: hostOnly, busy: hostOnly}
	model.terminalOptions()
	model.pack = wizard
	if selected != "" {
		for i, s := range f.Servers {
			if s.ID == selected {
				model.index = i
				model.selectStart = start
				break
			}
		}
	}
	if hostOnly {
		model.msg = "Consultando systemd..."
	}
	_, err = tea.NewProgram(model, tea.WithContext(ctx)).Run()
	state.mu.Lock()
	defer state.mu.Unlock()
	state.closed = true
	return errors.Join(err, j.Close())
}

type autoResult string

func (m liveModel) runAutomatic() tea.Msg {
	m.state.mu.Lock()
	defer m.state.mu.Unlock()
	if m.state.closed {
		return nil
	}
	j := m.state.java
	id, due := j.NextBackup()
	if id != m.automatic || time.Now().Before(due) {
		return autoResult("Agenda alterada.")
	}
	if err := j.RunDue(time.Now()); err != nil {
		return autoResult("Falha em " + id + " | " + err.Error())
	}
	return autoResult("Backup agendado concluído | " + id)
}

func (m liveModel) confirmationText() ([]string, string) {
	s := m.fleet.Servers[m.index]
	var lines []string
	hint := m.msg
	if !m.busy {
		switch m.pending {
		case "start":
			hint = "Iniciar " + s.ID + "?"
			if m.fleet.Mode == instances.Exclusive {
				for old := range m.fleet.Running {
					lines = append(lines, "Salvar e parar "+old)
					hint = "Depois iniciar " + s.ID + "?"
				}
			}
		case "stop":
			hint = "Salvar e parar " + s.ID + "?"
		case "rollback":
			lines = append(lines, "O mundo também volta ao backup pré-atualização.")
			hint = "Reverter " + s.ID + "?"
		case "backup":
			hint = "Criar backup de " + s.ID + "?"
			if m.fleet.Running[s.ID] {
				lines = append(lines, "Pausa temporária do salvamento automático.")
			}
		case "quit":
			hint = "Salvar e parar todos antes de sair?"
		}
	}

	return lines, hint
}
