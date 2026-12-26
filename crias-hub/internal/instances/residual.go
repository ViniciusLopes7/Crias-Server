package instances

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
)

// Only MkdirTemp work directories qualify. A generation absent from the
// registry could still contain a recoverable world and is never disposable.
var scratchName = regexp.MustCompile(`^[.]copy-[0-9]{1,10}$`)

type ResidualPlan struct {
	Instance     string
	Paths        []string
	Confirmation string
	Removed      int
}

func (s *Store) Residuals(ctx context.Context, id, confirm string) (ResidualPlan, error) {
	plan := ResidualPlan{Instance: id, Paths: []string{}}
	e := s.Entries[id]
	if e == nil || !idPattern.MatchString(id) {
		return plan, errors.New("instância inválida")
	}
	base, err := canonical(filepath.Join(s.root, id))
	if err != nil {
		return plan, err
	}
	mounts, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return plan, err
	}
	if err = checkMounts(base, string(mounts)); err != nil {
		return plan, err
	}
	protected := map[string]bool{e.Current: true, e.Rollback: true}
	for _, name := range e.History {
		protected[name] = true
	}
	for name := range e.Backups {
		protected[name] = true
	}
	h := sha256.New()
	fmt.Fprintf(h, "%q %s\n", base, e.Current)
	for _, group := range []string{"data", "backups"} {
		dir := filepath.Join(base, group)
		info, err := os.Lstat(dir)
		if os.IsNotExist(err) && group == "backups" {
			continue
		}
		if err != nil {
			return plan, err
		}
		if !info.IsDir() {
			return plan, errors.New("diretório de cópias inválido")
		}
		list, err := os.ReadDir(dir)
		if err != nil {
			return plan, err
		}
		for _, item := range list {
			name := item.Name()
			if !scratchName.MatchString(name) || protected[name] {
				continue
			}
			st, err := item.Info()
			if err != nil {
				return plan, err
			}
			if !st.IsDir() || st.Mode().Perm() != 0700 || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
				return plan, fmt.Errorf("temporário inseguro %q", name)
			}
			rel := filepath.Join(group, name)
			digest, err := treeContext(ctx, filepath.Join(base, rel), "")
			if err != nil {
				return plan, err
			}
			stat := st.Sys().(*syscall.Stat_t)
			fmt.Fprintf(h, "%s %d %d %v %s\n", rel, stat.Dev, stat.Ino, stat.Ctim, digest)
			plan.Paths = append(plan.Paths, rel)
		}
	}
	if len(plan.Paths) > 0 {
		plan.Confirmation = fmt.Sprintf("%x", h.Sum(nil))
	}
	if confirm == "" {
		return plan, nil
	}
	if confirm != plan.Confirmation {
		return plan, errors.New("prévia de limpeza desatualizada")
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return plan, err
	}
	defer root.Close()
	for _, rel := range plan.Paths {
		if err = ctx.Err(); err != nil {
			return plan, err
		}
		if err = root.RemoveAll(rel); err != nil {
			return plan, err
		}
		plan.Removed++
	}
	plan.Confirmation = ""
	return plan, nil
}
