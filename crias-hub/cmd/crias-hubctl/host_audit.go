package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"syscall"
)

type auditRule struct {
	label, packages, units, reason, processes, option string
}

var auditRules = []auditRule{
	{"Bluetooth", strings.Join(bluetoothTargets, " "), "bluetooth.service", "Confira teclado, rede e periféricos antes de remover.", bluetoothProcesses, "-bluetooth"},
	{"Áudio local", strings.Join(audioTargets, " "), "pulseaudio.service pipewire.service wireplumber.service", "Confira áudio local e captura de vídeo nas sessões de usuário.", audioProcesses, "-audio"},
	{"Impressão", "cups cups-filters cups-browsed system-config-printer", "cups.service cups.socket cups.path cups-lpd.socket cups-browsed.service", "Revise impressoras e filas. Um socket ou caminho pode reativar o serviço.", "cupsd cups-browsed", "-printing"},
	{"Modem móvel", "modemmanager", "ModemManager.service", "Preserve se houver internet móvel ou conexão de contingência.", "ModemManager", ""},
	{"Descoberta local", "avahi nss-mdns", "avahi-daemon.service avahi-daemon.socket avahi-dnsconfd.service", "Confira se o acesso por nomes .local depende do Avahi.", "avahi-daemon avahi-dnsconfd", ""},
	{"Interface gráfica", "gdm sddm lightdm lxdm xorg-server gnome-shell plasma-desktop xfce4-session cinnamon mate-session-manager sway hyprland", "display-manager.service gdm.service sddm.service lightdm.service lxdm.service", "Verifique o console e o acesso remoto antes de alterar a sessão gráfica.", "Xorg Xwayland gnome-shell plasmashell sway Hyprland", ""},
}

type auditUnit struct {
	Name, Startup, Runtime string
	Advice                 string   `json:",omitempty"`
	MiB                    *float64 `json:",omitempty"`
}
type auditGroup struct {
	option              string
	Name, Advice        string
	Packages, Processes []string
	Units               []auditUnit
	Preview             string `json:",omitempty"`
}
type auditSpace struct {
	Path, Status   string
	Files          int
	AllocatedBytes int64
}
type auditReport struct {
	PackagesRead, StartupRead, RuntimeRead, ProcessesRead bool
	Groups                                                []auditGroup
	Timers                                                []auditUnit
	Storage                                               []auditSpace
	TopServices                                           []auditUnit
	Notes                                                 []string
}

// The default systemd table also includes a description. Only consume
// the fixed unit name and state fields; never parse or print descriptions.
func auditUnits(run hostCommand, r *auditReport) map[string]auditUnit {
	units := map[string]auditUnit{}

	for _, action := range []string{"list-unit-files", "list-units"} {
		args := []string{action, "--no-pager", "--no-legend", "--full", "--plain"}
		if action == "list-units" {
			args = append(args, "--all")
		}
		raw, err := run(false, systemctl, args...)
		if err != nil {
			r.Notes = append(r.Notes, "systemctl "+action+" indisponível. Estado parcial.")
			continue
		}
		for _, line := range strings.Split(raw, "\n") {
			f := strings.Fields(line)
			if len(f) < 2 {
				continue
			}
			name := f[0]
			u := units[name]
			u.Name = name
			if action == "list-unit-files" {
				r.StartupRead = true
				u.Startup = f[1]
			} else if len(f) >= 4 {
				r.RuntimeRead = true
				u.Runtime = f[2] + "/" + f[3]
			}
			units[name] = u
		}
	}
	return units
}

