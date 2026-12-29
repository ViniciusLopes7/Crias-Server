package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

func scheduledCopy(args []string) error {
	if len(args) != 2 || os.Getuid() == 0 || os.Geteuid() != os.Getuid() {
		return errors.New("use a conta do jogo")
	}
	ctx := context.Background()
	if args[0] == "terraria" {
		dir := args[1]
		out := dir + "-backups"
		if err := safefs.SafeDir(out, true); err != nil {
			return err
		}
		p, err := gameadmin.TerrariaBackup(ctx, dir, out, 7, false)
		if err == nil {
			fmt.Println(p.Archive)
		}
		return err
	}
	if args[0] != "minecraft" || !instances.ValidID(args[1]) {
		return errors.New("instância inválida")
	}
	b, err := safefs.Local(receipt(instances.Server{ID: args[1]}), 64<<10)
	if err != nil {
		return err
	}
	p, err := readUnitPlan(bytes.NewReader(b))
	if err != nil {
		return err
	}
	s := p.Profile
	uid, gid, err := serviceIDs(s)
	if err != nil || s.ID != args[1] || uid != os.Getuid() || gid != os.Getgid() {
		return errors.New("conta ou perfil divergente")
	}
	a, err := instances.ServiceBackup(ctx, s, s.Root(), s.TimerOutput(), 7)
	if err == nil {
		fmt.Println(a.Name)
	}
	return err
}

const everySixHours = `[Unit]
Description=Crias Hub - backup de seis em seis horas

[Timer]
OnCalendar=*-*-* 00,06,12,18:00:00
Persistent=true
AccuracySec=1min

[Install]
WantedBy=timers.target
`

func backupUnit(user, command string) string {
	return fmt.Sprintf(`[Unit]
Description=Crias Hub - backup do jogo

[Service]
Type=oneshot
%sExecStart=%s
TimeoutStartSec=45min
UMask=0077
Nice=10
NoNewPrivileges=yes
`, user, command)
}

// A subsequent activation can resume an interrupted installation. Never
// overwrite an unknown unit or disable an unrelated timer.
func setTimer(dir, base, body string, on bool, run func(...string) (string, error)) error {
	files := []struct{ name, data string }{{base + ".service", body}, {base + ".timer", everySixHours}}
	for _, file := range files {
		path := filepath.Join(dir, file.name)
		err := checkDefinition(dir, path, file.data)
		if err != nil && !(on && os.IsNotExist(err)) {
			return err
		}
	}
	verify := func() error {
		out, err := run("show", "-p", "UnitFileState,ActiveState", base+".timer")
		if err != nil {
			return fmt.Errorf("confira o estado de %s.timer após a alteração: %w", base, err)
		}
		props := map[string]string{}
		for _, line := range strings.Split(out, "\n") {
			if k, v, ok := strings.Cut(line, "="); ok {
				props[k] = strings.TrimSpace(v)
			}
		}
		want, active := "disabled", "inactive"
		if on {
			want, active = "enabled", "active"
		}
		if props["UnitFileState"] != want || props["ActiveState"] != active {
			return fmt.Errorf("%s.timer não confirmado: esperado %s/%s, obtido %q/%q", base, want, active, props["UnitFileState"], props["ActiveState"])
		}
		return nil
	}
	if !on {
		if _, err := run("disable", "--now", base+".timer"); err != nil {
			return err
		}
		return verify()
	}
	for _, file := range files {
		path := filepath.Join(dir, file.name)
		if _, err := os.Lstat(path); os.IsNotExist(err) {
			if err = publishDefinition(path, file.data); err != nil {
				return err
			}
		}
		if err := checkDefinition(dir, path, file.data); err != nil {
			return err
		}
	}
	if _, err := run("daemon-reload"); err != nil {
		return err
	}
	if _, err := run("enable", "--now", base+".timer"); err != nil {
		return err
	}
	if err := verify(); err != nil {
		return err
	}
	// Produce a usable first backup without waiting for the calendar.
	if _, err := run("start", base+".service"); err != nil {
		return fmt.Errorf("timer ativo, falha na primeira cópia. Consulte %s.service: %w", base, err)
	}
	return nil
}

func mcSchedule(s instances.Server, on bool) error {
	if !instances.ValidID(s.ID) {
		return errors.New("ID inválido")
	}
	if err := systemAdmin().verify(); err != nil {
		return err
	}
	if on {
		raw, err := safefs.Local(receipt(s), 64<<10)
		if err != nil {
			return err
		}
		p, err := readUnitPlan(bytes.NewReader(raw))
		if err != nil || p.Profile != s {
			return errors.New("perfil do serviço divergente")
		}
		if _, _, err = serviceIDs(s); err != nil {
			return err
		}
	}
	user := fmt.Sprintf("User=%s\nGroup=%s\nStateDirectory=crias-backups/%s\nStateDirectoryMode=0700\nEnvironment=TMPDIR=%s\nPrivateTmp=yes\nProtectSystem=strict\nProtectHome=yes\n", s.User(), s.User(), s.ID, s.TimerOutput())
	return setTimer("/etc/systemd/system", s.SnapshotBase(), backupUnit(user, adminController+" scheduled-copy minecraft "+s.ID), on, func(args ...string) (string, error) {
		out, err := runHost(args[0] == "start", systemctl, args...)
		if err != nil {
			return "", fmt.Errorf("systemctl %s: %w", args[0], err)
		}
		return out, nil
	})
}

