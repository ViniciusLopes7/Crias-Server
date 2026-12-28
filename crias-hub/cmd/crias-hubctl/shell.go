package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

// Keep keys only. A generation may include megabytes of pack metadata.
type skippedEntry struct{}

func (*skippedEntry) UnmarshalJSON([]byte) error { return nil }

// Read only the atomically published registry. Tab must not create directories,
// take the game lock, run a server or query systemd.
func hubIDs(area string) []string {
	data, err := safefs.Local(filepath.Join(area, "registry.json"), 8<<20)
	var reg struct{ Instances map[string]skippedEntry }
	if err != nil || json.Unmarshal(data, &reg) != nil {
		return nil
	}
	var ids []string
	for id := range reg.Instances {
		if instances.ValidID(id) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}
func suggestions(area string, words []string) []string {
	if len(words) == 0 {
		names := []string{"help", "mc", "ctl"}
		for _, a := range actions {
			names = append(names, a.name)
		}
		slices.Sort(names)
		return names
	}
	if len(words) == 2 && words[0] == "logs" {
		return strings.Fields("recent boot alerts follow")
	}
	if len(words) != 1 {
		return nil
	}
	switch words[0] {
	case "shell":
		return []string{"install", "remove"}
	case "optimize":
		return strings.Fields("eco balanced performance")
	case "mc":
		return strings.Fields("list profile tune import install-native update-native versions diagnose storage clean-temp compact prune rollback backup archive export restore path unit unit-profile logs services service host session live setup switch")
	case "ctl":
		return strings.Fields("welcome setup game-install panel host-plan host-audit host-install host-tuning host-clean host-zram hardware-report arch-check arch-validate modrinth java-plan service-status health files logs backup console config-set config-undo")
	}
	if a, ok := findAction(words[0]); ok && a.takesID() {
		return hubIDs(area)
	}
	return nil
}
func completeHub(area string, words []string) error {
	for _, s := range suggestions(area, words) {
		fmt.Println(s)
	}
	return nil
}

// Only the minimal bindings depend on the shell. No installation paths or
// other user input are interpolated into the startup files.
const shellStart = `
# >>> Crias Hub >>>
if [ -x "$HOME/.local/bin/hub" ] && { ! command -v hub >/dev/null 2>&1 || [ "$(command -v hub)" = "$HOME/.local/bin/hub" ]; }; then
  case ":$PATH:" in
    *":$HOME/.local/bin:"*) ;;
    *) export PATH="$PATH:$HOME/.local/bin" ;;
  esac
`
const shellEnd = `fi
# <<< Crias Hub <<<
`
const bashBinding = `  _crias_hub_complete() {
    local item
    COMPREPLY=()
    while IFS= read -r item; do
      [[ $item == "${COMP_WORDS[COMP_CWORD]}"* ]] && COMPREPLY+=("$item")
    done < <("$HOME/.local/bin/hub" __complete "${COMP_WORDS[@]:1:COMP_CWORD-1}" 2>/dev/null)
    return 0
  }
  complete -o default -F _crias_hub_complete hub
`
const zshBinding = `  _crias_hub_complete() {
    local -a opts
    opts=("${(@f)$("$HOME/.local/bin/hub" __complete "${(@)words[2,CURRENT-1]}" 2>/dev/null)}")
    if [[ -n "$opts[1]" ]]; then
      compadd -- "$opts[@]"
    else
      _files
    fi
  }
  if (( ! $+functions[compdef] )); then
    autoload -Uz compinit && compinit -i -D
  fi
  compdef _crias_hub_complete hub
`

func editStartup(path, binding string, remove bool) error {
	flags := os.O_RDWR | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	if !remove {
		flags |= os.O_CREATE
	}
	f, err := os.OpenFile(path, flags, 0600)
	if remove && os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	stat := st.Sys().(*syscall.Stat_t)
	if !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 || stat.Uid != uint32(os.Getuid()) || stat.Nlink != 1 {
		return fmt.Errorf("arquivo inseguro: %s", path)
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	old, err := safefs.Bounded(f, 2<<20)
	if err != nil {
		return err
	}
	block := []byte(shellStart + binding + shellEnd)
	if bytes.Contains(old, block) {
		if !remove {
			return nil
		}
	} else {
		if bytes.Contains(old, []byte(">>> Crias Hub >>>")) || bytes.Contains(old, []byte("<<< Crias Hub <<<")) {
			return fmt.Errorf("bloco personalizado em %s, preservado", path)
		}
		if remove {
			return nil
		}
		// Append, preserving permissions, ACLs and all pre-existing bytes.
		if _, err = f.Write(block); err != nil {
			return err
		}
		return f.Sync()
	}
	next := bytes.Replace(old, block, nil, 1)
	tmp, err := os.CreateTemp(filepath.Dir(path), ".hub-rc-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, err = tmp.Write(next); err != nil {
		return err
	}
	if err = tmp.Chmod(st.Mode().Perm()); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	now, err := os.Lstat(path)
	if err != nil || !os.SameFile(st, now) || now.Size() != st.Size() || !now.ModTime().Equal(st.ModTime()) {
		return errors.New("perfil alterado durante a operação")
	}
	return os.Rename(tmp.Name(), path)
}
func registerHub(root string, remove bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if err = safefs.SafeDir(home, false); err != nil {
		return err
	}
	bin := filepath.Join(home, ".local/bin")
	if remove {
		if _, e := os.Lstat(bin); os.IsNotExist(e) {
			return nil
		}
	}
	if err = safefs.SafeDir(bin, !remove); err != nil {
		return err
	}
	link, target := filepath.Join(bin, "hub"), filepath.Join(root, "native/bin", controller)
	existing, err := os.Readlink(link)
	if remove && existing != target {
		return nil
	}
	if (err != nil && !os.IsNotExist(err)) || (err == nil && existing != target) {
		return fmt.Errorf("%s já está em uso, preservado", link)
	}
	if !remove {
		if other, e := exec.LookPath("hub"); (e == nil || errors.Is(e, exec.ErrDot)) && other != link {
			return fmt.Errorf("comando hub já existe em %s, preservado", other)
		}
		if existing == "" {
			if err = os.Symlink(target, link); err != nil {
				return err
			}
		}
	}
	var errs []error
	for _, rc := range []struct{ name, binding string }{{".bashrc", bashBinding}, {".zshrc", zshBinding}} {
		path := filepath.Join(home, rc.name)
		if rc.name == ".zshrc" {
			if d := os.Getenv("ZDOTDIR"); d != "" && d != home {
				if !filepath.IsAbs(d) || safefs.SafeDir(d, false) != nil {
					errs = append(errs, errors.New("ZDOTDIR inseguro"))
					continue
				}
				path = filepath.Join(d, rc.name)
			}
			if _, e := os.Lstat(path); !remove && os.IsNotExist(e) && filepath.Base(os.Getenv("SHELL")) != "zsh" {
				continue
			}
		}
		if e := editStartup(path, rc.binding, remove); e != nil {
			errs = append(errs, e)
		}
	}
	if remove && existing == target && len(errs) == 0 {
		return os.Remove(link)
	}
	return errors.Join(errs...)
}
