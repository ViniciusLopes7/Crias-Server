package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	wire "encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"golang.org/x/term"
)

// A standalone installer is the exact release controller, its native ZIP,
// the ZIP length and a checksum. The external release hash covers all bytes.
const footerSize = 8 + sha256.Size

func quickPack(args []string) error {
	f := flag.NewFlagSet("quick-pack", flag.ContinueOnError)
	file := f.String("file", "", "ZIP nativo da mesma compilação")
	output := f.String("output", "", "novo instalador")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || *output == "" || *file == "" {
		return errors.New("informe -file e -output")
	}
	raw, err := safefs.Local(*file, maxAsset)
	if err != nil {
		return err
	}
	pair, err := readNative(raw)
	if err != nil {
		return err
	}
	if _, err = pair.revision(); err != nil {
		return err
	}
	self, err := os.ReadFile("/proc/self/exe")
	if err != nil {
		return err
	}
	if !bytes.Equal(self, pair[controller]) {
		return errors.New("use o controlador incluído no ZIP")
	}
	dest, err := filepath.Abs(*output)
	if err != nil {
		return err
	}
	dir := filepath.Dir(dest)
	if err = safefs.SafeDir(dir, false); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".quick-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	digest := sha256.Sum256(raw)
	footer := wire.BigEndian.AppendUint64(nil, uint64(len(raw)))
	for _, part := range [][]byte{self, raw, footer, digest[:]} {
		if _, err = tmp.Write(part); err != nil {
			tmp.Close()
			return err
		}
	}
	if err = tmp.Chmod(0700); err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	if err = os.Link(tmp.Name(), dest); err != nil {
		return err
	}
	return safefs.SyncDir(dir)
}

func embeddedZIP(r io.ReaderAt, size int64) ([]byte, error) {
	var trailer [footerSize]byte
	if size <= footerSize {
		return nil, errors.New("instalador truncado")
	}
	if _, err := r.ReadAt(trailer[:], size-footerSize); err != nil {
		return nil, err
	}
	n := wire.BigEndian.Uint64(trailer[:8])
	if n == 0 || n > maxAsset || int64(n) >= size-footerSize {
		return nil, errors.New("instalador inválido ou incompleto")
	}
	raw := make([]byte, n)
	if _, err := r.ReadAt(raw, size-footerSize-int64(n)); err != nil {
		return nil, err
	}
	hash := sha256.Sum256(raw)
	if !bytes.Equal(hash[:], trailer[8:]) {
		return nil, errors.New("SHA-256 interno divergente")
	}
	return raw, nil
}

func quickInstall(args []string) error {
	if os.Getuid() == 0 || os.Getuid() != os.Geteuid() {
		return errors.New("execute o instalador com a conta comum, sem sudo")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	f := flag.NewFlagSet("crias-install", flag.ContinueOnError)
	root := f.String("root", filepath.Join(home, ".local/share/crias-hub"), "pasta privada do Hub")
	update := f.Bool("update", false, "atualizar instalação existente")
	guided := f.Bool("guided", false, "abrir a primeira instalação guiada")
	noShell := f.Bool("no-shell", false, "não registrar hub e Tab no terminal")
	noOpen := f.Bool("no-open", false, "instalar sem abrir o painel")
	if err = f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || !filepath.IsAbs(*root) || filepath.Clean(*root) != *root || *root == "/" {
		return errors.New("use uma pasta privada absoluta")
	}
	self, err := os.Open("/proc/self/exe")
	if err != nil {
		return err
	}
	defer self.Close()
	st, err := self.Stat()
	if err != nil {
		return err
	}
	raw, err := embeddedZIP(self, st.Size())
	if err != nil {
		return err
	}
	action := "native-install"
	if *update {
		action = "native-update"
	}
	if err = imageTransaction(action, *root, ".crias-native", "native", true, func(dir string) error { return assembleNative(dir, raw) }); err != nil {
		return err
	}
	tui := filepath.Join(*root, "native/bin", binary)
	area := filepath.Join(*root, "instances")
	ctl := filepath.Join(*root, "native/bin", controller)
	if !*noShell {
		if err := installShell(*root); err != nil {
			return err
		}
	}
	fmt.Printf("Hub instalado em %q\n", *root)
	if *noShell {
		fmt.Printf("Menu: %q welcome -root %q\nPainel: %q --instances %q live auto\n", ctl, *root, tui, area)
	} else {
		fmt.Println("Abra outro terminal e digite hub. Use Tab para completar comandos e instâncias. Agora: ~/.local/bin/hub")
	}
	if *noOpen || !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return nil
	}
	argv := []string{ctl, "welcome", "-root", *root}
	if *guided {
		argv = append(argv, "-guided")
	}
	return syscall.Exec(ctl, argv, os.Environ())
}

func installShell(root string) error {
	if err := registerHub(root, false); err != nil {
		ctl := filepath.Join(root, "native/bin", controller)
		return fmt.Errorf("arquivos instalados em %q, integração do terminal incompleta: %w. Após corrigir, execute %q hub shell install", root, err, ctl)
	}
	return nil
}

