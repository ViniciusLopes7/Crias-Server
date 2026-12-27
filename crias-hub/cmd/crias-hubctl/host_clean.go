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

type cleanupPlan struct {
	Bluetooth, Audio bool
	Packages         []string
	Active           []string
	Reinstall        []string
	Targets          []string `json:"-"`
	Confirm          string
	Applied          bool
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

func activeComponents(proc fs.FS, bt, audio bool) ([]string, error) {
	names := ""
	if bt {
		names = bluetoothProcesses
	}
	if audio {
		names += " " + audioProcesses
	}
	return activeNamed(proc, strings.Fields(names))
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

func reviewCleanup(run hostCommand, proc fs.FS, host string, bt, audio bool) (cleanupPlan, error) {
	p := cleanupPlan{Bluetooth: bt, Audio: audio, Packages: []string{}}
	inventory, err := cleanupInventory(run)
	if err != nil {
		return p, err
	}
	var names []string
	for _, row := range inventory {
		name, _, _ := strings.Cut(row, " ")
		if bt && slices.Contains(bluetoothTargets, name) || audio && slices.Contains(audioTargets, name) {
			p.Packages = append(p.Packages, row)
			names = append(names, name)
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
	p.Active, err = activeComponents(proc, bt, audio)
	if err != nil {
		return p, fmt.Errorf("processos indisponíveis: %w", err)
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

func cleanPackages(run hostCommand, proc fs.FS, host string, bt, audio bool, token string) (cleanupPlan, error) {
	p, err := reviewCleanup(run, proc, host, bt, audio)
	if err != nil || token == "" {
		return p, err
	}
	if p.Confirm == "" || p.Confirm != token {
		return p, errors.New("prévia indisponível ou alterada, repita sem confirmação")
	}
	if err = checkIdleGames(run); err != nil {
		return p, err
	}
	if p.Active, err = activeComponents(proc, bt, audio); err != nil || len(p.Active) > 0 {
		return p, errors.New("atividade mudou antes da remoção")
	}
	names := p.Targets
	fmt.Fprintln(os.Stderr, "Para reinstalar os pacotes, guarde o comando:", strings.Join(p.Reinstall, " "))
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
	p.Applied = true
	p.Confirm = ""
	return p, nil
}

func hostClean(args []string) error {
	f := flag.NewFlagSet("host-clean", flag.ContinueOnError)
	bt := f.Bool("bluetooth", false, "Bluetooth local")
	audio := f.Bool("audio", false, "servidores locais de áudio e PipeWire")
	confirm := f.String("confirm", "", "token da prévia")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || (!*bt && !*audio) {
		return errors.New("selecione -bluetooth, -audio ou ambos")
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
	if *bt {
		fmt.Fprintln(os.Stderr, "Confira se teclado, rede e acesso remoto independem do Bluetooth.")
	}
	if *audio {
		fmt.Fprintln(os.Stderr, "PipeWire também pode ser usado para vídeo e compartilhamento de tela. Confira as sessões locais.")
	}
	host := readSetting(os.DirFS("/"), "etc/machine-id")
	p, err := cleanPackages(runHost, os.DirFS("/proc"), host, *bt, *audio, *confirm)
	if err != nil {
		return err
	}
	if len(p.Active) > 0 {
		fmt.Fprintln(os.Stderr, "Componentes ativos. Encerre o uso local com segurança e repita a prévia. Nenhum processo foi interrompido.")
	}
	if len(p.Packages) == 0 {
		fmt.Fprintln(os.Stderr, "Nenhum pacote do grupo está instalado.")
	}
	if p.Confirm != "" {
		options := ""
		if p.Bluetooth {
			options += " -bluetooth"
		}
		if p.Audio {
			options += " -audio"
		}
		fmt.Fprintf(os.Stderr, "Após revisar, use o controlador do Hub como administrador com os argumentos host-clean%s -confirm %s\n", options, p.Confirm)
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
