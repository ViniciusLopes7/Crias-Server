package instances

import (
	"errors"
	"maps"
)

// Configure changes only catalog settings. Physical paths, ports and world
// must stay consistent with every existing backup.
func (s *Store) Configure(before, after Server) error {
	e := s.Entries[before.ID]
	if e == nil || e.Server != before {
		return errors.New("perfil mudou, revise novamente")
	}
	allowed := before
	allowed.JavaMajor, allowed.JavaLayout = after.JavaMajor, after.JavaLayout
	allowed.Name, allowed.Heap, allowed.Limit, allowed.CPU = after.Name, after.Heap, after.Limit, after.CPU
	if after != allowed {
		return errors.New("campo fixo da instância")
	}
	next := *e
	next.Server = after
	candidate := *s
	candidate.Entries = maps.Clone(s.Entries)
	candidate.Entries[before.ID] = &next
	if err := candidate.Fleet(0).Validate(); err != nil {
		return err
	}
	if err := candidate.commit(); err != nil {
		return err
	}
	s.Entries = candidate.Entries
	return nil
}
