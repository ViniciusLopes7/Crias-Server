package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

const zramFile = "/etc/systemd/zram-generator.conf.d/80-crias-hub.conf"
const zramBody = "# Managed by Crias Hub\n[zram0]\nzram-size = min(ram / 2, 2048)\n"

type zramPlan struct {
	File, Content   string
	Remove, Applied bool
	Confirm         string
}

func planZram(root string, remove bool) (zramPlan, error) {
	p := zramPlan{File: zramFile, Content: zramBody, Remove: remove}
	target := filepath.Join(root, zramFile)
	if os.Getuid() == 0 || root != "/" {
		if err := trustedParents(root, target); err != nil {
			return p, err
		}
	}
	if remove {
		b, err := safefs.Local(target, 4096)
		if err != nil {
			return p, err
		}
		if string(b) != zramBody {
			return p, errors.New("configuração modificada, remoção recusada")
		}
	} else {
		gen, err := os.Stat(filepath.Join(root, "usr/lib/systemd/system-generators/zram-generator"))
		if err != nil || !gen.Mode().IsRegular() || gen.Mode().Perm()&0111 == 0 {
			return p, errors.New("instale zram-generator no Arch antes de configurar")
		}
		for _, base := range []string{"etc", "run", "usr/lib", "usr/local/lib"} {
			name := filepath.Join(root, base, "systemd/zram-generator.conf")
			if _, err = os.Lstat(name); !os.IsNotExist(err) {
				return p, fmt.Errorf("confira a configuração existente em %s", name)
			}
			items, err := os.ReadDir(name + ".d")
			if err != nil && !os.IsNotExist(err) {
				return p, err
			}
			for _, item := range items {
				if strings.HasSuffix(item.Name(), ".conf") {
					return p, fmt.Errorf("configuração existente em %s.d", name)
				}
			}
		}
		cmdline, err := os.ReadFile(filepath.Join(root, "proc/cmdline"))
		if err != nil || strings.Contains(string(cmdline), "systemd.zram") {
			return p, errors.New("confira os parâmetros do kernel para ZRAM")
		}
		swaps, err := os.ReadFile(filepath.Join(root, "proc/swaps"))
		if err != nil || !strings.HasPrefix(string(swaps), "Filename") || strings.Contains(strings.TrimSpace(string(swaps)), "\n") {
			return p, errors.New("swap ativa ou estado indisponível")
		}
		if _, e := os.Lstat(filepath.Join(root, "sys/block/zram0")); !os.IsNotExist(e) {
			return p, errors.New("zram0 já existe ou está inacessível")
		}
	}
	b, _ := json.Marshal(p)
	p.Confirm = sum(b)
	return p, nil
}

func commitZram(root string, remove bool, token string) (zramPlan, error) {
	p, err := planZram(root, remove)
	if err != nil || token == "" {
		return p, err
	}
	if token != p.Confirm {
		return p, errors.New("refaça a prévia de ZRAM")
	}
	target := filepath.Join(root, zramFile)
	if remove {
		if err = os.Remove(target); err == nil {
			err = safefs.SyncDir(filepath.Dir(target))
		}
	} else {
		err = publishDefinition(target, zramBody)
	}
	if err == nil {
		p.Applied = true
		p.Confirm = ""
	}
	return p, err
}

func hostZram(args []string) error {
	f := flag.NewFlagSet("host-zram", flag.ContinueOnError)
	remove := f.Bool("remove", false, "remover somente a configuração gerada pelo Hub")
	token := f.String("confirm", "", "token da prévia")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return errors.New("argumentos extras")
	}
	if _, err := os.Stat("/etc/arch-release"); err != nil {
		return errors.New("host-zram requer Arch Linux")
	}
	if *token != "" {
		if os.Getuid() != 0 || os.Geteuid() != 0 {
			return errors.New("confirmação requer administrador")
		}
		lock, err := lockHost()
		if err != nil {
			return err
		}
		defer lock.Close()
	}
	p, err := commitZram("/", *remove, *token)
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "A mudança só terá efeito na próxima inicialização. A swap atual permanece como está.")
	return json.NewEncoder(os.Stdout).Encode(p)
}
