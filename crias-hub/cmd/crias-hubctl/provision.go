package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	fleetops "github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/provision"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"golang.org/x/sys/unix"
)

func provision(args []string) error { return provisionMode(args, "provision") }
func provisionMode(args []string, action string) error {
	f := flag.NewFlagSet(action, flag.ContinueOnError)
	output := f.String("output", "", "nova pasta absoluta")
	var confirm, version string
	if action == "provision-doctor" {
		f.StringVar(&version, "version", "", "versão Minecraft do perfil")
	}
	if action == "provision-sync" {
		f.StringVar(&confirm, "confirm", "", "token da revisão")
	}
	var budget instances.Budget
	var minutes, keep int
	if action == "backup-timers" {
		f.IntVar(&minutes, "minutes", 360, "intervalo em minutos")
		f.IntVar(&keep, "keep", 7, "cópias por mundo")
	} else {
		f.IntVar(&budget.Memory, "memory", 0, "RAM disponível em MiB")
		f.IntVar(&budget.CPU, "cpu", 0, "CPU disponível em % de um núcleo")
		f.IntVar(&budget.FreeDisk, "disk", 0, "disco disponível em MiB")
	}
	if err := f.Parse(args); err != nil {
		return err
	}
	if action == "provision-doctor" {
		if !filepath.IsAbs(*output) || f.NArg() != 0 || budget != (instances.Budget{}) {
			return errors.New("use provision-doctor -output DIR [-version V]")
		}
		var expected int
		if version != "" {
			n, err := instances.RecommendedJava(version)
			if err != nil {
				return err
			}
			expected = n
		}
		d, err := fleetops.Doctor(filepath.Clean(*output), expected)
		if err != nil {
			return err
		}
		if err = json.NewEncoder(os.Stdout).Encode(d); err != nil {
			return err
		}
		if len(d.Errors) > 0 {
			return errors.New("diagnóstico com pendências")
		}
		return nil
	}
	if action == "provision-check" {
		if !filepath.IsAbs(*output) || f.NArg() != 0 || f.NFlag() != 1 {
			return errors.New("use provision-check -output DIR")
		}
		r, e := fleetops.Sync(filepath.Clean(*output), nil, budget, "")
		if e != nil {
			return e
		}
		return printReview(r)
	}
	if !filepath.IsAbs(*output) || f.NArg() < 1 || f.NArg() > 64 {
		return errors.New("informe -output absoluto e de 1 a 64 arquivos JSON")
	}
	servers, err := readProfiles(f.Args())
	if err != nil {
		return err
	}
	dest := filepath.Clean(*output)
	if action == "provision-sync" {
		r, e := fleetops.Sync(dest, servers, budget, confirm)
		if e != nil {
			return e
		}
		if confirm != "" {
			fmt.Println("Sincronização concluída.")
			return nil
		}
		return printReview(r)
	}
	if action == "provision-apply" {
		return applyFleet(dest, servers, budget)
	}
	var files map[string]string
	if action == "backup-timers" {
		files, err = instances.BackupFiles(servers, minutes, keep)
	} else {
		files, err = instances.ProvisionFiles(servers, budget)
	}
	if err != nil {
		return err
	}
	return stageFiles(dest, len(servers), files)
}
func stageFiles(dest string, count int, files map[string]string) error {
	var err error
	parent := filepath.Dir(dest)
	if err = safefs.SafeDir(parent, false); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".provision-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for name, data := range files {
		path := filepath.Join(stage, name)
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		if err = os.WriteFile(path, []byte(data), 0600); err != nil {
			return err
		}
	}
	id, err := treeID(stage, true)
	if err != nil {
		return err
	}
	if err = unix.Renameat2(unix.AT_FDCWD, stage, unix.AT_FDCWD, dest, unix.RENAME_NOREPLACE); err != nil {
		return err
	}
	if err = safefs.SyncDir(parent); err != nil {
		return err
	}
	fmt.Printf("instâncias=%d arquivos=%d imagem=%s destino=%s\n", count, len(files), id, dest)
	return nil
}

func applyFleet(root string, servers []instances.Server, budget instances.Budget) error {
	summary, err := fleetops.Apply(root, servers, budget, nil)
	if err != nil {
		return err
	}
	if summary.Added == 0 {
		fmt.Println("plano já registrado")
	} else {
		fmt.Printf("adicionadas=%d preservadas=%d destino=%s\n", summary.Added, summary.Preserved, root)
	}
	return nil
}

