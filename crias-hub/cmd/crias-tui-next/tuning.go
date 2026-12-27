package main

import (
	"fmt"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func (m liveModel) planTune(s instances.Server, confirm string) (instances.TunePlan, error) {
	h, err := instances.Resources()
	if err != nil {
		return instances.TunePlan{}, err
	}
	// Round the preview down and leave headroom for short-lived allocations.
	budget := min(m.fleet.Budget.Memory, h.GameBudgetMiB, max(1024, h.AvailableMiB-256)/256*256, h.AvailableMiB)
	if confirm != "" {
		budget = m.tuning.SessionMiB
		if budget > min(m.fleet.Budget.Memory, h.AvailableMiB) {
			return instances.TunePlan{}, fmt.Errorf("memória disponível mudou, revise o ajuste")
		}
	}
	return m.state.java.Store.TuneSession(s.ID, h.Hardware, m.fleet.Mode, budget, confirm)
}

func (m liveModel) tuneLines() []string {
	p := m.tuning
	mode := "Exclusivo"
	if p.Mode == instances.Parallel {
		mode = "Simultâneo"
	}
	lines := []string{"AJUSTE LOCAL  /  " + p.Before.ID + "  /  " + mode,
		fmt.Sprintf("Host %s  |  %d MiB  |  CPU %d%%", p.Host.Tier, p.Host.MemoryMiB, p.Host.CPUPercent),
		fmt.Sprintf("Reserva %d MiB  |  orçamento %d MiB", p.ReserveMiB, p.SessionMiB),
		fmt.Sprintf("Outros perfis considerados  %d MiB  %d%%", p.OtherMiB, p.OtherCPU), "",
		"                   Atual       Proposto",
		fmt.Sprintf("Heap (MiB)       %7d        %7d", p.Before.Heap, p.After.Heap),
		fmt.Sprintf("Limite (MiB)     %7d        %7d", p.Before.Limit, p.After.Limit),
		fmt.Sprintf("CPU (%%)          %7d        %7d", p.Before.CPU, p.After.CPU), "",
		"A JVM local usa o heap. Cotas rígidas exigem systemd.",
		"A unidade do host não será alterada."}
	if m.busy {
		return append(lines, "Salvando...")
	}
	return append(lines, "Enter aplica | Esc cancela")
}
