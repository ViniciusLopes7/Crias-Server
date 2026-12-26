package main

import (
	"errors"
	"fmt"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/provision"
)

type fleetReview struct {
	summary provision.Summary
	servers []instances.Server
	budget  instances.Budget
	offset  int
}

func (m liveModel) reviewProvision() (fleetReview, error) {
	store := m.state.java.Store
	f, err := store.UnitFleet(m.fleet.Budget.Memory)
	if err != nil {
		return fleetReview{}, err
	}

	summary, err := provision.Review(store.ProvisionRoot(), f.Servers, f.Budget)
	return fleetReview{summary, f.Servers, f.Budget, m.index}, err
}

// Called from perform while the live session lock is held.
func (m liveModel) applyProvision() (string, error) {
	if len(m.fleet.Running) != 0 {
		return "", errors.New("pare as JVMs locais primeiro")
	}
	store := m.state.java.Store
	f, err := store.UnitFleet(m.fleet.Budget.Memory)
	if err != nil {
		return "", err
	}

	result, err := provision.Apply(store.ProvisionRoot(), f.Servers, f.Budget, &m.setup.summary)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("provision/ | Novas %d | Preservadas %d", result.Added, result.Preserved), nil
}

func (m liveModel) provisionLines() []string {
	r := m.setup
	mem, cpu := 0, 0
	for _, s := range r.servers {
		mem += s.Limit
		cpu += s.CPU
	}
	lines := []string{"PROVISIONAMENTO LOCAL  /  MINECRAFT",
		"Destino: provision/ dentro da área de instâncias",
		"Sem iniciar serviços, copiar mundos ou instalar jogos.",
		fmt.Sprintf("Novas %d  |  Preservadas %d", r.summary.Added, r.summary.Preserved),
		fmt.Sprintf("RAM %d/%d MiB   CPU %d/%d%%", mem, r.budget.Memory, cpu, r.budget.CPU),
		"  Instância                 Jogo   Voz    Situação"}
	start := max(0, r.offset-3)
	for i := start; i < min(len(r.servers), start+4); i++ {
		s := r.servers[i]
		mark, status := " ", "preservar"
		if i == r.offset {
			mark = ">"
		}
		if r.summary.IsNew(s.ID) {
			status = "adicionar"
		}
		lines = append(lines, fmt.Sprintf("%s %-24s %5d  %5d  %s", mark, s.ID, s.Game, s.Voice, status))
	}
	s := r.servers[r.offset]
	if s.UnitLoader != "" {
		lines = append(lines, "Loader "+s.UnitLoader)
	}
	lines = append(lines, fmt.Sprintf("%s | RCON %d | Query %d", s.User(), s.RCON, s.Query),
		fmt.Sprintf("↑ ↓ revisar %d/%d", r.offset+1, len(r.servers)))
	switch {
	case m.busy:
		lines = append(lines, "Preparando arquivos...")
	case r.summary.Added == 0:
		lines = append(lines, "Plano já registrado. Esc para voltar.")
	case r.summary.Resume:
		lines = append(lines, "Enter retoma o plano pendente | Esc cancela")
	default:
		lines = append(lines, "Enter aplica o plano completo | Esc cancela")
	}
	return lines
}
