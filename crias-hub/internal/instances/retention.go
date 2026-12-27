package instances

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type Retention struct {
	DuplicatesOnly bool         `json:"duplicatesOnly,omitempty"`
	ID             string       `json:"id"`
	KeepBackups    int          `json:"keepBackups"`
	KeepHistory    int          `json:"keepHistory"`
	Legacy         int          `json:"protectedLegacyBackups"`
	Rollback       string       `json:"protectedRollback,omitempty"`
	Remove         []StoredCopy `json:"remove"`
	Bytes          int64        `json:"logicalBytes"`
	Confirmation   string       `json:"confirmation,omitempty"`
}

func location(c StoredCopy) string {
	base := "backups"
	if c.Kind == "history" || c.Kind == "current" {
		base = "data"
	}
	return filepath.Join(base, c.Token)
}

// Prune is read-only without a confirmation. Only the registration sequence
// is authoritative. Legacy backups lack that sequence and are always retained.
func (s *Store) Prune(ctx context.Context, id string, backups, history int, confirm string) (Retention, error) {
	return s.retain(ctx, id, backups, history, confirm, false)
}

// Compact only removes older generations identical to a verified backup.
// The current and most recent previous generations are always kept.
func (s *Store) Compact(ctx context.Context, id, confirm string) (Retention, error) {
	e := s.Entries[id]
	if e == nil {
		return Retention{}, errors.New("instância ausente")
	}
	return s.retain(ctx, id, max(1, len(e.Backups)), 1, confirm, true)
}

func (s *Store) retain(ctx context.Context, id string, backups, history int, confirm string, duplicates bool) (Retention, error) {
	var zero Retention
	if backups < 1 || history < 1 {
		return zero, errors.New("mantenha pelo menos um backup e uma geração anterior")
	}
	if !idPattern.MatchString(id) || s.Entries[id] == nil {
		return zero, errors.New("instância inválida")
	}
	mounts, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return zero, err
	}
	if err = checkMounts(filepath.Join(s.root, id), string(mounts)); err != nil {
		return zero, err
	}
	inv, err := s.Inventory(ctx, id)
	if err != nil {
		return zero, err
	}
	e := s.Entries[id]
	if e.Rollback != "" && e.Backups[e.Rollback] == "" {
		return zero, errors.New("backup de retorno ausente")
	}
	seen := map[string]bool{}
	drop := map[string]bool{}
	for i, k := range e.BackupOrder {
		if seen[k] || e.Backups[k] == "" {
			return zero, errors.New("ordem de backups inválida")
		}
		seen[k] = true
		if i < len(e.BackupOrder)-backups && k != e.Rollback {
			drop[k] = true
		}
	}
	cut := max(0, len(e.History)-history)
	for _, k := range e.History[:cut] {
		drop[k] = true
	}
	backupHashes := map[string]bool{}
	if duplicates {
		for _, digest := range e.Backups {
			backupHashes[digest] = true
		}
	}
	plan := Retention{DuplicatesOnly: duplicates, ID: id, KeepBackups: backups, KeepHistory: history, Legacy: len(e.Backups) - len(seen), Rollback: e.Rollback, Remove: []StoredCopy{}}
	h := sha256.New()
	fmt.Fprintf(h, "%q\n", s.root)
	enc := json.NewEncoder(h)
	if err = enc.Encode(e); err != nil {
		return zero, err
	}
	for _, c := range inv.Copies {
		if ctx.Err() != nil {
			return zero, ctx.Err()
		}
		if c.Kind == "current" || c.Kind == "history" && !drop[c.Token] {
			continue
		}
		digest, err := treeContext(ctx, filepath.Join(s.root, id, location(c)), "")
		if err != nil {
			return zero, err
		}
		if c.Kind != "history" && digest != e.Backups[c.Token] {
			return zero, fmt.Errorf("backup corrompido %s", c.Token)
		}
		fmt.Fprintln(h, c.Token, digest)
		if duplicates && c.Kind == "history" && !backupHashes[digest] {
			delete(drop, c.Token)
		}
		if drop[c.Token] {
			plan.Remove = append(plan.Remove, c)
			plan.Bytes += c.Bytes
		}
	}
	if err = enc.Encode(plan); err != nil {
		return zero, err
	}
	if len(plan.Remove) > 0 {
		plan.Confirmation = fmt.Sprintf("%x", h.Sum(nil))
	}
	if confirm == "" {
		return plan, nil
	}
	if confirm != plan.Confirmation {
		return zero, errors.New("confirmação inválida ou prévia desatualizada")
	}
	next := *e
	next.History = slices.DeleteFunc(slices.Clone(e.History), func(k string) bool { return drop[k] })
	next.Backups = maps.Clone(e.Backups)
	next.BackupPacks = maps.Clone(e.BackupPacks)
	next.BackupOrder = nil
	for _, k := range e.BackupOrder {
		if drop[k] {
			delete(next.Backups, k)
			delete(next.BackupPacks, k)
		} else {
			next.BackupOrder = append(next.BackupOrder, k)
		}
	}
	candidate := *s
	candidate.Entries = maps.Clone(s.Entries)
	candidate.Entries[id] = &next
	if err = ctx.Err(); err != nil {
		return zero, err
	}
	// Commit first so an interruption can only leave unreferenced copies.
	root, err := os.OpenRoot(filepath.Join(s.root, id))
	if err != nil {
		return zero, err
	}
	defer root.Close()
	if err = candidate.commit(); err != nil {
		return zero, err
	}
	s.Entries = candidate.Entries
	var failed error
	for _, c := range plan.Remove {
		p := filepath.Join(s.root, id, location(c))
		if err = root.RemoveAll(location(c)); err != nil {
			failed = errors.Join(failed, fmt.Errorf("registro atualizado, remanescente %s: %w", p, err))
		}
	}
	return plan, failed
}

// A bind mount can point outside the catalog even when there are no symlinks.
func checkMounts(root, info string) error {
	decode := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, "\\")
	for _, line := range strings.Split(strings.TrimSuffix(info, "\n"), "\n") {
		fields := strings.SplitN(line, " ", 6)
		if len(fields) != 6 {
			return errors.New("tabela de montagens inválida")
		}
		p := decode.Replace(fields[4])
		if p == root || strings.HasPrefix(p, root+"/") {
			return errors.New("montagem dentro da instância, limpeza bloqueada")
		}
	}
	return nil
}
