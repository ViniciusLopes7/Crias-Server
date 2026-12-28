// Package instances plans Minecraft transitions without accessing the host.
package instances

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type Mode uint8

const (
	Exclusive Mode = iota
	Parallel
)

type Server struct {
	Bind                     string `json:"bind,omitempty"`
	UnitLoader               string `json:"unitLoader,omitempty"`
	ID, Name, World          string
	Game, RCON, Query, Voice int
	Heap, Limit, CPU         int    // MiB, MiB and percentage of one core
	JavaMajor                int    `json:"JavaMajor,omitempty"`
	JavaLayout               string `json:"JavaLayout,omitempty"`
}

func (s Server) Root() string   { return "/srv/crias/minecraft/" + s.ID }
func (s Server) Backup() string { return "/var/backups/crias/minecraft/" + s.ID }
func (s Server) Unit() string   { return "minecraft@" + s.ID + ".service" }
func (s Server) User() string   { return "mc-" + s.ID }

type Budget struct{ Memory, CPU, FreeDisk int } // available after host reservation, MiB, %, MiB
type Fleet struct {
	Servers []Server
	Running map[string]bool
	Budget  Budget
	Mode    Mode
}
type Plan struct{ Stop, Start string }

var idPattern = regexp.MustCompile("^[a-z][a-z0-9-]{0,23}$")
var label = regexp.MustCompile("^[a-zA-Z0-9 _.-]{1,32}$")

func (f Fleet) Validate() error {
	if len(f.Servers) == 0 || len(f.Servers) > 64 || f.Mode > Parallel {
		return errors.New("registro inválido")
	}
	seen := map[string]bool{}
	for _, s := range f.Servers {
		if networkKind(s.IP()) == "" {
			return errors.New("endereço de jogo inválido")
		}
		if !idPattern.MatchString(s.ID) || seen[s.ID] || !label.MatchString(s.Name) || strings.TrimSpace(s.Name) == "" || !idPattern.MatchString(s.World) {
			return errors.New("identidade inválida ou repetida")
		}
		seen[s.ID] = true
		if _, err := s.unitLaunch(); err != nil {
			return err
		}
		if _, err := s.JavaPath(); err != nil {
			return err
		}
		if s.Heap < 512 || s.Heap > 1048576 || s.Limit < s.Heap+512 || s.Limit > 2097152 || s.CPU < 1 || s.CPU > 65536 {
			return errors.New("limites inválidos")
		}
		for _, p := range []int{s.Game, s.Query, s.RCON, s.Voice} {
			if p < 1024 || p > 65535 {
				return errors.New("porta inválida")
			}
		}
		if s.Game == s.RCON || s.Query == s.Voice {
			return errors.New("portas internas em conflito")
		}
	}
	for id := range f.Running {
		if !seen[id] {
			return errors.New("instância ativa desconhecida")
		}
	}
	return nil
}
func (f Fleet) Switch(id string) (Plan, error) {
	var plan Plan
	if err := f.Validate(); err != nil {
		return Plan{}, err
	}
	var target *Server
	active := 0
	for _, s := range f.Servers {
		if s.ID == id {
			target = &s
		}
		if f.Running[s.ID] {
			active++
			if f.Mode == Exclusive {
				plan.Stop = s.ID
			}
		}
	}
	if target == nil {
		return Plan{}, errors.New("destino desconhecido")
	}
	if f.Mode == Exclusive && active > 1 {
		return Plan{}, errors.New("pare as instâncias excedentes")
	}
	if f.Running[id] {
		return Plan{}, nil
	}
	if f.Budget.FreeDisk < 1024 {
		return Plan{}, errors.New("disco insuficiente")
	}
	ports := map[string]string{}
	mem, cpu := 0, 0
	for _, s := range f.Servers {
		if s.ID != id && (f.Mode == Exclusive || !f.Running[s.ID]) {
			continue
		}
		mem += s.Limit
		cpu += s.CPU
		for i, p := range []int{s.Game, s.RCON, s.Query, s.Voice} {
			proto := "TCP"
			if i >= 2 {
				proto = "UDP"
			}
			key := fmt.Sprintf("%s/%d", proto, p)
			if owner := ports[key]; owner != "" {
				return Plan{}, fmt.Errorf("%s em conflito com %s", key, owner)
			}
			ports[key] = s.ID
		}
	}
	if mem > f.Budget.Memory || cpu > f.Budget.CPU {
		return Plan{}, errors.New("orçamento de RAM ou CPU excedido")
	}
	plan.Start = id
	return plan, nil
}

// ValidID checks the same identifier syntax used by fleet validation.
func ValidID(id string) bool { return idPattern.MatchString(id) }
