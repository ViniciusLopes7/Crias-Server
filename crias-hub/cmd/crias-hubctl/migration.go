package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func copyAccountGame(root, src, account string) (string, func(), error) {
	if err := systemAdmin().verify(); err != nil {
		return "", nil, fmt.Errorf("prepare o controlador administrativo no menu 8: %w", err)
	}
	tmp, err := os.MkdirTemp(root, ".migration-")
	if err != nil {
		return "", nil, err
	}
	clean := func() { os.RemoveAll(tmp) }
	f, err := os.CreateTemp(tmp, "source-")
	if err != nil {
		clean()
		return "", nil, err
	}
	cmd := exec.Command("/usr/bin/sudo", "-u", account, "--", adminController, "stream-game", src)
	cmd.Dir = "/"
	cmd.Stdout = f
	cmd.Stderr = os.Stderr
	err = errors.Join(cmd.Run(), f.Close())
	if err == nil {
		err = instances.ExtractGame(context.Background(), f.Name(), tmp)
	}
	if err != nil {
		clean()
		return "", nil, err
	}
	if err = os.Remove(f.Name()); err != nil {
		clean()
		return "", nil, err
	}
	return filepath.Join(tmp, "data"), clean, nil
}

func migrateMenu(root string, st *instances.Store, service *instances.Server, ask func(string) string) error {
	src, account, loader := "/opt/minecraft-server", "minecraft", ""
	if service != nil {
		src, account, loader = service.Root(), service.User(), service.UnitLoader
	} else {
		switch pick("Importar Minecraft", "Pare a origem. O Hub não executa scripts antigos.", numbered("Instalação Bash em /opt/minecraft-server", "Outra pasta legível pelo usuário"), ask) {
		case "1":
		case "2":
			src = ask("Caminho absoluto da pasta do jogo")
			if src == "" {
				return nil
			}
			if !filepath.IsAbs(src) {
				return errors.New("use caminho absoluto")
			}
			account = ""
		default:
			return nil
		}
		mode := chooseValue("Inicialização", []string{"server.jar", "forge", "neoforge", "fabric-loader", "quilt-loader"}, false, ask)
		if mode == "" {
			return nil
		}
		if mode != "server.jar" {
			mc := ask("Versão do Minecraft, por exemplo 1.20.1")
			if mc == "" {
				return nil
			}
			version := ask("Versão exata do loader instalado")
			if version == "" {
				return nil
			}
			loader = strings.Join([]string{mode, mc, version}, ":")
		}
	}
	id := ask("Novo ID local • letras minúsculas, números e hífen")
	if id == "" {
		return nil
	}
	if _, err := st.Profile(id); err != nil {
		return err
	}
	if _, err := os.Stat("/etc/systemd/system/minecraft@" + id + ".service"); !os.IsNotExist(err) {
		return errors.New("escolha um ID sem serviço")
	}
	if reviewInput(ask, fmt.Sprintf("Origem %q → nova instância %s. Mundo, mods e configurações serão copiados. Rede local, RCON e Query desligados. Revise segredos e portas antes de iniciar.\n", src, id), "Com o jogo parado, digite copiar para continuar") != "copiar" {
		return nil
	}
	if _, err := os.Stat("/run/systemd/system"); err == nil {
		if err = idleSource(service); err != nil {
			return err
		}
	}
	if account != "" {
		dir, clean, err := copyAccountGame(root, src, account)
		if err != nil {
			return err
		}
		defer clean()
		src = dir
		if err = idleSource(service); err != nil {
			return err
		}
	}
	e, err := st.Legacy(src, id, loader)
	if err != nil {
		return err
	}
	if service != nil {
		e.Server.Heap, e.Server.Limit, e.Server.CPU = service.Heap, service.Limit, service.CPU
		e.Server.JavaMajor, e.Server.JavaLayout = service.JavaMajor, service.JavaLayout
	}
	if _, err = st.Migrate(context.Background(), src, e); err != nil {
		return err
	}
	return present("Migração concluída", fmt.Sprintf("%s • mundo %s • %s • confira Java e recursos no painel 2. Origem preservada.", id, e.Server.World, e.Server.Endpoint()))
}

func idleSource(s *instances.Server) error {
	unit := "minecraft.service"
	if s != nil {
		unit = s.Unit()
	}
	state, err := runHost(false, systemctl, "show", "-p", "ActiveState", "--value", unit)
	if err != nil {
		return err
	}
	if strings.TrimSpace(state) != "inactive" {
		return fmt.Errorf("pare %s antes da cópia", unit)
	}
	return nil
}
