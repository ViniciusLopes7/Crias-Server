package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/provision"
)

var sources = [...]string{"MRPack / Modrinth", "vanilla", "fabric", "quilt", "forge", "neoforge"}

func (m liveModel) reviewBase() reviewed {
	w := m.pack
	ctx, cancel := context.WithTimeout(m.state.java.Ctx, 5*time.Minute)
	defer cancel()
	dir, err := os.MkdirTemp("", "hub-base-review-")
	if err != nil {
		return reviewed{err: err}
	}
	defer os.RemoveAll(dir)
	h, err := instances.DetectHardware()
	if err != nil {
		return reviewed{err: err}
	}
	spec := provision.GameSpec{Game: "minecraft", Version: strings.TrimSpace(w.input), Loader: sources[w.source], Port: w.spec.Game, Output: filepath.Join(dir, "server"), QuietInstaller: true}
	if err = provision.ResolveBase(ctx, &spec); err != nil {
		return reviewed{err: err}
	}
	r, err := provision.InstallOfficial(ctx, spec, h, false)
	if err != nil {
		return reviewed{err: err}
	}
	spec.SHA256 = r.SHA256
	spec.Output = ""
	p := &instances.Proposal{Spec: w.spec, Minecraft: spec.Version, Name: "Minecraft oficial", Version: spec.Version, Hash: r.SHA256, Java: instances.PlanJava(spec.Version)}
	p.SelectSuggested()
	return reviewed{p: p, plan: packPlan{clean: &spec, base: r.SHA256, loader: strings.TrimSpace(sources[w.source] + " " + spec.LoaderVersion), installer: spec.InstallerVersion}}
}

func (m liveModel) checkInstallProfile(s instances.Server) error {
	if m.fleet.Budget.CPU > 0 && s.CPU > m.fleet.Budget.CPU {
		return errors.New("CPU acima do orçamento da sessão")
	}
	if s.Limit > m.fleet.Budget.Memory {
		return errors.New("limite acima do orçamento da sessão")
	}
	for _, other := range m.fleet.Servers {
		for _, port := range []int{other.Game, other.RCON, other.Query, other.Voice} {
			if port == s.Game {
				return fmt.Errorf("porta reservada por %s", other.ID)
			}
		}
	}
	if s.Game == s.RCON || s.Game == s.Voice {
		return errors.New("porta reservada para RCON ou voz")
	}
	busy, err := gameadmin.Listening(os.DirFS("/proc"), s.Game)
	if err != nil {
		return err
	}
	if busy {
		return fmt.Errorf("porta TCP %d ocupada", s.Game)
	}
	return nil
}

func (w *packScreen) adjust(k string) {
	switch k {
	case "up", "down":
		w.field = 1 - w.field
	case "right", "left":
		d := 1
		if k == "left" {
			d = -1
		}
		if w.field == 0 {
			w.spec.Game = max(1024, min(65535, w.spec.Game+d))
			w.spec.Query = w.spec.Game
		} else {
			reserve := w.spec.Limit - w.spec.Heap
			w.spec.Heap = max(512, min(1048576, w.spec.Heap+d*256))
			w.spec.Limit = w.spec.Heap + reserve
		}
	case "enter", "f3":
		w.step = "file"
	}
}

func (m liveModel) sourceLines() []string {
	w := m.pack
	if w.step == "advanced" {
		lines := []string{"AVANÇADO  /  " + w.spec.ID, "↑ ↓ selecionar   ← → ajustar", fmt.Sprintf("  Porta de jogo e consulta   %d", w.spec.Game), fmt.Sprintf("  Heap Java                 %d MiB", w.spec.Heap), fmt.Sprintf("Limite %d MiB | orçamento %d MiB", w.spec.Limit, m.fleet.Budget.Memory), fmt.Sprintf("RCON %d | Voz %d", w.spec.RCON, w.spec.Voice), "Enter volta à origem | Esc cancela"}
		lines[w.field+2] = ">" + lines[w.field+2][1:]
		return lines
	}
	label := "Arquivo .mrpack ou modrinth:slug@versão"
	if w.source != 0 {
		label = "Versão do Minecraft, por exemplo 1.21.1"
	}
	input := []rune(w.input)
	lines := []string{"NOVA INSTÂNCIA  /  " + w.spec.ID, "← " + sources[w.source] + " →   |   F3 avançado", label, "> " + string(input[max(0, len(input)-(m.width-5)/2):]), fmt.Sprintf("127.0.0.1:%d | heap %d | RAM %d MiB | CPU %d%%", w.spec.Game, w.spec.Heap, w.spec.Limit, w.spec.CPU)}
	if w.source == 0 {
		lines = append(lines, "F4 mods opcionais do servidor  "+map[bool]string{true: "sim", false: "não"}[w.optional])
	}
	return append(lines, m.msg, "Enter revisa | Esc cancela")
}

func (m liveModel) saveDraft() error {
	w := m.pack
	input := w.input
	if w.source == 0 && !strings.HasPrefix(input, "modrinth:") {
		path, err := filepath.Abs(input)
		if err != nil {
			return err
		}
		input = path
	}
	return m.state.java.Store.SaveDraft(w.spec.ID, instances.SetupDraft{Source: sources[w.source], Input: input, Optional: w.optional && w.source == 0, Game: w.spec.Game, Heap: w.spec.Heap, Limit: w.spec.Limit, CPU: w.spec.CPU})
}

func (m *liveModel) restoreDraft() {
	w := &m.pack
	d, err := m.state.java.Store.ReadDraft(w.spec.ID)
	if err != nil {
		m.msg = "Rascunho ilegível. Revise os campos."
		return
	}
	if d == nil {
		return
	}
	for i, label := range sources {
		if d.Source != label {
			continue
		}
		s := w.spec
		s.Game, s.Query, s.Heap, s.Limit = d.Game, d.Game, d.Heap, d.Limit
		if d.CPU != 0 {
			s.CPU = d.CPU
		}
		if len(d.Input) > 4096 || printable(d.Input) != d.Input || (instances.Fleet{Servers: []instances.Server{s}}).Validate() != nil {
			break
		}
		// A draft can outlive a change of machine or cgroup. Keep its
		// origin but never restore a profile that cannot fit this session.
		m.msg = "Instalação interrompida. Confira os dados e revise de novo."
		budget := m.fleet.Budget
		if budget.Memory >= 1024 && s.Limit > budget.Memory {
			s.Limit = budget.Memory
			s.Heap = min(s.Heap, s.Limit-max(512, s.Limit/4))
		}
		if budget.CPU > 0 {
			s.CPU = min(s.CPU, budget.CPU)
		}
		if s.Limit != d.Limit || d.CPU > 0 && s.CPU != d.CPU {
			m.msg = "Rascunho ajustado à sessão. Revise RAM e CPU."
		}
		w.spec, w.input, w.optional, w.source = s, d.Input, d.Optional, i
		return
	}
	m.msg = "Rascunho inválido. Revise os campos."
}
