package instances

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type VaultPlan struct {
	ID           string    `json:"id"`
	Kept         []Archive `json:"kept"`
	Remove       []Archive `json:"remove"`
	Bytes        int64     `json:"bytes"`
	Confirmation string    `json:"confirmation,omitempty"`
}

func PruneVault(ctx context.Context, vault, id string, keep int, confirm string) (VaultPlan, error) {
	var zero VaultPlan
	if keep < 1 || !idPattern.MatchString(id) {
		return zero, errors.New("confira ID e quantidade mínima de 1")
	}
	lock, err := lockVault(vault)
	if err != nil {
		return zero, err
	}
	defer lock.Close()
	entries, err := lock.ReadDir(-1)
	if err != nil {
		return zero, err
	}
	all := []Archive{}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, id+"-") || !strings.HasSuffix(name, archiveSuffix) {
			continue
		}
		sum := strings.TrimSuffix(strings.TrimPrefix(name, id+"-"), archiveSuffix)
		if len(sum) != 64 {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return zero, err
		}
		m, err := VerifyArchive(ctx, filepath.Join(lock.Name(), name), sum)
		if err != nil {
			return zero, fmt.Errorf("%s: %w", name, err)
		}
		if m.Server.ID != id || m.Exported.IsZero() {
			return zero, errors.New("identidade ou data inválida")
		}
		all = append(all, Archive{name, sum, info.Size(), m.Exported})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Exported.Equal(all[j].Exported) {
			return all[i].Name < all[j].Name
		}
		return all[i].Exported.After(all[j].Exported)
	})
	cut := min(keep, len(all))
	p := VaultPlan{ID: id, Kept: all[:cut], Remove: all[cut:]}
	for _, item := range p.Remove {
		p.Bytes += item.Bytes
	}
	if len(p.Remove) > 0 {
		b, err := json.Marshal(p)
		if err != nil {
			return zero, err
		}
		p.Confirmation = fmt.Sprintf("%x", sha256.Sum256(append([]byte(lock.Name()+"\x00"), b...)))
	}
	if confirm == "" {
		return p, nil
	}
	if confirm != p.Confirmation {
		return zero, errors.New("prévia inválida ou desatualizada")
	}
	for _, item := range p.Remove {
		if ctx.Err() != nil {
			return zero, ctx.Err()
		}
		if err = os.Remove(filepath.Join(lock.Name(), item.Name)); err != nil {
			return zero, err
		}
	}
	return p, lock.Sync()
}
