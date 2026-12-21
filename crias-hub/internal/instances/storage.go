package instances

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

type StoredCopy struct {
	Kind  string `json:"kind"`
	Token string `json:"token"`
	Bytes int64  `json:"bytes"`
}
type Inventory struct {
	ID           string       `json:"id"`
	Copies       []StoredCopy `json:"copies"`
	CurrentBytes int64        `json:"currentBytes"`
	HistoryBytes int64        `json:"historyBytes"`
	BackupBytes  int64        `json:"backupBytes"`
}

// Inventory counts logical sizes on demand. Never follow links or scan
// unregistered directories. Tokens are random, so sort by token, not age.
func (s *Store) Inventory(ctx context.Context, id string) (Inventory, error) {
	e := s.Entries[id]
	if e == nil {
		return Inventory{}, errors.New("instância ausente")
	}
	out := Inventory{ID: id}
	seen := map[string]bool{}
	add := func(kind, base, key string, total *int64) error {
		if !tokenRE.MatchString(key) || seen[key] {
			return errors.New("geração ou backup inválido")
		}
		seen[key] = true
		root, err := canonical(filepath.Join(s.root, id, base, key))
		if err != nil {
			return err
		}
		var size int64
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if d.IsDir() {
				return nil
			}
			if path == root || d.Type()&os.ModeSymlink != 0 {
				return errors.New("pasta inválida ou link")
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return errors.New("arquivo especial na cópia")
			}
			size += info.Size()
			return nil
		})
		if err != nil {
			return err
		}
		*total += size
		out.Copies = append(out.Copies, StoredCopy{kind, key, size})
		return nil
	}
	if err := add("current", "data", e.Current, &out.CurrentBytes); err != nil {
		return Inventory{}, err
	}
	for _, k := range e.History {
		if err := add("history", "data", k, &out.HistoryBytes); err != nil {
			return Inventory{}, err
		}
	}
	keys := make([]string, 0, len(e.Backups))
	for k := range e.Backups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		kind := "backup"
		if k == e.Rollback {
			kind = "rollback"
		}
		if err := add(kind, "backups", k, &out.BackupBytes); err != nil {
			return Inventory{}, err
		}
	}
	return out, nil
}
