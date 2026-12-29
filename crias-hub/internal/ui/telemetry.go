package ui

import (
	"fmt"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/metrics"
)

func availability(s metrics.Availability) string {
	switch s {
	case metrics.Partial:
		return "parcial"
	case metrics.Waiting:
		return "aguardando"
	case metrics.Permission:
		return "sem permissão"
	case metrics.Invalid:
		return "inválido"
	case metrics.Stale:
		return "obsoleto"
	case metrics.Estimated:
		return "estimado"
	default:
		return "indisponível"
	}
}

func partialSuffix(state metrics.Availability) string {
	if state == metrics.Partial {
		return " (parcial)"
	}
	return ""
}

func percent(s metrics.Sample) string {
	state := s.Diagnostic(metrics.Percent)
	if state != metrics.Available {
		return availability(state)
	}
	if s.Value < 0 || s.Value > 100 {
		return availability(metrics.Invalid)
	}
	return fmt.Sprintf("%.1f%%", s.Value)
}

func memoryText(s metrics.Sample) string {
	state := s.Diagnostic(metrics.Bytes)
	if state != metrics.Available {
		return availability(state)
	}
	return fmt.Sprintf("%.0f MiB", s.Value/1048576)
}

func hostSummary(s metrics.Snapshot) string {
	return "CPU host: " + percent(s.CPU) + " | RAM host: " + memoryText(s.Memory.Used)
}

func inventory(label string, state metrics.Availability, n int) line {
	if !state.Readable() {
		return line{label + ": " + availability(state), muted}
	}
	return line{fmt.Sprintf("%s: %d identificados%s", label, n, partialSuffix(state)), normal}
}

func memoryRows(s metrics.Snapshot) []line {
	rows := []line{
		{"Memória do host · não é heap JVM", heading},
		{"RAM total: " + memoryText(s.Memory.Total) + " | Disponível: " + memoryText(s.Memory.Available), normal},
		{"RAM utilizada: " + percent(s.Memory.Usage) + " | Swap usado: " + memoryText(s.Memory.SwapUsed), normal},
	}
	return append(rows, spaceRow(s))
}
func spaceRow(s metrics.Snapshot) line {
	h := s.Hardware
	if h.Space.State == metrics.Available {
		return line{"Espaço / disponível: " + memoryText(h.Space.Data.Available), normal}
	}
	return line{"Espaço /: " + availability(h.Space.State), muted}
}
func inventoryRows(s metrics.Snapshot) []line {
	h := s.Hardware
	return []line{
		inventory("Políticas CPU", h.Frequencies.State, len(h.Frequencies.Data.Policies)),
		inventory("Sensores hwmon", h.Sensors.State, len(h.Sensors.Data.Values)),
		inventory("Zonas térmicas", h.Thermal.State, len(h.Thermal.Data.Values)),
		inventory("Domínios de energia", h.Domains.State, len(h.Domains.Data.Values)),
		inventory("Baterias e fontes", h.Supplies.State, len(h.Supplies.Data.Batteries)+len(h.Supplies.Data.External)),
		inventory("Interfaces de rede", h.Network.State, len(h.Network.Data.Values)),
		inventory("Dispositivos de bloco", h.Disk.State, len(h.Disk.Data.Values))}
}
func telemetryRows(s metrics.Snapshot, hardware bool) []line {
	rows := memoryRows(s)
	if hardware {
		rows = append(rows, line{"Controles: não validados / bloqueados", muted})
		rows = append(rows, inventoryRows(s)...)
	}
	return append(rows, line{"Ações administrativas: ainda não conectadas.", muted})
}
