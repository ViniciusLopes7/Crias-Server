package main

import (
	"encoding/json"
	"errors"
	"flag"
	"os"
	"strconv"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func configuration(action string, args []string) error {
	if action == "hardware-report" {
		if len(args) != 0 {
			return errors.New("use hardware-report sem argumentos")
		}
		h, e := instances.DetectHardware()
		if e != nil {
			return e
		}
		return json.NewEncoder(os.Stdout).Encode(h)
	}
	f := flag.NewFlagSet(action, flag.ContinueOnError)
	var q gameadmin.Edit
	f.StringVar(&q.Dir, "dir", "", "pasta absoluta do jogo")
	f.StringVar(&q.Target, "target", "", "minecraft, terraria ou voice")
	f.StringVar(&q.Confirm, "confirm", "", "código da prévia")
	if action == "config-undo" {
		f.StringVar(&q.Undo, "undo", "", "referência da cópia")
	} else if action != "game-tune" {
		f.StringVar(&q.Key, "key", "", "campo")
		f.StringVar(&q.Value, "value", "", "novo valor")
	}
	if e := f.Parse(args); e != nil {
		return e
	}
	if os.Geteuid() == 0 || f.NArg() != 0 || action == "config-undo" && q.Undo == "" {
		return errors.New("use sem sudo e confira os parâmetros")
	}
	if action == "game-tune" {
		h, e := instances.DetectHardware()
		if e != nil {
			return e
		}
		switch q.Target {
		case "minecraft":
			q.Fields = map[string]string{"max-players": strconv.Itoa(h.MinecraftPlayers), "view-distance": strconv.Itoa(h.ViewDistance), "simulation-distance": strconv.Itoa(h.SimulationDistance)}
		case "terraria":
			q.Fields = map[string]string{"maxplayers": strconv.Itoa(h.TerrariaPlayers), "npcstream": strconv.Itoa(h.TerrariaNPCStream)}
		default:
			return errors.New("use -target minecraft ou terraria")
		}
	}
	r, e := q.Run()
	if e == nil || r.Applied {
		if err := json.NewEncoder(os.Stdout).Encode(r); err != nil {
			return err
		}
	}
	return e
}
