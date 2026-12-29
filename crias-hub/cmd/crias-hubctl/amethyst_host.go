package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func machineMenu(root string, h instances.ResourceReport, ask func(string) string) error {
	for {
		op := pick("Sistema · recursos e manutenção", fmt.Sprintf("Reserva %d MiB · jogos %d MiB", h.HostReserve(), h.GameBudgetMiB), numbered(
			"Relatório do computador", "Perfil de CPU", "Escalonador de disco", "Ajustar swappiness com ZRAM", "Desfazer ajustes desta inicialização", "Configurar ZRAM para o próximo boot", "Remover ZRAM criada pelo Hub", "Reinstalar componentes da limpeza", "Preparar controlador administrativo", "Limpeza opcional", "Ajustes combinados de CPU, disco e memória"), ask)
		if op == "" {
			return nil
		}
		if err := machineAction(root, h, op, ask); err != nil {
			presentError(err)
		}
	}
}
func machineAction(root string, h instances.ResourceReport, op string, ask func(string) string) error {
	w := firstWizard{root: root, ask: ask, run: runHost, game: func() string { return "" }}
	var args []string
	switch op {
	case "1":
		return reportChild("/proc/self/exe", true, "hardware-report")
	case "2":
		profile := chooseValue("CPU · perfil temporário", []string{"eco", "balanced", "performance"}, false, ask)
		if profile == "" {
			return nil
		}
		args = []string{"-profile", profile}
	case "3":
		disks := eligibleDisks(os.DirFS("/"), inspectHost(os.DirFS("/"), h))
		if len(disks) == 0 {
			return errors.New("nenhum disco interno compatível com o ajuste")
		}
		name := chooseValue("Disco interno", slices.Sorted(maps.Keys(disks)), false, ask)
		if name == "" {
			return nil
		}
		args = []string{"-disk", name}
	case "4":
		args = []string{"-zram"}
	case "5":
		return undoTuning(ask)
	case "6", "7":
		if op == "7" {
			args = []string{"-remove"}
		} else if _, err := os.Stat("/usr/lib/systemd/system-generators/zram-generator"); os.IsNotExist(err) {
			if err := installComponent("zram-generator", ask); err != nil {
				return err
			}
			if _, err = os.Stat("/usr/lib/systemd/system-generators/zram-generator"); err != nil {
				return nil
			}
		}
		w.action("host-zram", args, "aplicar")
		return w.outcome()
	case "8":
		pkg := chooseValue("Reinstalar · pacotes de limpeza", recoverablePackages(), false, ask)
		if pkg == "" {
			return nil
		}
		return installComponent(pkg, ask)
	case "9":
		w.prepareAdmin(systemAdmin())
		return w.outcome()
	case "10":
		return cleanupWizard(ask)
	case "11":
		w.prepare(plan{}, h)
		return w.outcome()
	default:
		return errors.New("ajuste desconhecido")
	}
	w.action("host-tuning", args, "aplicar")
	return w.outcome()
}
func (w *firstWizard) outcome() error {
	if len(w.notes)+len(w.done) == 0 {
		return nil
	}
	return showReport("Sistema · resultado", append(slices.Clone(w.notes), w.done...))
}
func recoverablePackages() []string {
	var names []string
	for _, r := range auditRules {
		if r.option != "" {
			names = append(names, strings.Fields(r.packages)...)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}
func installComponent(pkg string, ask func(string) string) error {
	if !slices.Contains(recoverablePackages(), pkg) && pkg != "zram-generator" {
		return errors.New("pacote fora do catálogo")
	}
	if reviewInput(ask, "Instalar "+pkg+" pelo pacman. Arquivos e estados de serviços antigos não são restaurados.", "Digite instalar para continuar com sudo") != "instalar" {
		return nil
	}
	if err := administrative(os.Stdin, "host-component", pkg); err != nil {
		return err
	}
	return present("Pacote verificado", pkg)
}
func hostComponent(args []string) error {
	if os.Getuid() != 0 || os.Geteuid() != 0 || len(args) != 1 || (!slices.Contains(recoverablePackages(), args[0]) && args[0] != "zram-generator") {
		return errors.New("componente ou usuário inválido")
	}
	if _, err := os.Stat("/etc/arch-release"); err != nil {
		return err
	}
	return installMissing(plan{Packages: args}, runHost)
}
func undoTuning(ask func(string) string) error {
	if err := systemAdmin().verify(); err != nil {
		return err
	}
	if reviewInput(ask, "O registro de ajustes desta inicialização é protegido.", "Digite revisar para consultar com sudo") != "revisar" {
		return nil
	}
	cmd := exec.Command("/usr/bin/sudo", "--", adminController, "host-tuning", "-rollback")
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return err
	}
	var p runtimePlan
	if json.Unmarshal(data, &p) != nil || !p.Rollback || p.Confirm == "" || len(p.Changes) == 0 {
		return errors.New("prévia de reversão inválida")
	}
	var lines []string
	for _, c := range p.Changes {
		lines = append(lines, fmt.Sprintf("%s · %s → %s", c.File, c.After, c.Before))
	}
	if reviewInput(ask, strings.Join(lines, "\n"), "Digite reverter para restaurar os valores anteriores") != "reverter" {
		return nil
	}
	if err = administrative(os.Stdin, "host-tuning", "-rollback", "-confirm", p.Confirm); err != nil {
		return err
	}
	return present("Sistema", "Ajustes temporários revertidos.")
}
