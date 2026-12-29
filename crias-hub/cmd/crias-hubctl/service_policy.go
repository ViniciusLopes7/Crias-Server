package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

const recoveryPolicy = `[Unit]
StartLimitIntervalSec=300
StartLimitBurst=3
Wants=network-online.target
After=network-online.target

[Service]
Restart=on-failure
RestartSec=15s
`

func recovery(root string, s instances.Server, on bool, run hostCommand) error {
	file := filepath.Join(root, "etc/systemd/system", s.Unit()+".d", "60-crias-recovery.conf")
	if err := trustedParents(root, file); err != nil {
		return err
	}
	exists := true
	if err := checkDefinition(root, file, recoveryPolicy); os.IsNotExist(err) {
		exists = false
	} else if err != nil {
		return err
	}
	change := func(enable bool) error {
		if enable {
			return publishDefinition(file, recoveryPolicy)
		}
		if err := os.Remove(file); err != nil {
			return err
		}
		return safefs.SyncDir(filepath.Dir(file))
	}
	if exists != on {
		if err := change(on); err != nil {
			return err
		}
	}
	_, err := run(false, systemctl, "daemon-reload")
	if err == nil {
		var out string
		out, err = run(false, systemctl, "show", "-p", "Restart", "--value", s.Unit())
		want := "no"
		if on {
			want = "on-failure"
		}
		if err == nil && strings.TrimSpace(out) != want {
			err = errors.New("outra configuração altera Restart")
		}
	}
	if err != nil && exists != on {
		rollback := change(exists)
		_, reload := run(false, systemctl, "daemon-reload")
		return errors.Join(err, rollback, reload)
	}
	return err
}

func serviceData(args []string) error {
	if os.Geteuid() == 0 || len(args) != 1 {
		return errors.New("use a conta do serviço")
	}
	p, err := readUnitPlan(os.Stdin)
	if err != nil {
		return err
	}
	s := p.Profile
	uid, gid, err := serviceIDs(s)
	if err != nil {
		return err
	}
	if uid != os.Geteuid() || gid != os.Getegid() {
		return errors.New("conta divergente")
	}
	switch args[0] {
	case "network":
		if err = instances.WriteNetwork(s.Root(), s); err != nil {
			return err
		}
	case "start":
		if err = instances.CheckVoice(s.Root(), s); err != nil {
			return err
		}
	case "inspect":
	default:
		return errors.New("opção inválida")
	}
	ip, err := instances.ServiceAddress(s)
	if err != nil {
		return err
	}
	fmt.Println(ip)
	return nil
}

func serviceWorker(s instances.Server, mode string) (string, error) {
	uid, gid, err := serviceIDs(s)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	cmd := exec.Command(adminController, "service-data", mode)
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/bin", "LC_ALL=C"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid), Groups: []uint32{}}}
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("confira os dados do serviço: %w", err)
	}
	s.Bind = strings.TrimSpace(string(out))
	if s.Bind == "" {
		return "", errors.New("IP ausente")
	}
	return s.Bind, s.CheckAddress()
}

func servicePolicy(args []string) error {
	if len(args) != 2 || os.Geteuid() != 0 || os.Getuid() != 0 {
		return errors.New("operação administrativa inválida")
	}
	if _, err := os.Stat("/etc/arch-release"); err != nil {
		return err
	}
	p, err := readUnitPlan(os.Stdin)
	if err != nil {
		return err
	}
	if p.Confirm != args[1] {
		return errors.New("plano divergente")
	}
	lock, err := lockHost()
	if err != nil {
		return err
	}
	defer lock.Close()
	s := p.Profile
	if _, err = os.Lstat("/etc/systemd/system/.crias-" + s.ID + ".pending"); !os.IsNotExist(err) {
		return errors.New("conclua a instalação da unidade")
	}
	for path, body := range p.Files {
		if strings.HasSuffix(path, ".service") {
			continue
		}
		if err = checkDefinition("/", path, body); err != nil {
			return err
		}
	}
	unitPath := "/etc/systemd/system/" + s.Unit()
	if err = checkManagedDefinition("/", unitPath, p.Files[unitPath], args[0] == "adapt"); err != nil {
		return err
	}
	ctx := context.Background()
	op := args[0]
	switch op {
	case "schedule-on", "schedule-off":
		return mcSchedule(s, op == "schedule-on")
	case "adapt":
		_, err = runHost(false, systemctl, "daemon-reload")
		return err
	case "boot-off":
		return setBoot(s, false, runHost)
	case "reset":
		_, err = runHost(false, systemctl, "reset-failed", s.Unit())
		return err
	case "stop":
		_, err = instances.ControlService(ctx, s, "stop", s.Unit())
		return err
	case "retry-off":
		return recovery("/", s, false, runHost)
	case "network":
		if _, _, err = stoppedService(ctx, p); err != nil {
			return err
		}
		if err = s.Probe(); err != nil {
			return err
		}
		ip, e := serviceWorker(s, "network")
		if e == nil {
			fmt.Println("Serviço parado •", ip, s.Game)
		}
		return e
	case "boot-on", "retry-on", "inspect":
	default:
		return errors.New("opção de serviço inválida")
	}
	if err = instances.CheckService(ctx, s); err != nil {
		return err
	}
	ip, err := serviceWorker(s, "inspect")
	if err != nil {
		return err
	}
	fmt.Printf("%s • %s:%d • %s\n", s.Unit(), ip, s.Game, s.Root())
	if op == "inspect" {
		return nil
	}
	if op == "retry-on" {
		return recovery("/", s, true, runHost)
	}
	if err = bootBudget(s, runHost); err != nil {
		return err
	}
	return setBoot(s, true, runHost)
}

