package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"golang.org/x/term"
)

func panel(args []string) error {
	f := flag.NewFlagSet("panel", flag.ContinueOnError)
	game := f.String("game", "", "minecraft ou terraria")
	dir := f.String("dir", "", "pasta absoluta do jogo")
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 || (*game != "minecraft" && *game != "terraria") || !filepath.IsAbs(*dir) || *dir == "/" || filepath.Clean(*dir) != *dir || os.Geteuid() == 0 || !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("use terminal sem sudo e confira jogo e pasta")
	}
	in := bufio.NewScanner(os.Stdin)
	ask := askTerminal(in)
	var last string
	for {
		labels := []string{"Saúde TCP", "Arquivos", "Hardware", "Configuração", "Backup", "Desfazer"}
		if *game == "minecraft" {
			labels = append(labels, "Voz", "Chunky")
			if amethystUI() {
				labels = append(labels, "Restaurar ZIP de mundo", "Verificar saúde com RCON")
			}
		} else {
			labels = append(labels, "Iniciar e controlar servidor", "Mods do tModLoader", "Backup automático", "Restaurar ZIP em outra pasta", "Console recente", "Mundo e senha")
		}
		var choice string
		if *game == "terraria" && interactiveMenu() && os.Getenv("HUB_UI") != "classic" {
			title, summary := "Terraria", *dir
			if mode, world, port, players, e := gameadmin.TerrariaOverview(*dir); e == nil {
				if mode == "tml" {
					title += " · tModLoader"
				} else {
					title += " · Oficial"
				}
				summary = fmt.Sprintf("TCP %s · Até %s jogadores · Mundo %s", port, players, world)
			}
			items := numbered(labels...)
			items[6].label = "7  Iniciar e controlar"
			items[9].label = "10  Restaurar ZIP"
			items[9].hint = "Extrair a cópia em outra pasta"
			choice = pickSections(title, summary, items, ask, &last, false, []menuSection{{0, "Servidor e arquivos"}, {6, "Partida e mods"}, {8, "Cópias e mundo"}})
		} else {
			choice = pickFrom(*game, *dir, numbered(labels...), ask, &last)
		}
		if choice == "q" || choice == "" {
			return in.Err()
		}
		if e := panelAction(*game, *dir, choice, ask); e != nil {
			presentError(e)
		}
		if interactiveMenu() && !amethystUI() {
			ask("Enter para voltar")
		}
	}
}
func panelAction(game, dir, choice string, ask func(string) string) error {
	local := []string{"-game", game, "-dir", dir}
	if game == "terraria" {
		switch choice {
		case "7":
			return terrariaSession(dir, ask)
		case "8":
			return modMenu(dir, ask)
		case "9":
			return ttSchedule(dir, ask)
		case "10":
			return restoreTT(dir, ask)
		case "11":
			showConsole(dir)
			return nil
		case "12":
			return worldMenu(dir, ask)
		}
	}
	switch choice {
	case "1":
		if amethystUI() {
			return reportChild("/proc/self/exe", true, append([]string{"health"}, local...)...)
		}
		return gameCommand("health", local)
	case "2":
		area := chooseValue("Arquivos", strings.Fields("root world config mods logs backups"), false, ask)
		if area == "" {
			return nil
		}
		if area == "config" && amethystUI() {
			switch pick("Configuração", dir, numbered("Listar arquivos", "Editar configuração de mods"), ask) {
			case "2":
				return configEditor(dir, game, ask)
			case "":
				return nil
			}
		}
		return reportChild("/proc/self/exe", true, append([]string{"files"}, append(local, "-area", area)...)...)
	case "3":
		return reportChild("/proc/self/exe", true, "hardware-report")
	case "4", "6":
		q := gameadmin.Edit{Dir: dir, Target: game}
		if game == "minecraft" && interactiveMenu() {
			q.Target = chooseValue("Configuração", []string{"minecraft", "voice"}, false, ask)
			if q.Target == "" {
				return nil
			}
		} else if game == "minecraft" && ask("Digite voz para Simple Voice Chat ou Enter para Minecraft") == "voz" {
			q.Target = "voice"
		}
		if choice == "4" {
			fields := map[string]string{"voice": "port, max_voice_distance, whisper_distance", "minecraft": "max-players, view-distance, simulation-distance, difficulty", "terraria": "maxplayers, npcstream"}
			if interactiveMenu() {
				q.Key = chooseValue("Campo", strings.Split(fields[q.Target], ", "), false, ask)
				if q.Key == "" {
					return nil
				}
			} else {
				q.Key = ask(fields[q.Target])
			}
			q.Value = ask("Novo valor")
		} else {
			q.Undo = ask("Referência para desfazer")
			if q.Undo == "" {
				return nil
			}
		}
		r, e := q.Run()
		if e != nil {
			return e
		}
		if reviewInput(ask, fmt.Sprintf("Arquivo %s  Campo %q  Valor %q  Desfazer %q\n", r.File, r.Key, r.Value, q.Undo), "Com o jogo parado, digite APLICAR para confirmar") != "APLICAR" {
			return nil
		}
		q.Confirm = r.Confirm
		r, e = q.Run()
		if r.Applied {
			_ = present("Configuração salva", "Referência para desfazer · "+r.Undo)
		}
		return e
	case "5":
		var out string
		if amethystUI() {
			var err error
			out, err = browse("", "", true, ask)
			if err != nil {
				return err
			}
		} else {
			out = ask("Pasta externa privada existente (0700)")
		}
		if out == "" {
			return nil
		}
		action := "terraria-backup"
		args := []string{"-dir", dir, "-output", out}
		if game == "minecraft" {
			action = "backup"
			port := ask("Porta RCON local")
			if port == "" {
				return nil
			}
			args = append(args, "-port", port)
		}
		if reviewInput(ask, dir+" → "+out, "Retenção de 7 cópias. Digite BACKUP para confirmar") != "BACKUP" {
			return nil
		}
		return reportChild("/proc/self/exe", action == "terraria-backup", append([]string{action}, args...)...)
	case "7":
		if game == "minecraft" {
			return reportChild("/proc/self/exe", true, "voice-status", "-dir", dir)
		}
	case "8":
		if game == "minecraft" {
			port := ask("Porta RCON local")
			if port == "" {
				return nil
			}
			if amethystUI() {
				period := chooseValue("Chunky · intervalo em segundos", []string{"Uma consulta", "5", "10", "15", "20", "30", "60"}, false, ask)
				if period == "" {
					return nil
				}
				if period != "Uma consulta" {
					return chunkyPanel(dir, port, period)
				}
			}
			return reportChild("/proc/self/exe", false, "chunky", "-dir", dir, "-port", port)
		}
	case "9":
		if game == "minecraft" {
			return restoreMinecraft(ask)
		}
	case "10":
		if game == "minecraft" {
			port := ask("Porta RCON local")
			if port == "" {
				return nil
			}
			return reportChild("/proc/self/exe", true, "health", "-game", game, "-dir", dir, "-rcon", port)
		}
	}
	return errors.New("opção inválida")
}
