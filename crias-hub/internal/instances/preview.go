package instances

import (
	"context"
	"crypto/sha512"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// PreviewUpdate reads the current generation without touching backups or starting Java.
func (s *Store) PreviewUpdate(ctx context.Context, p *Proposal, incoming map[string]string, packBytes int64) ([]string, error) {
	root, err := s.Path(p.Spec.ID)
	if err != nil {
		return nil, err
	}
	entry := s.Entries[p.Spec.ID]
	var old PackIndex
	if len(entry.Pack) > 0 {
		if err = json.Unmarshal(entry.Pack, &old); err != nil {
			return nil, err
		}
	}
	local, err := configFiles(ctx, root, p.Spec.World)
	if err != nil {
		return nil, err
	}
	var size, runtime, carried int64
	jar := func(n string) bool {
		return strings.HasPrefix(n, "mods/") && strings.HasSuffix(strings.ToLower(n), ".jar")
	}
	buf := make([]byte, 32<<10)
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("arquivo especial em %q", path)
		}
		size += info.Size()
		n, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		if strings.HasPrefix(n, "libraries/") || strings.HasPrefix(n, ".fabric/") || strings.HasPrefix(n, "versions/") || strings.HasPrefix(n, "cache/") || !strings.Contains(n, "/") && strings.HasSuffix(n, ".jar") {
			runtime += info.Size()
		} else if strings.HasPrefix(n, p.Spec.World+"/") || !strings.Contains(n, "/") || local[n] != "" && local[n] != old.ConfigDefaults[n] {
			carried += info.Size()
		}
		if !jar(n) {
			return nil
		}
		f, e := os.Open(path)
		if e != nil {
			return e
		}
		defer f.Close()
		h := sha512.New()
		if _, e = io.CopyBuffer(h, interruptible{ctx, f}, buf); e != nil {
			return e
		}
		local[n] = fmt.Sprintf("%x", h.Sum(nil))
		return nil
	})
	if err != nil {
		return nil, err
	}
	mc := old.Dependencies["minecraft"]
	major, _ := RecommendedJava(mc)
	loader := "Vanilla"
	for _, k := range []string{"fabric-loader", "quilt-loader", "forge", "neoforge"} {
		if v := old.Dependencies[k]; v != "" {
			loader = strings.TrimSuffix(k, "-loader") + " " + v
		}
	}
	previous := []string{fmt.Sprintf("Minecraft %s → %s", mc, p.Minecraft), fmt.Sprintf("Java recomendado %d → %d", major, p.Java.Recommended), "Anterior " + loader}
	if mc == "" {
		previous = []string{fmt.Sprintf("Origem desconhecida → Minecraft %s | Java %d", p.Minecraft, p.Java.Recommended)}
	}
	lines := append(previous, fmt.Sprintf("Backup %.1f MiB | conteúdo novo %.1f MiB", float64(size)/(1<<20), float64(packBytes)/(1<<20)))
	disk, err := previewSpace(root, p.File, size, carried, packBytes+runtime)
	if err != nil {
		return nil, err
	}
	lines = append(lines, disk...)
	lines = append(lines, "Estimativa inclui bibliotecas e caches atuais. Reserve folga para downloads e novos chunks.")
	if old.ConfigDefaults == nil {
		lines = append(lines, "Sem histórico. Configurações locais têm prioridade.")
	}
	reusable := 0
	for name, hash := range local {
		if jar(name) && filepath.Dir(name) == "mods" && hash == incoming[name] {
			reusable++
		}
	}
	lines = append(lines, fmt.Sprintf("%d JARs iguais. Revalidação por SHA-512 ao aplicar.", reusable))
	paths := maps.Clone(local)
	maps.Copy(paths, incoming)
	var mods, configs, alerts []string
	removed, added := map[string][]string{}, map[string][]string{}
	for name := range paths {
		if !jar(name) {
			continue
		}
		if h := local[name]; h != "" && incoming[name] == "" {
			removed[h] = append(removed[h], name)
		}
		if h := incoming[name]; h != "" && local[name] == "" {
			added[h] = append(added[h], name)
		}
	}
	for _, n := range slices.Sorted(maps.Keys(paths)) {
		here, next, base := local[n], incoming[n], old.ConfigDefaults[n]
		if here == next {
			continue
		}
		if jar(n) {
			if len(removed[here]) == 1 && len(added[here]) == 1 && next == "" {
				mods = append(mods, "Renomeado "+n+" → "+added[here][0])
				continue
			}
			if here == "" && len(removed[next]) == 1 && len(added[next]) == 1 {
				continue
			}
			label := "Alterado"
			if here == "" {
				label = "Adicionado"
			} else if next == "" {
				label = "Removido"
			}
			mods = append(mods, label+" "+n)
		} else if ConfigPath(n) {
			if here == base {
				continue
			}
			if old.ConfigDefaults != nil && next != "" && next != base {
				label := "Conflito "
				if len(next) == 128 {
					label = "Verificar após download "
				}
				alerts = append(alerts, label+n)
			} else {
				configs = append(configs, "Preservar "+n)
			}
		}
	}
	lines = append(lines, fmt.Sprintf("%d JARs mudam | %d ajustes locais | %d avisos", len(mods), len(configs), len(alerts)))
	return slices.Concat(lines, alerts, mods, configs), nil
}
