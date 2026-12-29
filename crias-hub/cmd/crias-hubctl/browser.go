package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// The menu keys never come from filenames. Keep the full path out of argv
// until a regular file or a directory was explicitly selected.
func browse(start, suffix string, folder bool, ask func(string) string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if start == "" {
		start = home
	}
	dir := start
	for {
		real, err := filepath.EvalSymlinks(dir)
		if err != nil || real != dir || !filepath.IsAbs(dir) {
			return "", errors.New("use um caminho absoluto sem links")
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return "", err
		}
		items := []option{{"up", "↑  Pasta anterior", "Subir um nível"}, {"home", "⌂  Início", "Pasta pessoal"}, {"path", "Digitar caminho", "Pasta ou arquivo absoluto"}}
		if folder {
			items = append([]option{{"select", "Selecionar esta pasta", dir}}, items...)
		}
		paths := map[string]string{}
		for _, e := range entries {
			if e.Type()&os.ModeSymlink != 0 {
				continue
			}
			label := e.Name()
			if e.IsDir() {
				label = "▸ " + label + "/"
			} else if folder || !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), suffix) {
				continue
			}
			key := strconv.Itoa(len(paths) + 1)
			paths[key] = filepath.Join(dir, e.Name())
			items = append(items, option{key, label, "Enter • " + e.Name()})
		}
		var path string
		if !interactiveMenu() {
			path = ask("Caminho absoluto " + suffix + " (Enter volta)")
		} else {
			choice := pick("Arquivos "+suffix, dir, items, ask)
			switch choice {
			case "":
				return "", nil
			case "select":
				if folder {
					return dir, nil
				}
			case "home":
				dir = home
				continue
			case "up":
				dir = filepath.Dir(dir)
				continue
			case "path":
				path = ask("Caminho absoluto")
			default:
				path = paths[choice]
			}
		}
		if path == "" {
			return "", nil
		}
		path = filepath.Clean(path)
		real, err = filepath.EvalSymlinks(path)
		if err != nil || !filepath.IsAbs(path) || real != path {
			return "", errors.New("caminho ausente ou indireto")
		}
		st, err := os.Lstat(path)
		if err != nil {
			return "", err
		}
		if st.IsDir() {
			if folder && (!interactiveMenu() || filepath.Dir(path) != dir) {
				return path, nil
			}
			dir = path
			continue
		}
		if folder || !st.Mode().IsRegular() || !strings.HasSuffix(path, suffix) {
			return "", fmt.Errorf("selecione arquivo regular %s", suffix)
		}
		return path, nil
	}
}
