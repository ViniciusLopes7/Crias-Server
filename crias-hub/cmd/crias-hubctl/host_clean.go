package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/term"
)

// Only dedicated server components. Never include shared libraries, drivers,
// firmware, the network stack or packages discovered by orphan detection.
var bluetoothTargets = strings.Fields("bluez bluez-utils bluez-obex blueman")
var audioTargets = strings.Fields("pulseaudio pulseaudio-bluetooth pulseaudio-alsa pulseaudio-jack pulseaudio-zeroconf pulseaudio-equalizer pulseaudio-lirc pulseaudio-rtp pipewire-pulse pipewire-alsa pipewire-jack pipewire-audio pipewire-media-session wireplumber pipewire")

type cleanupChoice struct{ Bluetooth, Audio, Printing bool }

func (c cleanupChoice) options() []string {
	var out []string
	if c.Bluetooth {
		out = append(out, "-bluetooth")
	}
	if c.Audio {
		out = append(out, "-audio")
	}
	if c.Printing {
		out = append(out, "-printing")
	}
	return out
}

func (c cleanupChoice) rules() []auditRule {
	var out []auditRule
	opts := c.options()
	for _, rule := range auditRules {
		if slices.Contains(opts, rule.option) {
			out = append(out, rule)
		}
	}
	return out
}

type cleanupPlan struct {
	cleanupChoice
	Comparison *cleanupComparison `json:",omitempty"`
	kept       []string
	Packages   []string
	Active     []string
	Reinstall  []string
	Targets    []string `json:"-"`
	Confirm    string
	Applied    bool
}

func cleanupInventory(run hostCommand) ([]string, error) {
	out, err := run(false, pacman, "-Q")
	if err != nil {
		return nil, fmt.Errorf("inventário do pacman: %w", err)
	}
	return packageRows(out)
}
func packageRows(out string) ([]string, error) {
	rows := strings.Split(strings.TrimSpace(out), "\n")
	seen := map[string]bool{}
	for i, row := range rows {
		fields := strings.Fields(row)
		if len(fields) != 2 || seen[fields[0]] {
			return nil, errors.New("inventário de pacotes vazio ou ambíguo")
		}
		seen[fields[0]] = true
		rows[i] = strings.Join(fields, " ")
	}
	slices.Sort(rows)
	return rows, nil
}

const bluetoothProcesses = "bluetoothd obexd blueman-applet"
const audioProcesses = "pipewire pipewire-pulse wireplumber pulseaudio pipewire-media-"

func activeComponents(proc fs.FS, choice cleanupChoice) ([]string, error) {
	var names []string
	for _, rule := range choice.rules() {
		names = append(names, strings.Fields(rule.processes)...)
	}
	return activeNamed(proc, names)
}
func activeNamed(proc fs.FS, names []string) ([]string, error) {
	dirs, err := fs.ReadDir(proc, ".")
	if err != nil {
		return nil, err
	}
	var active []string
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		if _, err := strconv.ParseUint(d.Name(), 10, 64); err != nil {
			continue
		}
		data, e := fs.ReadFile(proc, d.Name()+"/comm")
		if errors.Is(e, fs.ErrNotExist) {
			continue
		}
		if e != nil {
			return nil, e
		}
		name := strings.TrimSpace(string(data))
		if slices.Contains(names, name) {
			active = append(active, name)
		}
	}
	slices.Sort(active)
	return slices.Compact(active), nil
}

func reviewCleanup(run hostCommand, proc fs.FS, host string, choice cleanupChoice) (cleanupPlan, error) {
	p := cleanupPlan{cleanupChoice: choice, Packages: []string{}}
	inventory, err := cleanupInventory(run)
	if err != nil {
		return p, err
	}
	var names, allowed []string
	for _, rule := range choice.rules() {
		allowed = append(allowed, strings.Fields(rule.packages)...)
	}
	for _, row := range inventory {
		name, _, _ := strings.Cut(row, " ")
		if slices.Contains(allowed, name) {
			p.Packages = append(p.Packages, row)
			names = append(names, name)
		} else {
			p.kept = append(p.kept, row)
		}
	}
	if len(names) == 0 {
		return p, nil
	}
	if err = checkRemoval(run, names, p.Packages); err != nil {
		return p, err
	}
	p.Targets = names
	p.Reinstall = append([]string{pacman, "-S", "--needed"}, names...)
	p.Active, err = activeComponents(proc, choice)
	if err != nil {
		return p, fmt.Errorf("processos indisponíveis: %w", err)
	}
	if choice.Printing {
		busy, e := printingUnits(run)
		if e != nil {
			return p, e
		}
		p.Active = append(p.Active, busy...)
	}
	if len(p.Active) > 0 {
		return p, nil
	}
	if host == "" {
		return p, errors.New("identidade do host indisponível")
	}
	b, _ := json.Marshal(p)
	p.Confirm = sum(append(b, []byte("\x00"+host+"\x00"+strings.Join(inventory, "\n"))...))
	return p, nil
}

