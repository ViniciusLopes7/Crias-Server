package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

const pacman = "/usr/bin/pacman"
const systemctl = "/usr/bin/systemctl"

type hostCommand func(interactive bool, program string, args ...string) (string, error)

// Only read-only queries have a deadline. Do not interrupt a package transaction.
func runHost(interactive bool, program string, args ...string) (string, error) {
	ctx := context.Background()
	if !interactive {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/bin", "LC_ALL=C", "HOME=/root", "SYSTEMD_COLORS=0"}
	cmd.Stderr = os.Stderr
	if interactive {
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stderr
		return "", cmd.Run()
	}
	out, err := cmd.Output()
	return string(out), err
}

func installMissing(p plan, run hostCommand) error {
	inventory := func() error {
		out, err := run(false, pacman, "-Qq")
		if err != nil {
			return fmt.Errorf("inventário indisponível: %w", err)
		}
		if strings.TrimSpace(out) == "" {
			return errors.New("inventário vazio")
		}
		p.inventory(out)
		return nil
	}
	if err := inventory(); err != nil {
		return err
	}
	if len(p.Missing) == 0 {
		fmt.Fprintln(os.Stderr, "Pacotes do plano já instalados.")
		return nil
	}
	// Resolve all targets before opening an interactive pacman transaction.
	if _, err := run(false, pacman, append([]string{"-Sp", "--needed"}, p.Missing...)...); err != nil {
		return fmt.Errorf("resolução de dependências: %w", err)
	}
	if err := checkIdleGames(run); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Pacotes ausentes:", strings.Join(p.Missing, " "))
	if _, err := run(true, pacman, append([]string{"-S", "--needed"}, p.Missing...)...); err != nil {
		return fmt.Errorf("instalação não concluída; confira o inventário: %w", err)
	}
	if err := inventory(); err != nil {
		return err
	}
	if len(p.Missing) > 0 {
		return fmt.Errorf("ainda ausentes: %s", strings.Join(p.Missing, " "))
	}
	fmt.Fprintln(os.Stderr, "Pacotes do plano verificados.")
	return nil
}

func hostInstall(args []string) error {
	if len(args) == 0 || args[0] != "-apply" {
		return errors.New("revise host-plan e use host-install -apply para instalar")
	}
	p, err := dependencies(args[1:])
	if err != nil {
		return err
	}
	if os.Geteuid() != 0 {
		return errors.New("host-install requer administrador")
	}
	if _, err = os.Stat("/etc/arch-release"); err != nil {
		return errors.New("requer Arch Linux")
	}
	if len(p.External) > 0 {
		fmt.Fprintln(os.Stderr, "Ferramentas externas fora desta instalação:", strings.Join(p.External, ", "))
	}
	return installMissing(p, runHost)
}

func checkIdleGames(run hostCommand) error {
	units, err := run(false, systemctl, "list-units", "--no-legend", "--no-pager", "--plain", "--state=active,activating,reloading,deactivating", "minecraft.service", "minecraft@*.service", "terraria.service", "terraria@*.service")
	if err != nil {
		return fmt.Errorf("consulta dos serviços: %w", err)
	}
	if strings.TrimSpace(units) != "" {
		return errors.New("há serviços de jogos ativos ou em transição; nenhum serviço foi parado")
	}
	return nil
}