func welcome(args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	f := flag.NewFlagSet("welcome", flag.ContinueOnError)
	direct := f.String("choice", "", "atalho de menu")
	guided := f.Bool("guided", false, "abrir a primeira instalação guiada")
	root := f.String("root", filepath.Join(home, ".local/share/crias-hub"), "raiz do Hub")
	if err = f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || os.Getuid() == 0 || os.Geteuid() != os.Getuid() || !filepath.IsAbs(*root) || !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("use um terminal sem sudo e uma pasta absoluta")
	}
	if err = imageTransaction("native-verify", *root, ".crias-native", "native", false, nil); err != nil {
		return err
	}
	h, err := instances.Resources()
	if err != nil {
		return err
	}
	fmt.Printf("\nCRIAS HUB  /  %s  |  RAM %d MiB  |  CPU %d%%\nDisponível agora %d MiB  |  orçamento de jogos %d MiB\n", h.Tier, h.MemoryMiB, h.CPUPercent, h.AvailableMiB, h.GameBudgetMiB)
	in := bufio.NewScanner(os.Stdin)
	ask := askTerminal(in)
	if *guided || *direct != "" {
		return welcomeChoice(*root, *direct, *guided, h, ask, in)
	}
	var last string
	var dash dashboard
	for {
		summary := fmt.Sprintf("%s  •  partida agora %d MiB  •  jogos até %d MiB", h.Tier, h.StartBudget(), h.GameBudgetMiB)
		var choice string
		if interactiveMenu() && os.Getenv("HUB_UI") != "classic" {
			choice, err = dash.choose(*root, h, ask)
			if err != nil {
				return err
			}
		} else {
			choice = pickFrom("Início", summary, homeMenu, ask, &last)
		}
		if choice == "" || choice == "q" {
			return in.Err()
		}
		switch choice {
		case "refresh":
			err = nil
		case "ram":
			err = dash.editMemory(*root)
		case "proc":
			err = processMenu()
		case "open":
			err = child(filepath.Join(*root, "native/bin", binary), "--instances", filepath.Join(*root, "instances"), "focus", "auto", dash.selected)
		case "7":
			err = panelRun(*root, []string{"monitor"})
		case "8":
			err = operations(*root, ask)
		case "9":
			err = toolbox(*root, ask)
			if errors.Is(err, errReload) {
				fmt.Println("Instalação alterada. Abra novamente o Hub para usar a versão ativa.")
				return nil
			}
		default:
			err = welcomeChoice(*root, choice, false, h, ask, in)
		}
		if err != nil {
			presentError(err)
		}
		if interactiveMenu() && (err != nil || choice == "3" || choice == "4" || choice == "5" || choice == "6") {
			ask("Enter para voltar ao início")
		}
		if current, e := instances.Resources(); e == nil {
			h = current
		}
	}
}

func welcomeChoice(root string, choice string, guided bool, h instances.ResourceReport, ask func(string) string, in *bufio.Scanner) error {
	var err error
	var seed []string
	if guided {
		choice = "0"
	}
	if choice == "0" {
		_, archErr := os.Stat("/etc/arch-release")
		w := firstWizard{ask: ask, run: runHost, arch: archErr == nil, root: root}
		if interactiveMenu() {
			w.source = func() (string, error) { return guidedSource(ask) }
			w.game = func() string {
				return pick("Primeira instalação", "1/5  •  Jogo", []option{{"1", "1  Minecraft", "Servidor limpo ou modpack"}, {"3", "3  Terraria", "Servidor dedicado"}}, ask)
			}
		}
		choice, seed, err = w.start(h)
		if err != nil || in.Err() != nil {
			return errors.Join(err, in.Err())
		}
	}
	switch choice {
	case "6":
		if amethystUI() {
			return reportChild("/proc/self/exe", false, "host-audit")
		}
		return hostAudit(nil)
	case "5":
		return cleanupWizard(ask)
	case "4":
		if amethystUI() {
			return machineMenu(root, h, ask)
		}
		fmt.Println(strings.Join(instances.HostLines(), "\n"))
		fmt.Println("ZRAM opcional para o próximo boot com crias-hubctl host-zram")
		choice := chooseValue("Perfil de CPU para prévia", []string{"eco", "balanced", "performance"}, false, ask)
		if choice == "" {
			return in.Err()
		}
		return panelRun(root, []string{"optimize", choice})
	case "1", "2":
		tui := filepath.Join(root, "native/bin", binary)
		mode := "live"
		if choice == "1" {
			mode = "setup"
		}
		argv := append([]string{"--instances", filepath.Join(root, "instances"), mode, "auto"}, seed...)
		if guided {
			return syscall.Exec(tui, append([]string{tui}, argv...), os.Environ())
		}
		return child(tui, argv...)
	case "3":
		dir, install, e := terrariaMenu(root, h, ask)
		if e != nil || !install {
			return e
		}
		build := ask("Build oficial do Terraria (exemplo 1449, Enter cancela)")
		if build == "" {
			return in.Err()
		}
		opts := []string{"-game", "terraria", "-official", "-build", build, "-output", dir}
		var preview bytes.Buffer
		if err = gameInstall("setup", opts, &preview); err != nil {
			return err
		}
		var plan setupResult
		if err = json.Unmarshal(preview.Bytes(), &plan); err != nil {
			return err
		}
		if reviewInput(ask, fmt.Sprintf("Terraria %s | porta %d | %d jogadores\nPasta %q\nSHA-256 %s\n%s\n", build, plan.Server.Port, plan.Server.Players, dir, plan.Server.SHA256, plan.Network), "Digite instalar para confirmar") != "instalar" {
			return in.Err()
		}
		if err = gameInstall("setup", append(opts, "-confirm", plan.Confirm), os.Stdout); err != nil {
			return err
		}
		return panel([]string{"-game", "terraria", "-dir", dir})
	case "", "q":
		return in.Err()
	default:
		return errors.New("opção inválida")
	}
}
