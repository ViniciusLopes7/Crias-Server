package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/rcon"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/worldzip"
)

func backupCommand(action string, args []string) error {
	fs := flag.NewFlagSet(action, flag.ContinueOnError)
	var b rcon.Backup
	var every time.Duration
	fs.StringVar(&b.Dir, "dir", "", "diretório absoluto do jogo")
	tt := action == "terraria-backup"
	var noMods bool
	if tt {
		fs.BoolVar(&noMods, "no-mods", false, "omitir Mods do tModLoader")
	} else {
		fs.IntVar(&b.Port, "port", 0, "porta RCON")
	}
	recovery := action == "backup-resume"
	if !recovery {
		fs.StringVar(&b.Output, "output", "", "diretório privado existente")
		fs.IntVar(&b.Keep, "keep", 7, "quantidade de cópias por mundo")
		fs.DurationVar(&every, "every", 0, "intervalo entre cópias, mínimo 1m")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || !tt && b.Port == 0 || b.Dir == "" || !recovery && b.Output == "" || every != 0 && every < time.Minute {
		return errors.New("confira diretórios, porta RCON e intervalo")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer cancel()
	for {
		var err error
		if tt {
			var plan gameadmin.TerrariaPlan
			plan, err = gameadmin.TerrariaBackup(ctx, b.Dir, b.Output, b.Keep, noMods)
			if plan.Archive != "" {
				if e := json.NewEncoder(os.Stdout).Encode(plan); e != nil {
					return e
				}
			}
		} else {
			var result string
			result, err = b.Run(ctx, recovery)
			if result != "" {
				fmt.Println(result)
			}
		}
		if err != nil || every == 0 {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(every):
		}
	}
}

func restoreCommand(action string, args []string) error {
	fs := flag.NewFlagSet(action, flag.ContinueOnError)
	file := fs.String("file", "", "ZIP do mundo")
	var world string
	if action == "terraria-restore" {
		fs.StringVar(&world, "mode", "", "vanilla ou tml")
	} else {
		fs.StringVar(&world, "world", "", "nome do mundo")
	}
	hash := fs.String("sha256", "", "SHA-256 esperado")
	dest := fs.String("output", "", "pasta nova absoluta")
	apply := fs.Bool("apply", false, "publicar cópia revisada")
	if e := fs.Parse(args); e != nil {
		return e
	}
	if fs.NArg() != 0 || *file == "" {
		return errors.New("informe -file, -world, -sha256 e -output")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer cancel()
	layout := worldzip.Layout{World: world}
	if action == "terraria-restore" {
		if world != "vanilla" && world != "tml" {
			return errors.New("use -mode vanilla ou tml")
		}
		layout = worldzip.Layout{Terraria: true, Modded: world == "tml", IncludeMods: true}
	}
	r, e := layout.Restore(ctx, *file, *hash, *dest, *apply)
	if e == nil || r.Published {
		fmt.Printf("mundo=%s arquivos=%d bytes=%d publicado=%t destino=%q\n", world, r.Files, r.Bytes, r.Published, *dest)
	}
	return e
}
