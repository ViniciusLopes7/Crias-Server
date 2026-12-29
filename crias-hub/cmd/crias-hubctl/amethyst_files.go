package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

// Limit the line editor to the selected game's config tree. Managed files
// have dedicated validators and must use the game-specific form.
func configPath(base, path string) error {
	rel, err := filepath.Rel(base, path)
	if err != nil || !filepath.IsLocal(rel) || !filepath.IsAbs(base) || filepath.Clean(path) != path || cleanText(path) != path {
		return errors.New("caminho fora da configuração")
	}
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		if strings.HasPrefix(part, ".") {
			return errors.New("arquivo oculto")
		}
	}
	if !slices.Contains([]string{".toml", ".json", ".json5", ".cfg", ".properties", ".conf", ".ini", ".yaml", ".yml", ".txt"}, strings.ToLower(filepath.Ext(path))) {
		return errors.New("formato de configuração não suportado")
	}
	if slices.Contains([]string{"serverconfig.txt", "server.properties", "voicechat-server.properties", "enabled.json"}, strings.ToLower(filepath.Base(path))) {
		return errors.New("use Configuração, Mundo e senha ou Mods para este arquivo")
	}
	return nil
}
func readConfig(base, path string) ([]byte, error) {
	if err := configPath(base, path); err != nil {
		return nil, err
	}
	if err := safefs.SafeDir(filepath.Dir(path), false); err != nil {
		return nil, err
	}
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Mode().Perm()&0133 != 0 || st.Sys().(*syscall.Stat_t).Nlink != 1 || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		return nil, errors.New("arquivo inseguro ou executável")
	}
	raw, err := safefs.Local(path, 256<<10)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(raw) || bytes.ContainsRune(raw, 0) || bytes.Count(raw, []byte("\n")) > 5000 {
		return nil, errors.New("use texto UTF-8 com até 5000 linhas")
	}
	return raw, nil
}
func modPrefix(base, path string) string {
	rel, _ := filepath.Rel(base, path)
	return "mod-" + sum([]byte(rel))[:20] + "-"
}
func loadModCopy(dir, base, path string, ask func(string) string) ([]byte, error) {
	vault := filepath.Join(dir, ".crias-config")
	if err := safefs.SafeDir(vault, false); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(vault)
	if err != nil {
		return nil, err
	}
	prefix := modPrefix(base, path)
	var copies []option
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), prefix) || !entry.Type().IsRegular() {
			continue
		}
		info, e := entry.Info()
		if e != nil {
			return nil, e
		}
		copies = append(copies, option{entry.Name(), info.ModTime().Format("2006-01-02 15:04:05") + " · " + strings.TrimPrefix(entry.Name(), prefix), path})
	}
	if len(copies) == 0 {
		return nil, errors.New("nenhuma cópia deste arquivo")
	}
	key := pick("Carregar cópia no rascunho", path, copies, ask)
	if key == "" {
		return nil, nil
	}
	if !strings.HasPrefix(key, prefix) || filepath.Base(key) != key {
		return nil, errors.New("cópia inválida")
	}
	return safefs.Local(filepath.Join(vault, key), 256<<10)
}
func saveConfig(root, base, path string, before, after []byte) (string, error) {
	if len(after) > 256<<10 || !utf8.Valid(after) || bytes.ContainsRune(after, 0) || bytes.Count(after, []byte("\n")) > 5000 {
		return "", errors.New("texto excede os limites do editor")
	}
	if strings.EqualFold(filepath.Ext(path), ".json") && !json.Valid(after) {
		return "", errors.New("JSON inválido, arquivo preservado")
	}
	current, err := readConfig(base, path)
	if err != nil || !bytes.Equal(current, before) {
		return "", errors.New("configuração alterada, abra novamente")
	}
	vault := filepath.Join(root, ".crias-config")
	if err = safefs.SafeDir(vault, true); err != nil {
		return "", err
	}
	backup, err := os.CreateTemp(vault, modPrefix(base, path))
	if err != nil {
		return "", err
	}
	_, err = backup.Write(before)
	if err = errors.Join(err, backup.Sync(), backup.Close(), safefs.SyncDir(vault)); err != nil {
		return "", err
	}
	current, err = readConfig(base, path)
	if err != nil || !bytes.Equal(current, before) {
		return backup.Name(), errors.New("arquivo alterado durante a revisão")
	}
	return backup.Name(), replaceLocal(path, after)
}
func configEditor(dir, game string, ask func(string) string) error {
	base, err := gameadmin.Area(dir, game, "config")
	if err != nil {
		return err
	}
	folder := base
	var path string
	for {
		if err = safefs.SafeDir(folder, false); err != nil {
			return err
		}
		entries, e := os.ReadDir(folder)
		if e != nil {
			return e
		}
		var items []option
		if folder != base {
			items = append(items, option{"up", "↑ Pasta anterior", base})
		}
		for i, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, ".") || cleanText(name) != name || entry.Type()&os.ModeSymlink != 0 {
				continue
			}
			full := filepath.Join(folder, name)
			if entry.IsDir() {
				name = "▸ " + name
			} else if !entry.Type().IsRegular() || configPath(base, full) != nil {
				continue
			}
			items = append(items, option{strconv.Itoa(i), name, full})
		}
		if len(items) == 0 {
			return errors.New("nenhum arquivo de mod editável nesta pasta")
		}
		k := pick("Configuração de mods", folder, items, ask)
		if k == "" {
			return nil
		}
		if k == "up" {
			folder = filepath.Dir(folder)
			continue
		}
		i, e := strconv.Atoi(k)
		if e != nil || i < 0 || i >= len(entries) {
			return errors.New("seleção inválida")
		}
		path = filepath.Join(folder, entries[i].Name())
		if !entries[i].IsDir() {
			break
		}
		folder = path
	}
	before, err := readConfig(base, path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(before), "\n")
	last := ""
	for {
		items := []option{{"review", "Revisar e salvar", "Esc descarta o rascunho"}, {"add", "Adicionar linha no fim", path}, {"copy", "Carregar cópia anterior", "Substitui o rascunho, sem gravar no disco"}}
		for i, line := range lines {
			items = append(items, option{strconv.Itoa(i + 1), fmt.Sprintf("%4d  %s", i+1, line), line})
		}
		k := pickFrom(filepath.Base(path), "Somente com jogo parado · Esc descarta", items, ask, &last)
		switch k {
		case "":
			return nil
		case "copy":
			raw, e := loadModCopy(dir, base, path, ask)
			if e != nil {
				presentError(e)
				continue
			}
			if raw != nil {
				lines = strings.Split(string(raw), "\n")
			}
		case "add":
			v, ok := field("Nova linha", "Conteúdo", path, "", false, false)
			if ok {
				if len(lines) > 5000 || len(strings.Join(lines, "\n"))+len(v)+1 > 256<<10 {
					presentError(errors.New("limite de linhas ou tamanho atingido"))
					continue
				}
				lines = append(lines, v)
			}
		case "review":
			after := []byte(strings.Join(lines, "\n"))
			if bytes.Equal(before, after) {
				return nil
			}
			var changes []string
			old := strings.Split(string(before), "\n")
			for i, l := range lines {
				if i < len(old) && l == old[i] {
					continue
				}
				if i < len(old) {
					changes = append(changes, fmt.Sprintf("%d antes  %s", i+1, old[i]))
				}
				changes = append(changes, fmt.Sprintf("%d depois %s", i+1, l))
			}
			for i := len(lines); i < len(old); i++ {
				changes = append(changes, fmt.Sprintf("%d remover  %s", i+1, old[i]))
			}
			if reviewInput(ask, path+"\n"+strings.Join(changes, "\n"), "Com o jogo parado, digite SALVAR para criar cópia e gravar") != "SALVAR" {
				continue
			}
			port, err := gameadmin.Port(dir, game)
			if err != nil {
				return err
			}
			if busy, e := gameadmin.Listening(os.DirFS("/proc"), port); e != nil || busy {
				return errors.New("pare o servidor e confira a porta")
			}
			backup, err := saveConfig(dir, base, path, before, after)
			if err != nil {
				return err
			}
			return present("Configuração salva", "Cópia anterior · "+backup)
		default:
			i, e := strconv.Atoi(k)
			if e != nil || i < 1 || i > len(lines) {
				return errors.New("linha inválida")
			}
			initial := strings.TrimSuffix(lines[i-1], "\r")
			if len(initial) > 4096 || cleanText(initial) != initial {
				return errors.New("linha longa ou com caracteres de controle")
			}
			if v, ok := field("Editar linha "+k, "Ctrl+U limpa · Esc mantém a linha", path, initial, false, false); ok {
				lines[i-1] = v + strings.TrimPrefix(lines[i-1], initial)
			}
		}
	}
}