func unitQuote(s string) (string, error) {
	if !filepath.IsAbs(s) || strings.ContainsAny(s, "\r\n\x00") {
		return "", errors.New("caminho inválido")
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%", "$", "$$").Replace(s) + `"`, nil
}

func ttSchedule(dir string, ask func(string) string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(exe))))
	ctl := filepath.Join(root, "native/bin", controller)
	if err = imageTransaction("native-verify", root, ".crias-native", "native", false, nil); err != nil {
		return err
	}
	bin, err := unitQuote(ctl)
	if err != nil {
		return err
	}
	arg, err := unitQuote(dir)
	if err != nil {
		return err
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dst := filepath.Join(cfg, "systemd/user")
	base := "crias-terraria-" + sum([]byte(dir))[:16]
	run := func(args ...string) error { return child(systemctl, append([]string{"--user"}, args...)...) }
	choice := pick("Backups do Terraria", "6 horas • 7 cópias • systemd do usuário", numbered("Ativar e copiar agora", "Desativar", "Consultar agenda"), ask)
	if choice == "3" {
		return toolOutput(systemctl, "--user", "list-timers", "--all", "--no-pager", base+".timer")
	}
	if choice != "1" && choice != "2" {
		return nil
	}
	if reviewInput(ask, fmt.Sprintf("Destino %q. Sem sessão, requer gerenciador do usuário ativo.\n", dir+"-backups"), "Digite confirmar para alterar a agenda") != "confirmar" {
		return nil
	}
	if err = safefs.SafeDir(dst, true); err != nil {
		return err
	}
	return setTimer(dst, base, backupUnit("", bin+" scheduled-copy terraria "+arg), choice == "1", func(args ...string) (string, error) {
		if args[0] != "show" {
			return "", run(args...)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, systemctl, append([]string{"--user"}, args...)...)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		return string(out), err
	})
}

func snapshotMenu(s instances.Server, ask func(string) string) error {
	base := s.SnapshotBase()
	op := pick("Backups do serviço", "6 horas • 7 cópias • "+s.TimerOutput(), numbered("Ativar e copiar agora", "Desativar", "Próxima execução", "Ver registros", "Exportar cópia para minha conta"), ask)
	switch op {
	case "1", "2":
		if reviewInput(ask, base+" · "+map[string]string{"1": "Ativar e copiar agora", "2": "Desativar"}[op], "Digite confirmar para alterar a agenda com sudo") != "confirmar" {
			return nil
		}
		if op == "1" {
			return unitAction(s, "schedule-on")
		}
		return unitAction(s, "schedule-off")
	case "3":
		return toolOutput(systemctl, "list-timers", "--all", "--no-pager", base+".timer")
	case "4":
		return toolOutput("/usr/bin/journalctl", "--no-pager", "-n", "25", "-u", base+".service")
	case "5":
		return exportSnapshot(s, ask)
	}
	return nil
}

func exportSnapshot(s instances.Server, ask func(string) string) error {
	run := func(args ...string) *exec.Cmd {
		return exec.Command("/usr/bin/sudo", append([]string{"-u", s.User(), "--"}, args...)...)
	}
	cmd := run("/usr/bin/ls", "-1", filepath.Join(s.TimerOutput(), "archives"))
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return err
	}
	var names []string
	for _, name := range strings.Split(string(out), "\n") {
		hash := strings.TrimSuffix(strings.TrimPrefix(name, s.ID+"-"), ".crias.zip")
		if shaRE.MatchString(hash) && name == s.ID+"-"+hash+".crias.zip" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return errors.New("nenhuma cópia encontrada")
	}
	name := chooseValue("Arquivo do serviço", names, false, ask)
	if name == "" {
		return nil
	}
	hash := strings.TrimSuffix(strings.TrimPrefix(name, s.ID+"-"), ".crias.zip")
	if !shaRE.MatchString(hash) || name != s.ID+"-"+hash+".crias.zip" {
		return errors.New("arquivo inválido")
	}
	dir, err := browse("", "", true, ask)
	if err != nil || dir == "" {
		return err
	}
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	cmd = run("/usr/bin/cat", "--", filepath.Join(s.TimerOutput(), "archives", name))
	cmd.Stdout = f
	cmd.Stderr = os.Stderr
	err = errors.Join(cmd.Run(), f.Sync(), f.Close())
	if err == nil {
		_, err = instances.VerifyArchive(context.Background(), path, hash)
	}
	if err != nil {
		os.Remove(path)
		return err
	}
	return present("ZIP verificado", fmt.Sprintf("%s\nSHA-256 %s", path, hash))
}
