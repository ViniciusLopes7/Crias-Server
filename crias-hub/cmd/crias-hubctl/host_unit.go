package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

// Only accept a declarative profile on stdin. Never consume user-supplied
// unit text, executable paths, sysusers or tmpfiles snippets as root.
type unitPlan struct {
	Profile instances.Server
	Files   map[string]string
	Confirm string
}

func readUnitPlan(in io.Reader) (unitPlan, error) {
	var p unitPlan
	b, err := safefs.Bounded(in, 64<<10)
	if err != nil {
		return p, err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err = d.Decode(&p.Profile); err != nil {
		return p, err
	}
	if d.Decode(new(any)) != io.EOF {
		return p, errors.New("perfil excedente")
	}
	s := p.Profile
	generated, err := instances.ProvisionFiles([]instances.Server{s}, instances.Budget{Memory: s.Limit, CPU: s.CPU, FreeDisk: 1024})
	if err != nil {
		return p, err
	}
	p.Files = map[string]string{}
	for name, data := range generated {
		if strings.HasPrefix(name, "etc/") {
			p.Files["/"+name] = data
		}
	}
	if len(p.Files) != 3 {
		return p, errors.New("plano systemd incompleto")
	}
	data, err := json.Marshal(p)
	if err != nil {
		return p, err
	}
	p.Confirm = sum(data)
	return p, nil
}

func hostUnit(args []string) error {
	f := flag.NewFlagSet("host-unit", flag.ContinueOnError)
	confirm := f.String("confirm", "", "código da prévia")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return errors.New("forneça o perfil JSON pela entrada padrão")
	}
	p, err := readUnitPlan(os.Stdin)
	if err != nil {
		return err
	}
	if *confirm == "" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(p)
	}
	if *confirm != p.Confirm {
		return errors.New("plano alterado, refaça a prévia")
	}
	if os.Geteuid() != 0 || os.Getuid() != 0 {
		return errors.New("aplicação requer administrador")
	}
	if _, err = os.Stat("/etc/arch-release"); err != nil {
		return errors.New("requer Arch Linux")
	}
	if err = installHostUnit("/", p, runHost); err != nil {
		return fmt.Errorf("confira arquivos e conta antes de repetir: %w", err)
	}
	fmt.Println(p.Profile.Unit(), "instalada sem ativação. Diretório do jogo", p.Profile.Root())
	return nil
}

// Check every existing ancestor before creating any directories.
func trustedParents(root, path string) error {
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		if _, err := os.Lstat(dir); !os.IsNotExist(err) {
			if err != nil {
				return err
			}
			if err = safefs.SafeDir(dir, false); err != nil {
				return err
			}
		}
		if dir == root {
			return nil
		}
		if dir == "/" {
			return errors.New("fora da raiz")
		}
	}
}

func installHostUnit(root string, p unitPlan, run hostCommand) error {
	s := p.Profile
	name := "crias-" + s.ID + ".conf"
	files := []string{"/etc/sysusers.d/" + name, "/etc/tmpfiles.d/" + name, "/etc/systemd/system/" + s.Unit()}
	for _, path := range append(files, s.Root(), s.Backup()) {
		target := filepath.Join(root, path)
		if err := trustedParents(root, target); err != nil {
			return err
		}
		if _, err := os.Lstat(target); !os.IsNotExist(err) {
			return fmt.Errorf("destino ocupado ou inacessível: %s", path)
		}
	}
	if _, err := user.Lookup(s.User()); err == nil {
		return errors.New("usuário existente")
	} else if _, ok := err.(user.UnknownUserError); !ok {
		return err
	}
	if _, err := user.LookupGroup(s.User()); err == nil {
		return errors.New("grupo existente")
	} else if _, ok := err.(user.UnknownGroupError); !ok {
		return err
	}
	state, err := run(false, systemctl, "show", "-p", "LoadState", "--value", s.Unit())
	if err != nil || strings.TrimSpace(state) != "not-found" {
		return errors.New("unidade existente ou systemd indisponível")
	}
	for i, path := range files {
		target := filepath.Join(root, path)
		if err = publishDefinition(target, p.Files[path]); err != nil {
			return err
		}
		switch i {
		case 0:
			_, err = run(false, "/usr/bin/systemd-sysusers", target)
		case 1:
			_, err = run(false, "/usr/bin/systemd-tmpfiles", "--create", target)
		case 2:
			_, err = run(false, systemctl, "daemon-reload")
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	return nil
}

func publishDefinition(target, body string) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if err := safefs.SafeDir(dir, false); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".crias-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(body)
	if err == nil {
		err = tmp.Chmod(0644)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	if err = syscall.Link(tmp.Name(), target); err != nil {
		return err
	}
	return safefs.SyncDir(dir)
}
