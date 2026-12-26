package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	fleetops "github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/provision"
	"golang.org/x/sys/unix"
)

func modrinth(args []string) error {
	if len(args) == 0 {
		return errors.New("use modrinth search, versions ou fetch")
	}
	f := flag.NewFlagSet("modrinth", flag.ContinueOnError)
	var q fleetops.PackQuery
	var query, out string
	switch args[0] {
	case "search":
		f.StringVar(&query, "query", "", "nome do modpack")
	case "versions", "fetch":
		f.StringVar(&q.Project, "project", "", "slug ou ID")
		f.StringVar(&q.Minecraft, "minecraft", "", "versão do jogo")
		f.StringVar(&q.Loader, "loader", "", "loader")
		if args[0] == "fetch" {
			f.StringVar(&q.Version, "version", "", "ID ou número da versão")
			f.StringVar(&out, "output", "", "novo arquivo .mrpack")
		}
	default:
		return errors.New("ação Modrinth inválida")
	}
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return errors.New("argumentos inesperados")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	enc := json.NewEncoder(os.Stdout)
	switch args[0] {
	case "search":
		hits, err := fleetops.SearchPacks(ctx, query)
		if err != nil {
			return err
		}
		return enc.Encode(hits)
	case "versions":
		versions, err := fleetops.PackVersions(ctx, q)
		if err != nil {
			return err
		}
		for i := range versions {
			versions[i].Files = nil
		}
		return enc.Encode(versions)
	}
	if out == "" || os.Geteuid() == 0 || os.Getuid() != os.Geteuid() {
		return errors.New("use -output com um caminho novo, sem sudo")
	}
	if _, err := os.Lstat(out); err == nil {
		return os.ErrExist
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	r, data, err := fleetops.FetchPack(ctx, q)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(out), ".mrpack-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err = errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	if err = unix.Renameat2(unix.AT_FDCWD, tmp.Name(), unix.AT_FDCWD, out, unix.RENAME_NOREPLACE); err != nil {
		return err
	}
	return enc.Encode(map[string]string{"id": r.ID, "version": r.Number, "sha256": fmt.Sprintf("%x", sha256.Sum256(data))})
}

// minecraftStage is the unprivileged bridge for the existing Arch stack installer.
// It never writes into an existing installation.
func minecraftStage(args []string) error {
	if os.Geteuid() == 0 || os.Getuid() != os.Geteuid() {
		return errors.New("execute como usuário do jogo")
	}
	f := flag.NewFlagSet("minecraft-stage", flag.ContinueOnError)
	file := f.String("mrpack", "", "pacote local")
	s := fleetops.GameSpec{Game: "minecraft"}
	f.StringVar(&s.Output, "output", "", "pasta nova")
	f.StringVar(&s.Version, "minecraft", "", "versão do jogo")
	f.StringVar(&s.Loader, "loader", "", "loader")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || s.Output == "" || (*file != "" && (s.Loader != "" || s.Version != "")) {
		return errors.New("confira os parâmetros da instalação")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 24*time.Hour)
	defer cancel()
	h, err := instances.DetectHardware()
	if err != nil {
		return err
	}
	var digest string
	if *file != "" {
		p, e := instances.Review(instances.Server{}, *file, "", false)
		if e != nil {
			return e
		}
		digest = p.Hash
		s.InstallerVersion = p.InstallerVersion
	} else if err = fleetops.ResolveBase(ctx, &s); err != nil {
		return err
	}
	install := func(apply bool) (fleetops.InstallReport, error) {
		if *file != "" {
			return fleetops.InstallPack(ctx, s, h, *file, digest, false, apply)
		}
		return fleetops.InstallOfficial(ctx, s, h, apply)
	}
	preview, err := install(false)
	if err != nil {
		return err
	}
	s.SHA256 = preview.SHA256
	r, err := install(true)
	if err != nil {
		return err
	}
	jar := "server.jar"
	if r.Loader == "quilt" {
		jar = "quilt-server-launch.jar"
	}
	deps := map[string]string{"minecraft": r.Version}
	if r.Loader != "" {
		key := r.Loader
		if key == "fabric" || key == "quilt" {
			key += "-loader"
		}
		deps[key] = r.LoaderVersion
	}
	state, err := json.Marshal(map[string]any{"schema": 1, "dependencies": deps, "server-file": map[string]string{"path": jar}})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.Output, "packstate.json"), state, 0600)
}
