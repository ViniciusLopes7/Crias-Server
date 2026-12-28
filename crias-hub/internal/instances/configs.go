package instances

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

var configRoots = [...]string{"config", "defaultconfigs", "serverconfig", "kubejs/config"}

// ConfigPath limits the three-way merge to configuration trees. Loader scripts,
// mods and other package content must come from the reviewed distribution.
func ConfigPath(name string) bool {
	for _, dir := range configRoots {
		if strings.HasPrefix(name, dir+"/") {
			return true
		}
	}
	return false
}

// Record the package defaults before the JVM or a local edit changes them.
// A nil map identifies installations made before defaults were recorded.
func configFiles(ctx context.Context, root, world string) (map[string]string, error) {
	files := map[string]string{}
	buf := make([]byte, 32<<10)
	for _, dir := range configRoots {
		top, _, nested := strings.Cut(dir, "/")
		if top == world {
			continue
		}
		// WalkDir protects its root, but not intermediate path components.
		if nested {
			info, err := os.Lstat(filepath.Join(root, top))
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if !info.IsDir() {
				return nil, fmt.Errorf("diretório de configuração inválido: %s", top)
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		base := filepath.Join(root, dir)
		err := filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
			if p == base && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil {
				return err
			}
			if err = ctx.Err(); err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			n, err := filepath.Rel(root, p)
			if err != nil || !safe(n) || !utf8.ValidString(n) || strings.ContainsAny(n, "\r\n") || p == base {
				return fmt.Errorf("configuração inválida %q", p)
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			digest, err := copyBuffered(ctx, p, "", info, buf)
			if err != nil {
				return fmt.Errorf("%q: %w", n, err)
			}
			files[n] = digest
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

// Only paths observed in the private backup or fresh candidate can be written.
// The old registry supplies comparison values, never filesystem targets.
func mergeConfigs(ctx context.Context, backup, dst, world string, before, after json.RawMessage) error {
	var old, next PackIndex
	if len(before) > 0 {
		if err := json.Unmarshal(before, &old); err != nil {
			return err
		}
	}
	if json.Unmarshal(after, &next) != nil || next.ConfigDefaults == nil {
		return errors.New("pacote sem inventário de configurações")
	}
	local, err := configFiles(ctx, backup, world)
	if err != nil {
		return err
	}
	fresh, err := configFiles(ctx, dst, world)
	if err != nil {
		return err
	}
	if !maps.Equal(fresh, next.ConfigDefaults) {
		return errors.New("configurações do pacote alteradas durante o preparo")
	}
	paths := maps.Clone(fresh)
	maps.Copy(paths, local)
	var changes, conflicts []string
	for _, name := range slices.Sorted(maps.Keys(paths)) {
		base, here, incoming := old.ConfigDefaults[name], local[name], fresh[name]
		if here == incoming || here == base {
			continue
		}
		// Unknown legacy defaults and locally changed files retired upstream
		// are kept. A new upstream value competing with a local edit needs review.
		if old.ConfigDefaults != nil && incoming != "" && incoming != base {
			conflicts = append(conflicts, fmt.Sprintf("%q", name))
			continue
		}
		changes = append(changes, name)
	}
	if len(conflicts) > 0 {
		return fmt.Errorf("conflito em %d arquivo(s), revise a cópia local antes de repetir: %s", len(conflicts), strings.Join(conflicts[:min(5, len(conflicts))], ", "))
	}
	for _, name := range changes {
		if err := ctx.Err(); err != nil {
			return err
		}
		target := filepath.Join(dst, name)
		if fresh[name] != "" {
			if err = os.Remove(target); err != nil {
				return err
			}
		}
		if local[name] == "" {
			continue
		}
		from := filepath.Join(backup, name)
		info, err := os.Lstat(from)
		if err != nil {
			return err
		}
		if err = os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		digest, err := copyFile(ctx, from, target, info)
		if err != nil {
			return err
		}
		if digest != local[name] {
			return fmt.Errorf("backup alterado: %q", name)
		}
	}
	return nil
}
