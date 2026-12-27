package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	fleetops "github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/provision"
)

type setupOptions struct {
	start, deps, accept bool
	confirm             string
}
type setupPlan struct {
	Server                     fleetops.InstallReport
	Hardware                   instances.Hardware
	Host                       plan
	MRPack                     string `json:",omitempty"`
	InstallDependencies, Start bool
	EULA                       string `json:",omitempty"`
	JavaAvailable              *bool  `json:",omitempty"`
	JavaPath                   string `json:",omitempty"`
	Network                    string
}
type setupResult struct {
	setupPlan
	Confirm string `json:",omitempty"`
	Next    []string
	Ready   bool
}

type gameInstaller func(fleetops.GameSpec, string, bool) (fleetops.InstallReport, error)

func setupGame(s fleetops.GameSpec, h instances.Hardware, pack, hash string, o setupOptions, install gameInstaller, out io.Writer) error {
	applying := o.confirm != ""
	if o.accept && (!applying || s.Game != "minecraft") {
		return errors.New("-accept-eula somente na confirmação do Minecraft")
	}
	if applying && s.Game == "minecraft" && !o.accept {
		return errors.New("leia https://aka.ms/MinecraftEULA e confirme com -accept-eula")
	}
	if pack != "" && s.InstallerVersion == "" {
		review, err := instances.Review(instances.Server{}, pack, "", false)
		if err != nil {
			return err
		}
		s.InstallerVersion = review.InstallerVersion
		if hash == "" {
			hash = review.Hash
		}
	}
	if pack == "" && s.File == "" && s.Game == "minecraft" && s.Loader != "" && s.LoaderVersion == "" {
		if s.InstallerVersion != "" {
			return errors.New("informe -loader-version com -installer-version")
		}
		if err := fleetops.ResolveBase(context.Background(), &s); err != nil {
			return err
		}
	}
	port := s.Port
	if port == 0 {
		port = 7777
		if s.Game == "minecraft" {
			port = 25565
		}
	}
	if busy, err := gameadmin.Listening(os.DirFS("/proc"), port); err != nil {
		return err
	} else if busy {
		return fmt.Errorf("porta TCP %d em uso, escolha outra com -port", port)
	}
	if applying {
		s = s.WithDownloadReuse()
	}
	r, err := install(s, hash, false)
	if err != nil {
		return err
	}
	host, err := dependencies([]string{"-game", r.Game, "-version", r.Version})
	if err != nil {
		return err
	}
	host.Inventory = "indisponível"
	if _, err = os.Stat("/etc/arch-release"); err == nil {
		inventory, err := runHost(false, pacman, "-Qq")
		if err != nil {
			return fmt.Errorf("inventário do Arch: %w", err)
		}
		if strings.TrimSpace(inventory) == "" {
			return errors.New("inventário do Arch vazio")
		}
		host.inventory(inventory)
	} else if o.deps {
		return errors.New("-install-deps requer Arch Linux")
	}
	p := setupPlan{Server: r, Hardware: h, Host: host, MRPack: pack, InstallDependencies: o.deps, Start: o.start, Network: "Terraria pode escutar em todas as interfaces, senha em config/serverconfig.txt"}
	if r.Game == "minecraft" {
		for _, key := range []string{"JAVA_TOOL_OPTIONS", "JDK_JAVA_OPTIONS", "_JAVA_OPTIONS"} {
			if strings.TrimSpace(os.Getenv(key)) != "" {
				return fmt.Errorf("remova %s antes de instalar", key)
			}
		}
		runtime := instances.PlanJava(r.Version).LocalRuntime()
		available := runtime != nil
		if available {
			p.JavaPath = runtime.Path
		}
		p.JavaAvailable = &available
		p.EULA = "https://aka.ms/MinecraftEULA"
		p.Network = "127.0.0.1"
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	token := fmt.Sprintf("%x", sha256.Sum256(data))
	result := setupResult{setupPlan: p, Confirm: token, Next: []string{"-confirm", token}}
	if p.EULA != "" {
		result.Next = append(result.Next, "-accept-eula")
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if !applying {
		return enc.Encode(result)
	}
	if o.confirm != token {
		return errors.New("plano divergente, repita a prévia sem -confirm e sem -accept-eula")
	}
	if o.deps && len(host.Missing) > 0 {
		if err = installMissing(host, setupHost(host.Missing, runHost)); err != nil {
			return err
		}
	}
	if r.Game == "minecraft" {
		runtime := instances.PlanJava(r.Version).LocalRuntime()
		if runtime == nil {
			return fmt.Errorf("instale OpenJDK %d ou refaça a prévia com -install-deps no Arch", r.Java)
		}
		p.JavaPath = runtime.Path
	}
	if p.JavaAvailable != nil {
		*p.JavaAvailable = true
	}
	s.AcceptEULA = o.accept
	s.SHA256 = r.SHA256
	if r.Pack != nil {
		hash = r.Pack.SHA256
	}
	published, err := install(s, hash, true)
	if !published.Applied {
		if err == nil {
			return errors.New("instalação sem confirmação de publicação")
		}
		return err
	}
	if o.deps {
		result.Host.Missing = []string{}
	}
	result.Server = published
	result.Confirm = ""
	result.Next = []string{r.Game + "-launch", "-dir", r.Output, "-exec"}
	if err == nil {
		check := gameadmin.TerrariaLaunch
		if r.Game == "minecraft" {
			check = gameadmin.MinecraftLaunch
		}
		_, err = check(r.Output, os.DirFS("/proc"))
	}
	result.Ready = err == nil
	err = errors.Join(err, enc.Encode(result))
	if err != nil {
		return fmt.Errorf("servidor publicado em %q, confira antes de iniciar e não reinstale: %w", r.Output, err)
	}
	if o.start {
		return launchGame(result.Next[0], result.Next[1:])
	}
	return nil
}

// Only the reviewed pacman transaction runs as root. Keep the controller,
// package parsing, game installers and server under the invoking account.
func setupHost(missing []string, run hostCommand) hostCommand {
	return func(interactive bool, program string, args ...string) (string, error) {
		if !interactive {
			return run(false, program, args...)
		}
		if program != pacman || !slices.Equal(args, append([]string{"-S", "--needed"}, missing...)) {
			return "", errors.New("pacotes mudaram, refaça a prévia")
		}
		return run(true, "/usr/bin/sudo", append([]string{"--", pacman}, args...)...)
	}
}
