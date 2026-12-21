package main

import (
	"encoding/json"
	"errors"
	"flag"
	"net"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"golang.org/x/term"
)

// Optional equivalents of legacy interactive tools. Never elevate or run
// an editor as root. Integrated listing and scoped edits do not require them.
func extraTools(action string, args []string) error {
	if action == "setup-files" {
		if len(args) != 1 || args[0] != "-apply" || os.Geteuid() != 0 {
			return errors.New("setup-files -apply requer administrador no Arch")
		}
		if _, e := os.Stat("/etc/arch-release"); e != nil {
			return e
		}
		return installMissing(plan{Packages: []string{"mc"}}, runHost)
	}
	fs := flag.NewFlagSet(action, flag.ContinueOnError)
	dir := fs.String("dir", "", "pasta do jogo")
	game, area := "minecraft", "config"
	if action == "files-open" {
		fs.StringVar(&game, "game", "", "jogo")
		fs.StringVar(&area, "area", "root", "pasta inicial")
	}
	if e := fs.Parse(args); e != nil {
		return e
	}
	if fs.NArg() != 0 || os.Geteuid() == 0 {
		return errors.New("execute como usuário do jogo, sem sudo")
	}
	if action == "voice-network" {
		voice, e := gameadmin.Voice(*dir, os.DirFS("/proc"))
		if e != nil {
			return e
		}
		var ips []string
		if iface, e := net.InterfaceByName("tailscale0"); e == nil {
			addresses, e := iface.Addrs()
			if e != nil {
				return e
			}
			for _, a := range addresses {
				ips = append(ips, a.String())
			}
		}
		return json.NewEncoder(os.Stdout).Encode(struct {
			Voice      gameadmin.VoiceReport
			Tailscale0 []string
			Check      string
		}{voice, ips, "Confira UDP na interface privada e teste /voicechat test no jogo. Nenhuma regra foi alterada."})
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("terminal interativo obrigatório")
	}
	path, e := gameadmin.Area(*dir, game, area)
	if e != nil {
		return e
	}
	cmd := exec.Command("/usr/bin/mc", "-u", path)
	if action == "voice-edit" {
		path = filepath.Join(path, "voicechat")
		if e = safefs.SafeDir(path, false); e != nil {
			return e
		}
		conf := filepath.Join(path, "voicechat-server.properties")
		if _, e = safefs.Local(conf, 1<<20); e != nil {
			return e
		}
		cmd = exec.Command("/usr/bin/nano", "--", conf)
	}
	cmd.Dir = path
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func monitorTool(args []string) error {
	if os.Geteuid() == 0 || !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("terminal sem sudo obrigatório")
	}
	var cmd *exec.Cmd
	switch {
	case len(args) == 1 && (args[0] == "cpu" || args[0] == "net"):
		tool := "/usr/bin/btop"
		if _, e := os.Stat(tool); os.IsNotExist(e) {
			tool = "/usr/bin/htop"
			if args[0] == "net" {
				tool = "/usr/bin/iotop-c"
			}
		}
		cmd = exec.Command(tool)
	case len(args) == 2 && args[0] == "disk" && filepath.IsAbs(args[1]):
		if e := safefs.SafeDir(args[1], false); e != nil {
			return e
		}
		cmd = exec.Command("/usr/bin/ncdu", "-r", args[1])
	default:
		return errors.New("use monitor cpu, net ou disk DIR")
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