// Verify persistent enablement, independently of the current process state.
// Do not try to reverse an ambiguous result or start the game.
func setBoot(s instances.Server, on bool, run hostCommand) error {
	action, want := "disable", "disabled"
	if on {
		action, want = "enable", "enabled"
	}
	if _, err := run(false, systemctl, action, s.Unit()); err != nil {
		return fmt.Errorf("%s %s: %w", action, s.Unit(), err)
	}
	out, err := run(false, systemctl, "show", "-p", "UnitFileState", "--value", s.Unit())
	if err != nil {
		return fmt.Errorf("alteração enviada, confira o boot de %s: %w", s.Unit(), err)
	}
	if state := strings.TrimSpace(out); state != want {
		return fmt.Errorf("boot de %s não confirmado: esperado %s, encontrado %q", s.Unit(), want, state)
	}
	return nil
}

func receipt(s instances.Server) string { return "/etc/systemd/system/.crias-" + s.ID + ".json" }

func bootBudget(s instances.Server, run hostCommand) error {
	r, err := instances.Resources()
	if err != nil {
		return err
	}
	return checkBootFleet(s, run, r.GameBudgetMiB, r.CPUPercent)
}
func checkBootFleet(s instances.Server, run hostCommand, memory, cpu int) error {
	// A glob with no matches returns exit status 1 on the first activation.
	// Query the full inventory and filter here so real query failures stay fatal.
	out, err := run(false, systemctl, "list-unit-files", "--type=service", "--full", "--no-legend", "--no-pager")
	if err != nil {
		return fmt.Errorf("inventário de serviços para o boot: %w", err)
	}
	fleet := instances.Fleet{Servers: []instances.Server{s}, Running: map[string]bool{}, Mode: instances.Parallel, Budget: instances.Budget{Memory: memory, CPU: cpu, FreeDisk: 1024}}
	for _, line := range strings.Split(out, "\n") {
		cols := strings.Fields(line)
		if len(cols) == 0 || !strings.HasPrefix(cols[0], "minecraft@") || cols[0] == s.Unit() {
			continue
		}
		if len(cols) < 2 {
			return errors.New("inventário de boot incompleto")
		}
		if cols[1] != "enabled" {
			continue
		}
		id := strings.TrimSuffix(strings.TrimPrefix(cols[0], "minecraft@"), ".service")
		if !instances.ValidID(id) {
			return errors.New("unidade de boot desconhecida")
		}
		data, err := safefs.Local(receipt(instances.Server{ID: id}), 64<<10)
		if err != nil {
			return fmt.Errorf("sem perfil para conferir o boot de %s: %w", cols[0], err)
		}
		p, err := readUnitPlan(bytes.NewReader(data))
		if err != nil || p.Profile.Unit() != cols[0] {
			return errors.New("perfil de boot divergente")
		}
		for path, body := range p.Files {
			if err = checkManagedDefinition("/", path, body, false); err != nil {
				return err
			}
		}
		fleet.Servers = append(fleet.Servers, p.Profile)
		fleet.Running[id] = true
	}
	_, err = fleet.Switch(s.ID)
	return err
}

// Older generated units have identical launch settings but lack the Java exit
// status. Only accept that exact variant with the reviewed compatibility file.
const javaExitPolicy = "[Service]\nSuccessExitStatus=130\n"

func checkManagedDefinition(root, path, body string, adapt bool) error {
	err := checkDefinition(root, path, body)
	if err == nil || !strings.HasSuffix(path, ".service") || !strings.Contains(body, "SuccessExitStatus=130\n") {
		return err
	}
	old := strings.Replace(body, "SuccessExitStatus=130\n", "", 1)
	if checkDefinition(root, path, old) != nil {
		return err
	}
	file := filepath.Join(path+".d", "50-crias-java-exit.conf")
	err = checkDefinition(root, file, javaExitPolicy)
	if os.IsNotExist(err) {
		if !adapt {
			return errors.New("unidade anterior. Use Gerenciar serviço instalado → Compatibilidade RC5")
		}
		if e := trustedParents(root, file); e != nil {
			return e
		}
		return publishDefinition(file, javaExitPolicy)
	}
	return err
}
