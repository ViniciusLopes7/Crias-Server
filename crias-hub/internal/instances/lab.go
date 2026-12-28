package instances

import "fmt"

// Lab is session-local. No live service, file or port is changed.
type Lab struct {
	Fleet
	Index   int
	Pending bool
	Message string
}

func Demo() *Lab {
	return &Lab{Fleet: Fleet{Servers: []Server{
		{"", "", "criasrealms", "CriasRealms", "mundo-crias", 25565, 25575, 25565, 24454, 4096, 5120, 200, 0, ""},
		{"", "", "the-nest", "The Nest", "mundo-nest", 25566, 25576, 25566, 24455, 3072, 4096, 150, 0, ""},
		{"", "", "vanilla", "Vanilla", "mundo-vanilla", 25565, 25577, 25565, 24456, 1536, 2048, 100, 0, ""},
	}, Running: map[string]bool{"criasrealms": true}, Budget: Budget{10240, 400, 8192}}}
}
func (l *Lab) Key(k string) bool {
	s := l.Servers[l.Index]
	if l.Pending {
		l.Pending = false
		l.Message = "Cancelado"
		if k == "enter" {
			if l.Running[s.ID] {
				delete(l.Running, s.ID)
				l.Message = "Parada simulada"
				return true
			}
			plan, err := l.Switch(s.ID)
			if err != nil {
				l.Message = err.Error()
				return true
			}
			delete(l.Running, plan.Stop)
			l.Running[plan.Start] = true
			l.Message = "Início simulado"
			return true
		}
		if k == "esc" {
			return true
		}
	}
	switch k {
	case "down", "up":
		d := 1
		if k == "up" {
			d = -1
		}
		l.Index = (l.Index + d + len(l.Servers)) % len(l.Servers)
		l.Message = ""
	case "m", "M":
		if l.Mode == Parallel && len(l.Running) > 1 {
			l.Message = "Pare as demais antes de voltar"
			return true
		}
		l.Mode = 1 - l.Mode
		l.Message = ""
	case "enter":
		if l.Running[s.ID] {
			l.Message = "Parar " + s.ID + "?"
			l.Pending = true
			return true
		}
		p, err := l.Switch(s.ID)
		if err != nil {
			l.Message = err.Error()
			return true
		}
		l.Message = "Iniciar " + p.Start + "?"
		if p.Stop != "" {
			l.Message = "Trocar " + p.Stop + " por " + p.Start + "?"
		}
		l.Pending = true
	default:
		return false
	}
	return true
}
func (l *Lab) Rows() []string {
	mode := "exclusivo"
	if l.Mode == Parallel {
		mode = "simultâneo"
	}
	rows := []string{"SIMULAÇÃO | " + mode + " | M: modo"}
	start := max(0, l.Index-2)
	for i := start; i < min(start+3, len(l.Servers)); i++ {
		s := l.Servers[i]
		mark := " "
		if l.Index == i {
			mark = ">"
		}
		status := "parado"
		if l.Running[s.ID] {
			status = "ativo"
		}
		rows = append(rows, fmt.Sprintf("%s %-12s %s  %d  %d MiB", mark, s.Name, status, s.Game, s.Limit))
	}
	s := l.Servers[l.Index]
	action := "↑ ↓: escolher | Enter: iniciar/parar"
	if l.Pending {
		action = "Enter: confirmar | Esc: cancelar"
	}
	return append(rows, "Mundo: "+s.World, fmt.Sprintf("RCON %d | Query %d | Voz %d", s.RCON, s.Query, s.Voice), fmt.Sprintf("ID: %s | %d/%d", s.ID, l.Index+1, len(l.Servers)), l.Message, action)
}
