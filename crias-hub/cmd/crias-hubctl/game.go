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

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/journal"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/rcon"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/systembus"
)

func gameCommand(action string, args []string) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer cancel()
	if action == "service-status" {
		if len(args) != 1 || !journal.GameUnit(args[0]+".service") {
			return errors.New("informe minecraft, minecraft@ID ou terraria")
		}
		rows, e := systembus.Units(ctx, []string{args[0] + ".service"})
		if e != nil {
			return e
		}
		return json.NewEncoder(os.Stdout).Encode(rows[0])
	}
	f := flag.NewFlagSet(action, flag.ContinueOnError)
	dir := f.String("dir", "", "diretório absoluto do servidor")
	var game, area string
	var port, seconds int
	if action == "chunky" {
		f.IntVar(&port, "port", 0, "porta RCON")
		f.IntVar(&seconds, "watch", 0, "intervalo em segundos")
	} else if action != "voice-status" {
		f.StringVar(&game, "game", "", "minecraft ou terraria")
		if action == "files" {
			f.StringVar(&area, "area", "root", "root, mods, config, world, backups ou logs")
		} else {
			f.IntVar(&port, "rcon", 0, "porta RCON opcional")
		}
	}
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 || *dir == "" || os.Geteuid() == 0 {
		return errors.New("use -dir sem sudo e sem argumentos extras")
	}
	switch action {
	case "voice-status":
		report, e := gameadmin.Voice(*dir, os.DirFS("/proc"))
		if e != nil {
			return e
		}
		return json.NewEncoder(os.Stdout).Encode(report)
	case "chunky":
		return rcon.Chunky(ctx, *dir, port, seconds, os.Stdout)
	case "files":
		entries, e := gameadmin.Files(*dir, game, area)
		if e != nil {
			return e
		}
		return json.NewEncoder(os.Stdout).Encode(entries)
	case "health":
		if port != 0 && (game != "minecraft" || port < 1024 || port > 65535) {
			return errors.New("RCON exige Minecraft e porta válida")
		}
		n, e := gameadmin.Port(*dir, game)
		if e != nil {
			return e
		}
		ok, e := gameadmin.Listening(os.DirFS("/proc"), n)
		if e != nil {
			return e
		}
		if !ok {
			return fmt.Errorf("TCP %d sem escuta", n)
		}
		if port != 0 {
			if e = rcon.Probe(ctx, *dir, port); e != nil {
				return fmt.Errorf("TCP %d em escuta, RCON: %w", n, e)
			}
			fmt.Printf("TCP %d em escuta, RCON respondeu\n", n)
		} else {
			fmt.Printf("TCP %d em escuta, somente porta verificada\n", n)
		}
		return nil
	}
	return errors.New("operação desconhecida")
}
