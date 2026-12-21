package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/systembus"
)

// The traditional units installed by the project have fixed paths and no
// explicit CPUQuota. Do not relax the checks for Minecraft instance units.
func traditionalTarget(game string, mb int) (systembus.Target, error) {
	var t systembus.Target
	launcher := map[string]string{"minecraft": "start-server.sh", "terraria": "start-terraria.sh"}[game]
	if launcher == "" || mb < 0 || mb > 2097152 {
		return t, errors.New("jogo ou memória inválida")
	}
	dir := "/opt/" + game + "-server"
	return systembus.Target{Unit: game + ".service", User: game, Directory: dir, Args: []string{dir + "/" + launcher}, MemoryBytes: uint64(mb) << 20, CPUQuotaUSec: ^uint64(0)}, nil
}

func traditional(args []string) error {
	f := flag.NewFlagSet("game-service", flag.ContinueOnError)
	native := f.Bool("native", false, "unidade Terraria com inicializador Go")
	game := f.String("game", "", "minecraft ou terraria")
	action := f.String("action", "check", "check, start, stop ou restart")
	memory := f.Int("memory", 0, "MemoryMax previsto em MiB")
	confirm := f.String("confirm", "", "nome completo da unidade")
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 || (*action != "stop" && *memory < 1) {
		return errors.New("confira -memory em MiB e os argumentos")
	}
	t, e := traditionalTarget(*game, *memory)
	if e != nil {
		return e
	}
	if *native {
		if *game != "terraria" {
			return errors.New("-native requer Terraria")
		}
		t.Args = []string{"/usr/local/bin/crias-hubctl", "terraria-launch", "-dir", t.Directory, "-exec"}
	}
	ctx := context.Background()
	if *action == "check" {
		if e = systembus.Check(ctx, t); e != nil {
			return e
		}
		fmt.Println("Unidade compatível", t.Unit)
		return nil
	}
	if (*action != "start" && *action != "restart" && *action != "stop") || *confirm != t.Unit {
		return errors.New("confirme a unidade exata com -confirm")
	}
	if *action != "stop" {
		other := "minecraft.service"
		if *game == "minecraft" {
			other = "terraria.service"
		}
		rows, e := systembus.Units(ctx, []string{other})
		if e != nil {
			return e
		}
		if rows[0].Load != "not-found" && rows[0].Active != "inactive" && rows[0].Active != "failed" {
			return fmt.Errorf("confira serviço conflitante %s antes de continuar", other)
		}
	}
	result, e := systembus.Control(ctx, t, *action)
	if e != nil {
		return e
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}

func terrariaTimers(args []string) error {
	f := flag.NewFlagSet("terraria-timer", flag.ContinueOnError)
	out := f.String("output", "", "nova pasta absoluta")
	minutes := f.Int("minutes", 360, "intervalo em minutos")
	keep := f.Int("keep", 7, "cópias por modo")
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 || !filepath.IsAbs(*out) || *minutes < 1 || *minutes > 10080 || *keep < 1 || *keep > 365 {
		return errors.New("confira destino, intervalo e retenção")
	}
	return stageFiles(filepath.Clean(*out), 1, map[string]string{
		"crias-terraria-backup.service": fmt.Sprintf(`[Unit]
Description=Backup Terraria e tModLoader
Requisite=terraria.service
After=terraria.service

[Service]
Type=oneshot
User=terraria
Group=terraria
StateDirectory=crias-terraria-backups
StateDirectoryMode=0700
UMask=0077
ExecStart=/usr/local/bin/crias-hubctl terraria-backup -dir /opt/terraria-server -output /var/lib/crias-terraria-backups -keep %d
TimeoutStartSec=30min
PrivateTmp=yes
ProtectSystem=strict
ProtectHome=yes
NoNewPrivileges=yes
PrivateDevices=yes
`, *keep),
		"crias-terraria-backup.timer": fmt.Sprintf(`[Unit]
Description=Backup periódico Terraria
PartOf=terraria.service
After=terraria.service

[Timer]
OnActiveSec=%dmin
OnUnitInactiveSec=%dmin
AccuracySec=10s

[Install]
WantedBy=terraria.service
`, *minutes, *minutes),
	})
}

func launchTerraria(args []string) error {
	f := flag.NewFlagSet("terraria-launch", flag.ContinueOnError)
	dir := f.String("dir", "", "diretório absoluto do servidor")
	run := f.Bool("exec", false, "substituir o processo pelo servidor")
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 || os.Geteuid() == 0 || os.Getuid() != os.Geteuid() {
		return errors.New("execute como usuário do Terraria, sem sudo")
	}
	l, e := gameadmin.TerrariaLaunch(*dir, os.DirFS("/proc"))
	if e != nil {
		return e
	}
	if !*run {
		return json.NewEncoder(os.Stdout).Encode(l)
	}
	if e = os.Chdir(l.Directory); e != nil {
		return e
	}
	return syscall.Exec(l.Args[0], l.Args, os.Environ())
}
