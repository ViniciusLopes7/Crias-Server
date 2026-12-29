package main

import (
	"fmt"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
)

func (m liveModel) serviceFrame(f *amethyst.Frame) {
	s := m.fleet.Servers[m.index]
	back := button("back", "Esc Voltar")
	if m.logs.mode != "" {
		f.Text(" ◆ Diário   /   " + s.Unit() + "   ·   " + m.logs.mode)
		end := max(0, len(m.logs.lines)-m.logs.offset)
		rows := max(1, m.height-4)
		for _, l := range m.logs.lines[max(0, end-rows):end] {
			f.Text(l)
		}
		f.Text(" Roda ou ↑↓ para rolar · Esc volta ao serviço")
		f.Buttons("", button("l", "L Recentes"), button("e", "E Alertas"), button("b", "B Boot"), back)
		return
	}
	if m.backupPanel.open {
		f.Text(" ◆ Agendas de backup   /   " + s.ID)
		f.Text(s.TimerOutput() + "/archives")
		if m.backupPanel.err != nil {
			f.Text(m.backupPanel.err.Error())
		}
		for i, r := range m.backupPanel.rows {
			if i == 0 {
				f.Text(" Agenda do Hub")
			} else if i == 2 {
				f.Text(" Agenda opcional via RCON")
			}
			f.Text(" " + r.Unit)
			f.Text("   " + r.Load + " · " + r.Active + "/" + r.Sub)
		}
		f.Text(" Timer ativo não garante a integridade da cópia.")
		f.Buttons("", button("s", "S Atualizar"), back)
		return
	}
	f.Text(" ◆ Minecraft   /   Serviços do sistema")
	if m.pending == "" {
		f.Buttons("", button("up", "↑ Anterior"), button("down", "↓ Próximo"), button("s", "S Atualizar"))
	}
	state := "Sem informação · atualize a consulta"
	valid := len(m.units) == len(m.fleet.Servers) && m.units[m.index].Unit == s.Unit()
	if valid {
		u := m.units[m.index]
		state = u.Load + " · " + u.Active + "/" + u.Sub
	}
	f.Box(fmt.Sprintf("%d/%d · %s", m.index+1, len(m.fleet.Servers), s.Unit()), state, s.Root())
	if m.pending != "" {
		label := map[string]string{"start": "Iniciar", "stop": "Parar", "restart": "Reiniciar"}[m.pending]
		f.Text(" " + label + " " + s.Unit() + "?")
		f.Text(" Enter confirma · Esc cancela")
		f.Buttons("", button("back", "Cancelar"))

		return
	}
	if valid && len(m.fleet.Running) == 0 {
		u := m.units[m.index]
		if allowed(u, "start") {
			f.Buttons("", button("a", "A Iniciar"))
		}
		if allowed(u, "stop") {
			f.Buttons("", button("p", "P Parar"), button("r", "R Reiniciar"))
		}
	} else if len(m.fleet.Running) > 0 {
		f.Text(" Pare as JVMs locais para controlar o serviço.")
	}
	f.Buttons("", button("c", "C Verificar perfil"), button("v", "V Backups e agendas"))
	f.Buttons("", button("l", "L Logs"), button("e", "E Alertas"), button("b", "B Último boot"))
	f.Buttons("", button("tab", "Tab Ações"), back)
	lines := wrapReport([]string{m.msg}, f.Width)
	for _, line := range lines[:min(len(lines), 4)] {
		f.Text(line)
	}
	f.Text(" Sair do painel mantém os serviços em execução.")
}
