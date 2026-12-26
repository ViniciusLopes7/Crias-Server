package provision

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

const syncFile = ".fleet-sync.json"

type Report struct {
	Unsafe    []string
	checked   []instances.Server
	Profiles  []string
	Changes   []string
	Missing   []string
	Update    []string
	Conflicts []string
	Resume    bool
	Token     string
}

func (r Report) Changed() bool { return r.Resume || len(r.Missing)+len(r.Update)+len(r.Profiles) > 0 }

func withoutJournal(root, name string) error {
	_, err := os.Lstat(filepath.Join(root, name))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("retome a operação pendente (%s)", name)
}

// Sync reviews generated files against the last committed catalog. Only an
// identical review token allows writes. No game data is part of the write set.
func Sync(root string, servers []instances.Server, budget instances.Budget, confirm string) (Report, error) {
	var r Report
	if !filepath.IsAbs(root) {
		return r, errors.New("destino deve ser absoluto")
	}
	if err := safefs.SafeDir(root, false); err != nil {
		return r, err
	}
	lock, err := os.Open(root)
	if err != nil {
		return r, err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return r, err
	}
	if err = withoutJournal(root, pendingFile); err != nil {
		return r, err
	}
	catalog := filepath.Join(root, catalogFile)
	raw, err := safefs.Local(catalog, 1<<20)
	if err != nil {
		return r, err
	}
	var old []instances.Server
	if err = json.Unmarshal(raw, &old); err != nil {
		return r, err
	}
	// Reconstruct the previous layout even if the current budget has shrunk.
	baseline := instances.Budget{Memory: 1 << 30, CPU: 1 << 30, FreeDisk: 1024}
	before, err := instances.ProvisionFiles(old, baseline)
	if err != nil {
		return r, err
	}
	next := slices.Clone(servers)
	journal := filepath.Join(root, syncFile)
	pending, err := safefs.Local(journal, 1<<20)
	if err != nil && !os.IsNotExist(err) {
		return r, err
	}
	r.Resume = err == nil
	audit := servers == nil
	if audit {
		next = slices.Clone(old)
		budget = baseline
		if r.Resume {
			if err = json.Unmarshal(pending, &next); err != nil {
				return r, err
			}
		}
		if confirm != "" {
			return r, errors.New("auditoria somente leitura")
		}
	}
	after, err := instances.ProvisionFiles(next, budget)
	if err != nil {
		return r, err
	}
	if len(old) != len(next) {
		return r, errors.New("use o mesmo conjunto de IDs já provisionados")
	}
	for _, list := range [][]instances.Server{old, next} {
		slices.SortFunc(list, func(a, b instances.Server) int { return strings.Compare(a.ID, b.ID) })
	}
	for i, s := range old {
		if s.ID != next[i].ID || s.World != next[i].World {
			return r, errors.New("sincronização não troca IDs nem mundos")
		}
		if s != next[i] {
			r.Profiles = append(r.Profiles, s.ID)
			target := next[i]
			for _, field := range []struct {
				name     string
				from, to any
			}{
				{"Loader", s.UnitLoader, target.UnitLoader}, {"Java", s.JavaLabel(), target.JavaLabel()}, {"Nome", s.Name, target.Name}, {"Jogo", s.Game, target.Game}, {"RCON", s.RCON, target.RCON}, {"Query", s.Query, target.Query}, {"Voz", s.Voice, target.Voice}, {"Heap MiB", s.Heap, target.Heap}, {"RAM MiB", s.Limit, target.Limit}, {"CPU %", s.CPU, target.CPU},
			} {
				if field.from != field.to {
					r.Changes = append(r.Changes, fmt.Sprintf("%s %s %v -> %v", s.ID, field.name, field.from, field.to))
				}
			}
		}
	}
	desired, err := json.Marshal(next)
	if err != nil {
		return r, err
	}
	if r.Resume && !bytes.Equal(pending, desired) {
		return r, errors.New("retome o perfil pendente antes de alterar")
	}
	names := slices.Sorted(maps.Keys(after))
	r.checked = next
	r.Unsafe, err = permissions(root, next, names, r.Resume)
	if err != nil {
		return r, err
	}
	if len(r.Unsafe) > 0 {
		if confirm != "" {
			return r, errors.New("permissões inseguras, sincronização bloqueada")
		}
		return r, nil
	}
	for _, name := range names {
		if err = fleetParent(root, name); err != nil {
			return r, err
		}
		data, e := safefs.Local(filepath.Join(root, name), 1<<20)
		switch {
		case os.IsNotExist(e):
			r.Missing = append(r.Missing, name)
		case e != nil:
			return r, fmt.Errorf("%s: %w", name, e)
		case string(data) == after[name]:
		case string(data) == before[name]:
			r.Update = append(r.Update, name)
		default:
			r.Conflicts = append(r.Conflicts, name)
		}
	}
	if len(r.Conflicts) > 0 {
		if confirm != "" {
			return r, errors.New("edição manual detectada, sincronização bloqueada")
		}
		return r, nil
	}
	if !r.Changed() {
		if confirm != "" {
			return r, errors.New("estado mudou, revise novamente")
		}
		return r, nil
	}
	digest := sha256.New()
	for _, v := range []any{root, raw, desired, r} {
		if err = json.NewEncoder(digest).Encode(v); err != nil {
			return r, err
		}
	}
	r.Token = fmt.Sprintf("%x", digest.Sum(nil))
	if confirm == "" {
		return r, nil
	}
	if confirm != r.Token {
		return r, errors.New("estado mudou, revise novamente")
	}
	if !r.Resume {
		if err = publishFile(journal, desired); err != nil {
			return r, err
		}
	}
	for _, name := range r.Missing {
		path := filepath.Join(root, name)
		if err = safefs.SafeDir(filepath.Dir(path), true); err != nil {
			return r, err
		}
		if err = publishFile(path, []byte(after[name])); err != nil {
			return r, err
		}
	}
	for _, name := range r.Update {
		path := filepath.Join(root, name)
		if err = fleetParent(root, name); err != nil {
			return r, err
		}
		now, e := safefs.Local(path, 1<<20)
		if e != nil || string(now) != before[name] {
			return r, fmt.Errorf("arquivo mudou: %s", name)
		}
		if err = writeFile(path, []byte(after[name]), true); err != nil {
			return r, err
		}
	}
	if err = os.Rename(journal, catalog); err != nil {
		return r, err
	}
	return r, safefs.SyncDir(root)
}