// Count allocated blocks only once per inode. Skip links and unrelated
// files. Missing or unreadable directories are not a measurement of zero.
func measureSpace(root fs.FS, dir string, cache bool) auditSpace {
	s := auditSpace{Path: "/" + dir, Status: "ok"}
	// WalkDir follows a symlink in its initial argument. Check each
	// component before counting a standard host directory.
	prefix := ""
	for _, part := range strings.Split(dir, "/") {
		prefix = path.Join(prefix, part)
		st, err := fs.Lstat(root, prefix)
		if err != nil || !st.IsDir() {
			s.Status = "indisponível"
			if errors.Is(err, fs.ErrNotExist) {
				s.Status = "ausente"
			}
			return s
		}
	}
	seen := map[[2]uint64]bool{}
	count := 0
	err := fs.WalkDir(root, dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			if name == dir && errors.Is(err, fs.ErrNotExist) {
				s.Status = "ausente"
			} else {
				s.Status = "parcial"
			}
			return nil
		}
		count++
		if count > 50000 {
			s.Status = "parcial"
			return fs.SkipAll
		}
		if name == dir && !d.IsDir() {
			s.Status = "indisponível"
			return fs.SkipAll
		}
		if d.IsDir() {
			if cache && name != dir {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		n := d.Name()
		if cache {
			if !strings.Contains(n, ".pkg.tar.") || strings.HasSuffix(n, ".part") {
				return nil
			}
		} else if !strings.HasSuffix(n, ".journal") && !strings.HasSuffix(n, ".journal~") {
			return nil
		}
		info, e := d.Info()
		if e != nil || !info.Mode().IsRegular() {
			s.Status = "parcial"
			return nil
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok || st.Blocks < 0 {
			s.Status = "parcial"
			return nil
		}
		key := [2]uint64{uint64(st.Dev), st.Ino}
		if !seen[key] {
			seen[key] = true
			s.Files++
			s.AllocatedBytes += st.Blocks * 512
		}
		return nil
	})
	if err != nil {
		s.Status = "parcial"
	}
	return s
}
func collectAudit(root fs.FS, run hostCommand) auditReport {
	r := auditReport{Timers: []auditUnit{}, TopServices: []auditUnit{}}
	units := auditUnits(run, &r)
	inv, err := cleanupInventory(run)
	r.PackagesRead = err == nil
	if err != nil {
		r.Notes = append(r.Notes, "Inventário do pacman indisponível. Pacotes não verificados.")
	}
	installed := map[string]string{}
	for _, row := range inv {
		name, _, _ := strings.Cut(row, " ")
		installed[name] = row
	}
	for name, v := range serviceMemory(root) {
		u := units[name]
		u.Name = name
		u.MiB = &v
		units[name] = u
		r.TopServices = append(r.TopServices, u)
	}
	slices.SortFunc(r.TopServices, func(a, b auditUnit) int {
		if *a.MiB > *b.MiB {
			return -1
		}
		if *a.MiB < *b.MiB {
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	if len(r.TopServices) == 0 {
		r.Notes = append(r.Notes, "Sem leituras de RAM por serviço em system.slice.")
	}
	r.TopServices = r.TopServices[:min(5, len(r.TopServices))]
	for _, u := range units {
		if strings.HasSuffix(u.Name, ".timer") && (strings.HasPrefix(u.Startup, "enabled") || u.Runtime != "" && !strings.HasPrefix(u.Runtime, "inactive/")) {
			switch u.Name {
			case "paccache.timer":
				u.Advice = "Confira a retenção de pacotes antes de limpar o cache."
			case "fstrim.timer", "logrotate.timer", "systemd-tmpfiles-clean.timer", "archlinux-keyring-wkd-sync.timer":
				u.Advice = "Preservar manutenção do sistema."
			default:
				if strings.Contains(u.Name, "backup") || strings.HasPrefix(u.Name, "crias-") {
					u.Advice = "Preservar tarefas do servidor."
				} else {
					u.Advice = "Conferir finalidade e frequência."
				}
			}
			r.Timers = append(r.Timers, u)
		}
	}
	slices.SortFunc(r.Timers, func(a, b auditUnit) int { return strings.Compare(a.Name, b.Name) })
	proc, procErr := fs.Sub(root, "proc")
	var running []string
	if procErr == nil {
		var names []string
		for _, rule := range auditRules {
			names = append(names, strings.Fields(rule.processes)...)
		}
		running, procErr = activeNamed(proc, names)
	}
	r.ProcessesRead = procErr == nil
	if procErr != nil {
		r.Notes = append(r.Notes, "Inventário de processos indisponível.")
	}
	for _, rule := range auditRules {
		g := auditGroup{option: rule.option, Name: rule.label, Packages: []string{}, Units: []auditUnit{}}
		for _, name := range strings.Fields(rule.packages) {
			if row := installed[name]; row != "" {
				g.Packages = append(g.Packages, row)
			}
		}
		for _, name := range strings.Fields(rule.units) {
			if u, ok := units[name]; ok {
				g.Units = append(g.Units, u)
			}
		}
		for _, name := range strings.Fields(rule.processes) {
			if slices.Contains(running, name) {
				g.Processes = append(g.Processes, name)
			}
		}
		blocked := rule.option == "-printing" && (!r.RuntimeRead || !r.StartupRead || len(printingBlockers(units)) > 0)
		if !blocked && rule.option != "" && procErr == nil && len(g.Packages) > 0 && len(g.Processes) == 0 {
			slices.Sort(g.Packages)
			names := make([]string, len(g.Packages))
			for j, row := range g.Packages {
				names[j], _, _ = strings.Cut(row, " ")
			}
			if e := checkRemoval(run, names, g.Packages); e != nil {
				r.Notes = append(r.Notes, g.Name+" sem prévia aprovada pelo pacman. Confira dependências.")
			} else {
				g.Preview = "host-clean " + rule.option
			}
		}
		if len(g.Packages)+len(g.Processes)+len(g.Units) > 0 {
			g.Advice = rule.reason
		}
		r.Groups = append(r.Groups, g)
	}
	r.Storage = []auditSpace{measureSpace(root, "var/log/journal", false), measureSpace(root, "run/log/journal", false), measureSpace(root, "var/cache/pacman/pkg", true)}
	if r.Storage[2].Files > 0 {
		if _, e := fs.Stat(root, "usr/bin/paccache"); e == nil {
			r.Notes = append(r.Notes, "Para simular a limpeza do cache padrão e manter três versões, use paccache -d -k 3 -c /var/cache/pacman/pkg.")
		}
	}
	r.Notes = append(r.Notes, "Revise timers antes de alterar rotinas de backup, atualização e manutenção.", "O espaço medido inclui arquivos em uso. Preserve logs recentes e versões para recuperação.")
	return r
}

func printAudit(w io.Writer, r auditReport) {
	fmt.Fprintln(w, "CRIAS HUB  /  AUDITORIA DO HOST  /  SOMENTE LEITURA")
	printUnit := func(u auditUnit) {
		start, live := u.Startup, u.Runtime
		if start == "" {
			start = "n/d"
		}
		if live == "" {
			live = "n/d"
		}
		fmt.Fprintf(w, "  %q  |  %s  |  %s", u.Name, start, live)
		if u.MiB != nil {
			fmt.Fprintf(w, "  |  %.1f MiB", *u.MiB)
		}
		if u.Advice != "" {
			fmt.Fprint(w, "  |  ", u.Advice)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "Unidade  |  configuração  |  estado atual")
	for _, g := range r.Groups {
		if g.Advice == "" {
			fmt.Fprintf(w, "\n%s  |  sem indícios nas fontes disponíveis\n", g.Name)
			continue
		}
		fmt.Fprintf(w, "\n%s  |  %s\n", g.Name, g.Advice)
		if len(g.Packages) > 0 {
			fmt.Fprintln(w, "  Pacotes", strings.Join(g.Packages, ", "))
		}
		if len(g.Processes) > 0 {
			fmt.Fprintln(w, "  Processos ativos", strings.Join(g.Processes, ", "))
		}
		for _, u := range g.Units {
			printUnit(u)
		}
		if g.Preview != "" {
			fmt.Fprintln(w, "  Conferir com crias-hubctl", g.Preview)
		}
	}
	fmt.Fprintln(w, "\nMaior consumo de RAM visível em system.slice")
	for _, u := range r.TopServices {
		printUnit(u)
	}
	fmt.Fprintf(w, "\nTimers habilitados, ativos ou com falha (%d)\n", len(r.Timers))
	for _, u := range r.Timers {
		printUnit(u)
	}
	fmt.Fprintln(w, "\nJournald e cache padrão do pacman")
	for _, s := range r.Storage {
		fmt.Fprintf(w, "  %s  |  %s", s.Path, s.Status)
		if s.Status == "ok" || s.Files > 0 {
			fmt.Fprintf(w, "  |  %.1f MiB em %d arquivos", float64(s.AllocatedBytes)/(1<<20), s.Files)
		}
		fmt.Fprintln(w)
	}
	for _, n := range r.Notes {
		fmt.Fprintln(w, n)
	}
}
func hostAudit(args []string) error {
	f := flag.NewFlagSet("host-audit", flag.ContinueOnError)
	asJSON := f.Bool("json", false, "relatório em JSON")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return errors.New("use host-audit [-json]")
	}
	r := collectAudit(os.DirFS("/"), runHost)
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	printAudit(os.Stdout, r)
	return nil
}