func printReview(r fleetops.Report) error {
	if err := json.NewEncoder(os.Stdout).Encode(r); err != nil {
		return err
	}
	if len(r.Unsafe) > 0 {
		return errors.New("permissões inseguras")
	}
	if len(r.Conflicts) > 0 {
		return errors.New("edição manual detectada")
	}
	return nil
}

func readProfiles(files []string) ([]instances.Server, error) {
	var servers []instances.Server
	for _, file := range files {
		raw, err := safefs.Local(file, 64<<10)
		if err != nil {
			return nil, err
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		var s instances.Server
		if err = dec.Decode(&s); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if dec.Decode(new(any)) != io.EOF {
			return nil, fmt.Errorf("%s: conteúdo excedente", file)
		}
		servers = append(servers, s)
	}
	return servers, nil
}
func serviceCheck(args []string) error {
	if len(args) != 1 {
		return errors.New("use service-check PERFIL.json")
	}
	servers, err := readProfiles(args)
	if err != nil {
		return err
	}
	if err = instances.CheckService(context.Background(), servers[0]); err != nil {
		return err
	}
	fmt.Println("Unidade compatível com o perfil", servers[0].Unit())
	return nil
}

func gameInstall(args []string) error {
	if os.Geteuid() == 0 || os.Getuid() != os.Geteuid() {
		return errors.New("instale como usuário do jogo, sem sudo")
	}
	var s fleetops.GameSpec
	f := flag.NewFlagSet("game-install", flag.ContinueOnError)
	f.StringVar(&s.Game, "game", "", "minecraft ou terraria")
	f.StringVar(&s.Version, "version", "", "versão Minecraft")
	pack := f.String("mrpack", "", "pacote Modrinth local para servidor")
	packHash := f.String("pack-sha256", "", "SHA-256 do MRPack revisado")
	optional := f.Bool("include-optional", false, "incluir downloads opcionais de servidor")
	official := f.Bool("official", false, "baixar distribuição oficial")
	f.StringVar(&s.Loader, "loader", "", "fabric, quilt, forge ou neoforge")
	f.StringVar(&s.LoaderVersion, "loader-version", "", "versão do loader")
	f.StringVar(&s.InstallerVersion, "installer-version", "", "versão do instalador Fabric ou Quilt")
	f.StringVar(&s.Build, "build", "", "build oficial do Terraria")
	f.StringVar(&s.File, "file", "", "JAR Minecraft ou ZIP Terraria")
	f.StringVar(&s.SHA256, "sha256", "", "SHA-256 esperado")
	f.StringVar(&s.Output, "output", "", "pasta nova")
	f.IntVar(&s.Port, "port", 0, "porta TCP")
	apply := f.Bool("apply", false, "publicar instalação")
	if e := f.Parse(args); e != nil {
		return e
	}
	if *pack != "" {
		if *official || s.File != "" {
			return errors.New("-mrpack substitui -file e -official")
		}
		if (*apply || *packHash != "") && !shaRE.MatchString(*packHash) {
			return errors.New("confira -pack-sha256")
		}
	} else if *packHash != "" || *optional {
		return errors.New("opções exclusivas de -mrpack")
	}
	if f.NArg() != 0 || (*pack == "" && *official == (s.File != "")) || s.Output == "" {
		return errors.New("use apenas uma origem entre -mrpack, -official e -file e informe -output")
	}
	if (*apply || (!*official && *pack == "") || s.SHA256 != "") && !shaRE.MatchString(s.SHA256) {
		return errors.New("informe -sha256 com 64 dígitos hexadecimais minúsculos")
	}
	h, e := instances.DetectHardware()
	if e != nil {
		return e
	}
	var report fleetops.InstallReport
	if *pack != "" {
		report, e = fleetops.InstallPack(context.Background(), s, h, *pack, *packHash, *optional, *apply)
	} else if *official {
		report, e = fleetops.InstallOfficial(context.Background(), s, h, *apply)
	} else {
		report, e = fleetops.InstallVanilla(s, h, *apply)
	}
	if e != nil && !report.Applied {
		return e
	}
	return errors.Join(e, json.NewEncoder(os.Stdout).Encode(report))
}
