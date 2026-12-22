package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/provision"
)

type syncReview struct {
	rows                            []string
	token                           string
	index                           int
	blocked, resume, doctor, unsafe bool
}

func (m liveModel) reviewSync(doctor bool) (syncReview, error) {
	store := m.state.java.Store
	if doctor {
		d, e := provision.Doctor(store.ProvisionRoot(), 0)
		if os.IsNotExist(e) {
			return syncReview{}, errors.New("Primeiro provisione as instâncias com n.")
		}
		if e != nil {
			return syncReview{}, e
		}
		v := syncReview{doctor: true}
		for _, s := range d.Errors {
			v.rows = append(v.rows, "Erro "+s)
		}
		for _, s := range d.Unsafe {
			v.rows = append(v.rows, "Permissão "+s)
		}
		for _, s := range d.Conflicts {
			v.rows = append(v.rows, "Manual "+s)
		}
		for _, s := range d.Missing {
			v.rows = append(v.rows, "Ausente "+s)
		}
		for _, runtime := range d.Runtimes {
			if runtime.Detected > 0 {
				v.rows = append(v.rows, fmt.Sprintf("%s Java %d %s", runtime.Instance, runtime.Detected, runtime.Path))
			}
		}
		for _, s := range d.Warnings {
			v.rows = append(v.rows, "Aviso "+s)
		}
		for _, p := range d.Ports {
			v.rows = append(v.rows, fmt.Sprintf("%s %s %s/%d %s", p.Instance, p.Role, p.Protocol, p.Number, p.Status))
		}
		return v, nil
	}
	if err := store.CheckUnitProfiles(); err != nil {
		return syncReview{}, err
	}
	f := store.Fleet(m.fleet.Budget.Memory)
	r, err := provision.Sync(store.ProvisionRoot(), f.Servers, f.Budget, "")
	if os.IsNotExist(err) {
		return syncReview{}, errors.New("Primeiro provisione as instâncias com n.")
	}
	if err != nil {
		return syncReview{}, err
	}
	v := syncReview{unsafe: len(r.Unsafe) > 0, token: r.Token, blocked: len(r.Conflicts) > 0, resume: r.Resume}
	add := func(label string, names []string) {
		for _, name := range names {
			v.rows = append(v.rows, label+" "+name)
		}
	}
	add("Permissão", r.Unsafe)
	add("Manual", r.Conflicts)
	v.rows = append(v.rows, r.Changes...)
	add("Recriar", r.Missing)
	add("Atualizar", r.Update)
	if len(v.rows) == 0 {
		if r.Resume {
			v.rows = []string{"Finalizar registro pendente"}
		} else {
			v.rows = []string{"Arquivos conferidos. Nenhuma diferença."}
		}
	}
	return v, nil
}

func (m liveModel) syncProfiles() (string, error) {
	if len(m.fleet.Running) > 0 || m.reconcile.token == "" {
		return "", errors.New("revise com os servidores parados")
	}
	store := m.state.java.Store
	if err := store.CheckUnitProfiles(); err != nil {
		return "", err
	}
	f := store.Fleet(m.fleet.Budget.Memory)
	_, err := provision.Sync(store.ProvisionRoot(), f.Servers, f.Budget, m.reconcile.token)
	return "Perfis e arquivos sincronizados em provision/", err
}

func (m liveModel) syncLines() []string {
	v := m.reconcile
	lines := []string{"REVISÃO  /  provision/", "Somente arquivos gerados. Mundos e backups preservados.", ""}
	if v.doctor {
		lines[0] = "DIAGNÓSTICO  /  provision/"
		lines[1] = "Portas locais IPv4 no momento da consulta."
	}
	start := max(0, v.index-4)
	for i := start; i < min(start+5, len(v.rows)); i++ {
		mark := "  "
		if i == v.index {
			mark = "> "
		}
		lines = append(lines, mark+v.rows[i])
	}
	lines = append(lines, fmt.Sprintf("↑ ↓ revisar %d/%d", v.index+1, len(v.rows)))
	// Paths are generated from validated ASCII identifiers.
	detail := strings.TrimSpace(v.rows[v.index])
	if len(detail) >= m.width-2 {
		for len(detail) > 0 {
			n := min(len(detail), m.width-2)
			lines = append(lines, detail[:n])
			detail = detail[n:]
		}
	}
	switch {
	case m.busy:
		lines = append(lines, "Sincronizando...")
	case v.unsafe:
		lines = append(lines, "Bloqueado por permissões. Esc para voltar.")
	case v.blocked:
		lines = append(lines, "Bloqueado por edição manual. Esc para voltar.")
	case v.token == "":
		lines = append(lines, "Esc para voltar.")
	case v.resume:
		lines = append(lines, "Enter retoma a sincronização | Esc cancela")
	default:
		lines = append(lines, "Enter aplica todas as mudanças | Esc cancela")
	}
	return lines
}
