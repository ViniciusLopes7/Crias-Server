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
	"golang.org/x/sys/unix"
)

const catalogFile = ".fleet.json"
const pendingFile = ".fleet-pending.json"

// Publish a complete file without truncating a destination on interruption.
func publishFile(path string, data []byte) error {
	return writeFile(path, data, false)
}
func writeFile(path string, data []byte, replace bool) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".fleet-write-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	flags := uint(unix.RENAME_NOREPLACE)
	if replace {
		flags = 0
	}
	if err = unix.Renameat2(unix.AT_FDCWD, tmp.Name(), unix.AT_FDCWD, path, flags); err != nil {
		return err
	}
	return safefs.SyncDir(dir)
}

// Check every existing ancestor, including when a lower component is absent.
func fleetParent(root, name string) error {
	dir := root
	for _, part := range strings.Split(filepath.Dir(name), "/") {
		dir = filepath.Join(dir, part)
		if _, err := os.Lstat(dir); os.IsNotExist(err) {
			return nil
		}
		if err := safefs.SafeDir(dir, false); err != nil {
			return err
		}
	}
	return nil
}

type Summary struct {
	Added, Preserved int
	Resume           bool
	plan, catalog    [32]byte
	added            string
}

func (s Summary) IsNew(id string) bool { return strings.Contains(s.added, ","+id+",") }

func summarize(desired, current []byte, added []instances.Server, kept int, resume bool) Summary {
	var ids strings.Builder
	ids.WriteString(",")
	for _, s := range added {
		ids.WriteString(s.ID + ",")
	}
	return Summary{Added: len(added), Preserved: kept, Resume: resume, plan: sha256.Sum256(desired), catalog: sha256.Sum256(current), added: ids.String()}
}

// Review performs the same checks as Apply without creating the destination.
func Review(root string, servers []instances.Server, budget instances.Budget) (Summary, error) {
	var result Summary
	err := run(root, servers, budget, &result, true, nil)
	return result, err
}

// Apply checks both reviewed manifests under the directory lock before writing.
func Apply(root string, servers []instances.Server, budget instances.Budget, expected *Summary) (Summary, error) {
	var result Summary
	err := run(root, servers, budget, &result, false, expected)
	return result, err
}

func run(root string, servers []instances.Server, budget instances.Budget, result *Summary, preview bool, expected *Summary) error {
	if !filepath.IsAbs(root) {
		return errors.New("destino deve ser absoluto")
	}
	servers = slices.Clone(servers)
	allFiles, err := instances.ProvisionFiles(servers, budget)
	if err != nil {
		return err
	}
	slices.SortFunc(servers, func(a, b instances.Server) int { return strings.Compare(a.ID, b.ID) })
	desired, err := json.Marshal(servers)
	if err != nil {
		return err
	}
	if expected != nil && expected.plan != sha256.Sum256(desired) {
		return errors.New("registro mudou, revise novamente")
	}
	if preview {
		if _, e := os.Lstat(root); os.IsNotExist(e) {
			*result = summarize(desired, nil, servers, 0, false)
			return nil
		}
	}
	if err := safefs.SafeDir(root, !preview); err != nil {
		return err
	}
	lock, err := os.Open(root)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	if err = withoutJournal(root, syncFile); err != nil {
		return err
	}
	names := slices.Sorted(maps.Keys(allFiles))
	issues, err := permissions(root, servers, append(names, pendingFile), false)
	if err != nil {
		return err
	}
	if len(issues) > 0 {
		return fmt.Errorf("permissões inseguras em %s", issues[0])
	}
	catalog := filepath.Join(root, catalogFile)
	pending := filepath.Join(root, pendingFile)
	next, err := safefs.Local(pending, 1<<20)
	resume := err == nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if resume && !bytes.Equal(next, desired) {
		return errors.New("retome o plano pendente antes de alterar instâncias")
	}
	current, err := safefs.Local(catalog, 1<<20)
	var previous []instances.Server
	if err == nil {
		if err = json.Unmarshal(current, &previous); err != nil {
			return err
		}
		if err = (instances.Fleet{Servers: previous}).Validate(); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	} else if !resume {
		entries, e := os.ReadDir(root)
		if e != nil {
			return e
		}
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), ".fleet-write-") || !entry.Type().IsRegular() {
				return errors.New("raiz não gerenciada deve estar vazia")
			}
		}
	}
	for _, s := range previous {
		if !slices.Contains(servers, s) {
			return fmt.Errorf("o plano deve manter a instância %s sem alterações", s.ID)
		}
	}
	var added []instances.Server
	for _, s := range servers {
		if !slices.Contains(previous, s) {
			added = append(added, s)
		}
	}
	*result = summarize(desired, current, added, len(previous), resume)
	if expected != nil && *expected != *result {
		return errors.New("registro mudou, revise novamente")
	}
	if len(added) == 0 {
		if resume {
			return errors.New("registro pendente inesperado")
		}

		return nil
	}
	files, err := instances.ProvisionFiles(added, budget)
	if err != nil {
		return err
	}
	// Never adopt an unrelated game directory, even if it has no properties yet.
	for _, s := range added {
		for _, dir := range []string{s.Root(), s.Backup()} {
			name := strings.TrimPrefix(dir, "/")
			if err = fleetParent(root, name); err != nil {
				return err
			}
			path := filepath.Join(root, name)
			if _, err = os.Lstat(path); err == nil {
				if !resume {
					return fmt.Errorf("diretório já existente: %s", name)
				}
				if err = safefs.SafeDir(path, false); err != nil {
					return err
				}
			} else if !os.IsNotExist(err) {
				return err
			}
		}
	}
	for name, data := range files {
		if err = fleetParent(root, name); err != nil {
			return err
		}
		existing, e := safefs.Local(filepath.Join(root, name), 1<<20)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil || !resume || string(existing) != data {
			return fmt.Errorf("conflito em %s", name)
		}
		delete(files, name)
	}
	if preview {
		return nil
	}
	if !resume {
		if err = publishFile(pending, desired); err != nil {
			return err
		}
	}
	for _, s := range added {
		if err = safefs.SafeDir(filepath.Join(root, s.Backup()), true); err != nil {
			return err
		}
	}
	for name, data := range files {
		path := filepath.Join(root, name)
		if err = safefs.SafeDir(filepath.Dir(path), true); err != nil {
			return err
		}
		if err = publishFile(path, []byte(data)); err != nil {
			return err
		}
	}
	if err = os.Rename(pending, catalog); err != nil {
		return err
	}
	if err = safefs.SyncDir(root); err != nil {
		return err
	}
	return nil
}
