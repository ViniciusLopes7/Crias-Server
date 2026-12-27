package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

type plan struct {
	Game      string
	Version   string
	Java      int
	Packages  []string
	External  []string
	Inventory string
	Missing   []string
}

func dependencies(args []string) (plan, error) {
	return dependencyPlan(args, false)
}
func dependencyPlan(args []string, allowPack bool) (plan, error) {
	var p plan
	var pack string
	f := flag.NewFlagSet("host-plan", flag.ContinueOnError)
	if allowPack {
		f.StringVar(&pack, "mrpack", "", "arquivo MRPack local")
	}
	f.StringVar(&p.Game, "game", "", "minecraft ou terraria")
	f.StringVar(&p.Version, "version", "", "versão estável do Minecraft")
	mod := f.Bool("tmodloader", false, "Terraria com tModLoader")
	monitor := f.Bool("monitor", false, "ferramentas de monitoramento")
	tools := f.Bool("tools", false, "editor e utilitários adicionais")
	zram := f.Bool("zram", false, "instalar o gerador de ZRAM")
	ssh := f.Bool("ssh", false, "OpenSSH")
	tailscale := f.Bool("tailscale", false, "Tailscale")
	if err := f.Parse(args); err != nil {
		return p, err
	}
	if f.NArg() != 0 {
		return p, errors.New("argumentos extras")
	}
	if pack != "" {
		if p.Game != "minecraft" || p.Version != "" || os.Geteuid() == 0 {
			return p, errors.New("use -mrpack com -game minecraft sem -version e sem sudo")
		}
		selection, err := instances.PackJava(pack)
		if err != nil {
			return p, err
		}
		p.Version = selection.Minecraft
	}
	p.Packages = []string{"ca-certificates", "curl"}
	if *tools {
		p.Packages = append(p.Packages, strings.Fields("nano wget tar gzip unzip zstd gettext jq")...)
	}
	if *zram {
		p.Packages = append(p.Packages, "zram-generator")
	}
	switch p.Game {
	case "minecraft":
		if *mod {
			return p, errors.New("tModLoader requer Terraria")
		}
		j, err := instances.RecommendedJava(p.Version)
		if err != nil {
			return p, err
		}
		p.Java = j
		p.Packages = append(p.Packages, "logrotate", fmt.Sprintf("jdk%d-openjdk", j))
		p.External = []string{}
	case "terraria":
		if p.Version != "" {
			return p, errors.New("-version só se aplica a Minecraft")
		}
		if *mod {
			p.Packages = append(p.Packages, "icu", "krb5", "zlib", "dotnet-runtime")
		}
	default:
		return p, errors.New("selecione -game minecraft ou terraria")
	}
	if *monitor {
		p.Packages = append(p.Packages, "btop", "ncdu", "htop", "iotop-c", "lm_sensors", "cpupower")
	}
	if *ssh {
		p.Packages = append(p.Packages, "openssh")
	}
	if *tailscale {
		p.Packages = append(p.Packages, "tailscale")
	}
	slices.Sort(p.Packages)
	return p, nil
}

func (p *plan) inventory(installed string) {
	names := strings.Fields(installed)
	p.Inventory = "pacman -Qq"
	p.Missing = []string{}
	for _, pkg := range p.Packages {
		if !slices.Contains(names, pkg) {
			p.Missing = append(p.Missing, pkg)
		}
	}
}

func hostPlan(args []string) error {
	p, err := dependencyPlan(args, true)
	if err != nil {
		return err
	}
	p.Inventory = "indisponível"
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/pacman", "-Qq").Output()
	if err == nil {
		p.inventory(string(out))
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("consulta do pacman: %w", err)
	}
	return json.NewEncoder(os.Stdout).Encode(p)
}

// checkupdates returns 2 for an empty result. pacman -Qu uses 1 instead.
func emptyResult(path string, code int) bool {
	return path == "/usr/bin/checkupdates" && code == 2 || path == "/usr/bin/pacman" && code == 1
}

func queryUpdates(ctx context.Context, path string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, path, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(out) == 0 && stderr.Len() == 0 &&
			emptyResult(path, exit.ExitCode()) {
			return "", nil
		}
		return "", fmt.Errorf("consulta de atualizações: %w %s", err, stderr.String())
	}
	return string(out), nil
}

func archCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	out, err := queryUpdates(ctx, "/usr/bin/checkupdates")
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(os.Stderr, "checkupdates indisponível. O banco local do pacman pode estar desatualizado.")
		out, err = queryUpdates(ctx, "/usr/bin/pacman", "-Qu")
	}
	if err != nil {
		return err
	}
	if out == "" {
		fmt.Println("Nenhuma atualização listada.")
	} else {
		fmt.Print(out)
	}
	return nil
}

func javaPlan(args []string) error {
	f := flag.NewFlagSet("java-plan", flag.ContinueOnError)
	file := f.String("file", "", "MRPack local")
	version := f.String("version", "", "versão Minecraft")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || (*file != "" && *version != "") {
		return errors.New("use -file ou -version")
	}
	if *file != "" {
		if os.Geteuid() == 0 {
			return errors.New("analise o pacote sem sudo")
		}
		plan, err := instances.PackJava(*file)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(plan)
	}
	return json.NewEncoder(os.Stdout).Encode(instances.PlanJava(*version))
}
