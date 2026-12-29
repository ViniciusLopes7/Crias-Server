package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/hubversion"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/journal"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/rcon"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"golang.org/x/term"
)

const storage = ".crias-hub"

var managed = regexp.MustCompile("^\\.crias-hub/([a-f0-9]{64})\\.([a-f0-9]{64}|none)$")

func verify(path, id string) (string, error) {
	b, err := safefs.Local(path, maxBinary)
	if err != nil {
		return "", err
	}
	if sum(b) != id {
		return "", errors.New("imagem danificada")
	}
	return inspect(b)
}

// A single relative symlink records both revisions, including after interruption.

func activate(store, dst, id, previous string, data []byte, replace bool) error {
	stage, err := os.MkdirTemp(store, "stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	image := filepath.Join(store, id)
	if data != nil {
		f, err := os.OpenFile(filepath.Join(stage, "image"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0500)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		if err == nil {
			err = f.Sync()
		}
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		if err = os.Rename(f.Name(), image); err != nil {
			return err
		}
	}
	if _, err = verify(image, id); err != nil {
		return err
	}
	alias := id + "." + previous
	target := filepath.Join(store, alias)
	// Refresh the alias even if a previous copy of this version was damaged.
	stagedAlias := filepath.Join(stage, "alias")
	if err = os.Link(image, stagedAlias); err != nil {
		return err
	}
	if err = os.Rename(stagedAlias, target); err != nil {
		return err
	}
	if _, err = verify(target, id); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, target, "--version").Output()
	if err != nil || !strings.HasPrefix(string(out), binary+" ") {
		return errors.New("falha no teste de versão")
	}
	if err = safefs.SyncDir(store); err != nil {
		return err
	}
	link := filepath.Join(stage, "next")
	if err = os.Symlink(filepath.Join(storage, alias), link); err != nil {
		return err
	}
	if replace {
		err = os.Rename(link, dst)
	} else {
		err = os.Link(link, dst)
	}
	if err != nil {
		return err
	}
	return safefs.SyncDir(filepath.Dir(dst))
}

func run(args []string) error {
	const usage = "crias-hubctl welcome [-root DIR] [-guided]\ncrias-hubctl quick-pack -file ZIP -output crias-install\ncrias-hubctl host-deploy -sha256 HASH -confirm TOKEN < ARQUIVO.zip\ncrias-hubctl host-start -confirm TOKEN < PERFIL.json\ncrias-hubctl host-unit [-resume] [-confirm TOKEN] < PERFIL.json\ncrias-hubctl setup [opções de game-install] [-install-deps] [-start] [-confirm TOKEN -accept-eula]\ncrias-hubctl game-install -game minecraft -mrpack PACOTE [-installer-version V] [-include-optional] -output NOVA_PASTA [-port N] [-pack-sha256 HASH -sha256 HASH_BASE -apply]\ncrias-hubctl game-install -game minecraft|terraria [-version V] (-file PACOTE | -official [-build N] [-loader NOME -loader-version V [-installer-version V]]) [-sha256 HASH] -output NOVA_PASTA [-port N] [-apply]\ncrias-hubctl minecraft-launch -dir DIR [-exec]\ncrias-hubctl terraria-launch -dir DIR [-exec]\ncrias-hubctl monitor cpu|net|disk DIR\ncrias-hubctl game-tune -dir DIR -target minecraft|terraria [-confirm CODIGO]\ncrias-hubctl setup-files -apply\ncrias-hubctl files-open -game minecraft|terraria -dir DIR [-area root|world|mods|config|backups|logs]\ncrias-hubctl voice-network|voice-edit -dir DIR\ncrias-hubctl arch-validate\ncrias-hubctl panel -game minecraft|terraria -dir DIR\ncrias-hubctl game-service -game minecraft|terraria -action check|start|stop|restart [-memory MiB] [-confirm UNIDADE]\ncrias-hubctl terraria-timer -output NOVA_PASTA [-minutes 360] [-keep 7]\ncrias-hubctl terraria-backup -dir DIR -output DIR [-keep N] [-no-mods] [-every 6h]\ncrias-hubctl terraria-restore -file ZIP -mode vanilla|tml -sha256 HASH -output NOVA_PASTA [-apply]\ncrias-hubctl host-audit [-json]\ncrias-hubctl host-clean [-bluetooth] [-audio] [-printing] [-confirm TOKEN]\ncrias-hubctl host-zram [-remove] [-confirm TOKEN]\ncrias-hubctl host-tuning [-profile eco|balanced|performance | -cpu GOVERNADOR] [-disk DISCO] [-zram] [-rollback] [-confirm TOKEN]\ncrias-hubctl hardware-report\ncrias-hubctl config-set -target minecraft|terraria|voice -dir DIR -key CAMPO -value VALOR [-confirm CODIGO]\ncrias-hubctl config-undo -target minecraft|terraria|voice -dir DIR -undo REF [-confirm CODIGO]\ncrias-hubctl voice-status -dir DIR\ncrias-hubctl health -game minecraft|terraria -dir DIR [-rcon PORTA]\ncrias-hubctl files -game minecraft|terraria -dir DIR [-area root|mods|config|world|backups|logs]\ncrias-hubctl chunky -dir DIR -port PORTA [-watch SEGUNDOS]\ncrias-hubctl service-status minecraft|minecraft@ID|terraria\ncrias-hubctl service-check PERFIL.json\ncrias-hubctl backup-timers -output NOVA_PASTA [-minutes 360] [-keep 7] PERFIL.json ...\ncrias-hubctl backup-restore -file ZIP -world NOME -sha256 HASH -output NOVA_PASTA [-apply]\ncrias-hubctl backup -dir DIR -port PORTA -output DIR [-keep N] [-every 6h]\ncrias-hubctl backup-resume -dir DIR -port PORTA\ncrias-hubctl console|setup-console -dir DIR -port PORTA (setup exige -apply)\ncrias-hubctl logs minecraft|minecraft@ID|terraria [recent|boot|alerts|follow]\ncrias-hubctl install|update|check|status|rollback|adopt [-prefix DIR] [-file BIN] [-release COMMIT] [-sha256 HASH]\ncrias-hubctl provision|provision-apply -output DIR -memory MiB -cpu PCT -disk MiB SERVIDOR.json ...\ncrias-hubctl provision-doctor -output DIR [-version 1.20.1]\ncrias-hubctl provision-check -output DIR\ncrias-hubctl provision-sync -output DIR -memory MiB -cpu PCT -disk MiB [-confirm TOKEN] SERVIDOR.json ...\ncrias-hubctl modrinth search -query TEXTO\ncrias-hubctl modrinth versions|fetch -project SLUG [-version ID] [-minecraft V] [-loader L] [-output PACK.mrpack]\ncrias-hubctl java-plan [-file PACK.mrpack | -version 1.20.1]\ncrias-hubctl arch-check\ncrias-hubctl host-install -apply -game minecraft|terraria [-version 1.20.1] [-monitor] [-tools] [-zram] [-ssh] [-tailscale] [-tmodloader]\ncrias-hubctl host-plan -game minecraft|terraria [-version 1.20.1 | -mrpack ARQUIVO] [-monitor] [-tools] [-zram] [-ssh] [-tailscale] [-tmodloader]\ncrias-hubctl native-pack -dir BIN -output ZIP\ncrias-hubctl native-install|native-update -root DIR -file ZIP -sha256 HASH\ncrias-hubctl native-status|native-rollback -root DIR"
	if len(args) == 0 {
		return errors.New(usage)
	}
	action := args[0]
	switch action {
	case "monitor":
		return monitorTool(args[1:])
	case "terraria-launch", "minecraft-launch":
		return launchGame(action, args[1:])
	case "arch-validate":
		return archValidate(args[1:])
	case "game-service":
		return traditional(args[1:])
	case "terraria-timer":
		return terrariaTimers(args[1:])
	case "panel":
		return panel(args[1:])
	case "setup-files", "files-open", "voice-edit", "voice-network":
		return extraTools(action, args[1:])
	case "native-promote":
		return adminReplace(args[1:])
	case "host-zram":
		return hostZram(args[1:])
	case "host-tuning":
		return hostTuning(args[1:])
	case "game-tune", "hardware-report", "config-set", "config-undo":
		return configuration(action, args[1:])
	case "voice-status", "health", "files", "chunky", "service-status":
		return gameCommand(action, args[1:])
	case "service-check":
		return serviceCheck(args[1:])
	case "backup-timers":
		return provisionMode(args[1:], action)
	case "backup-restore", "terraria-restore":
		if os.Geteuid() == 0 {
			return errors.New("restaure sem sudo")
		}
		return restoreCommand(action, args[1:])
	case "terraria-backup":
		if os.Geteuid() == 0 {
			return errors.New("execute como usuário do Terraria")
		}
		return backupCommand(action, args[1:])
	case "backup", "backup-resume":
		return backupCommand(action, args[1:])
	case "console", "setup-console":
		fs := flag.NewFlagSet(action, flag.ContinueOnError)
		dir := fs.String("dir", "", "diretório absoluto do servidor")
		port := fs.Int("port", 0, "porta RCON cadastrada no servidor")
		apply := fs.Bool("apply", false, "ativar RCON sem reiniciar")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 0 || *dir == "" || *port == 0 || *apply != (action == "setup-console") {
			return errors.New(usage)
		}
		if *apply {
			return rcon.Setup(*dir, *port)
		}
		if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
			return errors.New("console exige terminal interativo")
		}
		return rcon.Console(context.Background(), *dir, *port, os.Stdin, os.Stdout)
	case "logs":
		if len(args) < 2 || len(args) > 3 {
			return errors.New(usage)
		}
		mode := "recent"
		if len(args) == 3 {
			mode = args[2]
		}
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGHUP, syscall.SIGTERM)
		defer cancel()
		return journal.Read(ctx, args[1]+".service", mode, os.Stdout, os.Stderr)
	case "--version":
		if len(args) != 1 {
			return errors.New("use crias-hubctl --version")
		}
		fmt.Println(hubversion.String(controller))
		return nil
	case "help", "--help", "-h":
		fmt.Println(usage)
		return nil
	case "provision", "provision-apply", "provision-check", "provision-sync", "provision-doctor":
		if os.Geteuid() == 0 {
			return errors.New("execute sem sudo")
		}
		return provisionMode(args[1:], action)
	case "java-plan":
		return javaPlan(args[1:])
	case "arch-check":
		if len(args) != 1 || os.Geteuid() == 0 {
			return errors.New("use arch-check sem argumentos e sem sudo")
		}
		return archCheck()
	case "modrinth":
		return modrinth(args[1:])
	case "minecraft-stage":
		return minecraftStage(args[1:])
	case "setup", "game-install":
		return gameInstall(action, args[1:], os.Stdout)
	case "host-deploy", "host-start":
		return hostDeploy(action, args[1:])
	case "host-component":
		return hostComponent(args[1:])
	case "host-access":
		return hostAccess(args[1:])
	case "scheduled-copy":
		return scheduledCopy(args[1:])
	case "host-policy":
		return servicePolicy(args[1:])
	case "service-data":
		return serviceData(args[1:])
	case "stream-game":
		if len(args) != 2 {
			return errors.New("informe a origem")
		}
		return instances.StreamGame(context.Background(), args[1], os.Stdout)
	case "host-unit":
		return hostUnit(args[1:])
	case "host-audit":
		return hostAudit(args[1:])
	case "host-clean":
		return hostClean(args[1:])
	case "host-install":
		return hostInstall(args[1:])
	case "host-plan":
		return hostPlan(args[1:])

	case "welcome":
		return welcome(args[1:])
	case "quick-pack":
		if os.Geteuid() == 0 {
			return errors.New("execute sem sudo")
		}
		return quickPack(args[1:])
	case "native-pack", "native-install", "native-update", "native-status", "native-rollback":
		if os.Geteuid() == 0 {
			return errors.New("execute sem sudo")
		}
		return nativeCommand(action, args[1:])
	case "install", "update", "check", "status", "rollback", "adopt":
	default:
		return errors.New(usage)
	}
	if os.Geteuid() == 0 {
		return errors.New("execute sem sudo")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet(action, flag.ContinueOnError)
	prefix := fs.String("prefix", filepath.Join(home, ".local"), "diretório do usuário")
	file := fs.String("file", "", "binário local ou pacote com -release")
	release := fs.String("release", "", "commit completo hub-test")
	hash := fs.String("sha256", "", "SHA-256 da origem")
	if err = fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 || !filepath.IsAbs(*prefix) {
		return errors.New(usage)
	}
	bin := filepath.Join(*prefix, "bin")
	dst := filepath.Join(bin, binary)
	store := filepath.Join(bin, storage)
	var data []byte
	var id, rev string
	switch action {
	case "status", "rollback":
		if *file+*release+*hash != "" {
			return errors.New(usage)
		}
	case "adopt":
		if *file+*release != "" {
			return errors.New(usage)
		}
		*file = dst
		fallthrough
	default:
		data, err = acquire(context.Background(), *file, *release, *hash)
		if err != nil {
			return err
		}
		rev, err = inspect(data)
		if err != nil {
			return err
		}
		id = sum(data)
	}
	create := action == "install" || action == "adopt"
	for _, dir := range []string{filepath.Clean(*prefix), bin, store} {
		if err = safefs.SafeDir(dir, create); err != nil {
			return err
		}
	}
	lock, err := os.Open(store)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("bloqueio do Hub: %w", err)
	}
	current, prev := "none", "none"
	link, err := os.Readlink(dst)
	switch {
	case action == "adopt":
		if _, err = verify(dst, id); err != nil {
			return err
		}
	case os.IsNotExist(err) && action == "install":
	case err != nil:
		return fmt.Errorf("destino ausente ou não gerenciado: %w", err)
	default:
		m := managed.FindStringSubmatch(link)
		if m == nil {
			return errors.New("link não gerenciado")
		}
		current, prev = m[1], m[2]
		installed, e := verify(filepath.Join(bin, link), current)
		if e == nil {
			_, e = verify(filepath.Join(store, current), current)
		}
		if e != nil && action != "rollback" {
			return e
		}
		if e != nil {
			current = "none"
		}
		fmt.Printf("ativo=%s commit=%s anterior=%s\n", current, installed, prev)
	}
	switch action {
	case "status":
		return nil
	case "rollback":
		if prev == "none" {
			return errors.New("sem versão anterior")
		}
		id = prev
	default:
		fmt.Printf("candidato=%s commit=%s diferente=%t\n", id, rev, id != current)
		if action == "check" || current == id {
			return nil
		}
		if action == "install" && current != "none" {
			return errors.New("use update para trocar a versão")
		}
	}
	if err = activate(store, dst, id, current, data, current != "none" || action == "adopt" || action == "rollback"); err != nil {
		return err
	}
	fmt.Printf("ativado=%s caminho=%s\n", id, dst)
	return nil
}

func main() {
	entry := run
	args := os.Args[1:]
	if filepath.Base(os.Args[0]) == controller && len(os.Args) > 1 && os.Args[1] == "hub" {
		args = args[1:]
		entry = hubMain
	}
	if filepath.Base(os.Args[0]) == "hub" {
		entry = hubMain
	}
	if filepath.Base(os.Args[0]) == "crias-install" {
		entry = quickInstall
	}
	if err := entry(args); err != nil {
		if ex, ok := err.(*exec.ExitError); ok && ex.ExitCode() > 0 {
			os.Exit(ex.ExitCode())
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