func cleanPackages(run hostCommand, root fs.FS, host string, choice cleanupChoice, token string) (cleanupPlan, error) {
	proc, err := fs.Sub(root, "proc")
	if err != nil {
		return cleanupPlan{}, err
	}
	p, err := reviewCleanup(run, proc, host, choice)
	if err != nil || token == "" {
		return p, err
	}
	if p.Confirm == "" || p.Confirm != token {
		return p, errors.New("prévia indisponível ou alterada, repita sem confirmação")
	}
	if err = checkIdleGames(run); err != nil {
		return p, err
	}
	if p.Active, err = activeComponents(proc, choice); err != nil || len(p.Active) > 0 {
		return p, errors.New("atividade mudou antes da remoção")
	}
	if choice.Printing {
		if busy, e := printingUnits(run); e != nil || len(busy) > 0 {
			return p, errors.New("confira o estado dos serviços de impressão")
		}
		if e := checkPrintQueue(root); e != nil {
			return p, e
		}
	}
	names := p.Targets
	fmt.Fprintln(os.Stderr, "Para reinstalar os pacotes, guarde o comando:", strings.Join(p.Reinstall, " "))
	before := captureUsage()
	if _, err = run(true, pacman, append([]string{"-R"}, names...)...); err != nil {
		return p, fmt.Errorf("remoção cancelada ou incompleta, confira o inventário: %w", err)
	}
	rows, err := cleanupInventory(run)
	if err != nil {
		return p, err
	}
	for _, row := range rows {
		name, _, _ := strings.Cut(row, " ")
		if slices.Contains(names, name) {
			return p, fmt.Errorf("remoção não confirmada, %s continua instalado", name)
		}
	}
	if !slices.Equal(p.kept, rows) {
		return p, errors.New("inventário divergente após a operação, confira o histórico do pacman")
	}
	p.Comparison = compareUsage(before, captureUsage())
	p.Applied = true
	p.Confirm = ""
	return p, nil
}

func hostClean(args []string) error {
	f := flag.NewFlagSet("host-clean", flag.ContinueOnError)
	var choice cleanupChoice
	f.BoolVar(&choice.Bluetooth, "bluetooth", false, "Bluetooth local")
	f.BoolVar(&choice.Audio, "audio", false, "servidores locais de áudio e PipeWire")
	f.BoolVar(&choice.Printing, "printing", false, "impressão local CUPS")
	confirm := f.String("confirm", "", "token da prévia")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || len(choice.options()) == 0 {
		return errors.New("selecione -bluetooth, -audio ou -printing")
	}
	if _, err := os.Stat("/etc/arch-release"); err != nil {
		return errors.New("host-clean requer Arch Linux")
	}
	if *confirm != "" {
		if os.Getuid() != 0 || os.Geteuid() != 0 || !term.IsTerminal(int(os.Stdin.Fd())) {
			return errors.New("confirmação requer administrador em terminal interativo")
		}
		lock, err := lockHost()
		if err != nil {
			return err
		}
		defer lock.Close()
	}
	if choice.Bluetooth {
		fmt.Fprintln(os.Stderr, "Confira se teclado, rede e acesso remoto independem do Bluetooth.")
	}
	if choice.Audio {
		fmt.Fprintln(os.Stderr, "PipeWire também pode ser usado para vídeo e compartilhamento de tela. Confira as sessões locais.")
	}
	if choice.Printing {
		fmt.Fprintln(os.Stderr, "O Hub verifica serviços, sockets e a fila padrão do CUPS. Confira filas personalizadas antes de confirmar.")
	}
	host := readSetting(os.DirFS("/"), "etc/machine-id")
	p, err := cleanPackages(runHost, os.DirFS("/"), host, choice, *confirm)
	if err != nil {
		return err
	}
	if len(p.Active) > 0 {
		fmt.Fprintln(os.Stderr, "Componentes ativos ou habilitados. Revise o uso e a ativação automática antes de repetir. Nenhum processo foi interrompido.")
	}
	if len(p.Packages) == 0 {
		fmt.Fprintln(os.Stderr, "Nenhum pacote do grupo está instalado.")
	}
	if p.Confirm != "" {
		options := " " + strings.Join(choice.options(), " ")
		fmt.Fprintf(os.Stderr, "Após revisar, use o controlador do Hub como administrador com os argumentos host-clean%s -confirm %s\n", options, p.Confirm)
	}
	if p.Applied {
		fmt.Fprintln(os.Stderr, "Comparison mostra RAM disponível e espaço livre em /usr, em MiB. Delta inclui outras atividades do host.")
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(p)
}

func checkRemoval(run hostCommand, names, expected []string) error {
	// Ask pacman to prepare the same non-recursive transaction. A blocked
	// dependency must never be "fixed" by adding more targets automatically.
	out, err := run(false, pacman, append([]string{"-Rp", "--print-format", "%n %v"}, names...)...)
	if err != nil {
		return fmt.Errorf("remoção recusada pelo pacman, confira dependências e revise um grupo por vez: %w", err)
	}
	actual, err := packageRows(out)
	if err != nil || !slices.Equal(actual, expected) {
		return errors.New("alvos ou versões divergentes na prévia do pacman")
	}
	return nil
}
