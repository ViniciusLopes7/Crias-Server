package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/hubversion"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"golang.org/x/term"
)

// One description drives help, the interactive toolbox and completion.
// Fields in brackets are optional. Never interpret user input as shell code.
type hubAction struct{ name, fields, label string }

var actions = []hubAction{
	{"setup", "", "Primeira instalação guiada"},
	{"install", "[VERSÃO_OU_MRPACK]", "Criar instância Minecraft"},
	{"play", "", "Painel de instâncias"},
	{"session", "", "Sessão local de comandos"},
	{"switch", "ID", "Selecionar e confirmar início local exclusivo"},
	{"list", "", "Catálogo de instâncias"},
	{"path", "ID", "Pasta da instância"},
	{"manage", "ID", "Arquivos, voz, Chunky e configurações"},
	{"console", "ID", "Console RCON da instância"},
	{"status", "[ID]", "Serviços systemd"},
	{"services", "", "Painel systemd"},
	{"start", "ID", "Iniciar serviço systemd"},
	{"stop", "ID", "Parar serviço systemd"},
	{"restart", "ID", "Reiniciar serviço systemd"},
	{"logs", "ID [MODO]", "Journal • recent, boot, alerts ou follow"},
	{"backup", "ID", "Criar backup"},
	{"versions", "ID", "Versões e tokens de backup"},
	{"restore", "ID TOKEN", "Restaurar backup"},
	{"rollback", "ID GERAÇÃO", "Reverter atualização de modpack"},
	{"archive", "ID COFRE [TOKEN]", "Arquivar ZIP em pasta privada (0700)"},
	{"export", "ID PASTA [TOKEN]", "Exportar instância"},
	{"verify", "ZIP SHA256", "Verificar arquivo ZIP"},
	{"recover", "PASTA_NOVA ZIP SHA256", "Recuperar ZIP em área separada"},
	{"import", "PERFIL_JSON PASTA", "Importar servidor"},
	{"storage", "ID", "Uso de disco"},
	{"compact", "ID [CÓDIGO]", "Compactar armazenamento"},
	{"prune", "ID BACKUPS HISTÓRICO [CÓDIGO]", "Revisar retenção"},
	{"clean-temp", "ID [CÓDIGO]", "Limpar temporários"},
	{"tune", "ID [CÓDIGO]", "Ajustar perfil de recursos"},
	{"doctor", "[ID]", "Auditar host ou diagnosticar instância"},
	{"monitor", "", "Telemetria"},
	{"hardware", "", "Relatório do hardware"},
	{"optimize", "[PERFIL]", "Prévia de CPU • eco, balanced ou performance"},
	{"clean", "", "Assistente de limpeza do host"},
	{"terraria", "", "Instalar ou administrar Terraria"},
	{"search", "TEXTO", "Pesquisar no Modrinth"},
	{"releases", "PROJETO [MINECRAFT] [LOADER]", "Versões do projeto no Modrinth"},
	{"fetch", "PROJETO DESTINO [VERSÃO]", "Baixar modpack do Modrinth"},
	{"java", "VERSÃO_OU_MRPACK", "Java recomendado"},
	{"profile", "NOVO_NOME", "Sugerir perfil de instância"},
	{"info", "", "Estado da instalação do Hub"},
	{"update", "ZIP SHA256", "Atualizar Hub com pacote nativo"},
	{"revert", "", "Reverter o próprio Hub"},
	{"version", "", "Versão do Hub"},
	{"shell", "AÇÃO", "Atalhos do terminal • install ou remove"},
	{"uninstall", "", "Desativar Hub local e preservar dados"},
}

func (a hubAction) takesID() bool { return strings.HasPrefix(a.fields, "ID") || a.fields == "[ID]" }

func hubHelp() {
	fmt.Println("Crias Hub • hub abre o painel | hub COMANDO [argumentos]")
	for _, a := range actions {
		fmt.Printf("  %-37s %s\n", a.name+" "+a.fields, a.label)
	}
	fmt.Println("  hub mc ...    Instâncias avançadas\n  hub ctl ...   Controlador completo (hub ctl --help)")
}
func findAction(name string) (hubAction, bool) {
	for _, a := range actions {
		if a.name == name {
			return a, true
		}
	}
	return hubAction{}, false
}
func hubMain(args []string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// /ROOT/.crias-native/DIGEST/bin/crias-hubctl, even through a custom symlink.
	store := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if filepath.Base(store) != ".crias-native" {
		return errors.New("execute o Hub instalado")
	}
	return unified(filepath.Dir(store), args)
}
func child(path string, args ...string) error {
	cmd := exec.Command(path, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
func unified(root string, args []string) error { return dispatch(root, args, false) }
func dispatch(root string, args []string, pretty bool) error {
	if os.Getuid() == 0 || os.Geteuid() != os.Getuid() {
		return errors.New("use hub sem sudo")
	}
	if len(args) == 0 {
		return welcome([]string{"-root", root})
	}
	name, v := args[0], args[1:]
	area := filepath.Join(root, "instances")
	tui := filepath.Join(root, "native/bin", binary)
	// A direct invocation has no parent menu to resume. Hand off the
	// terminal and signals without retaining a second Go runtime.
	openTUI := func(argv ...string) error {
		if pretty {
			return child(tui, argv...)
		}
		return syscall.Exec(tui, append([]string{tui}, argv...), os.Environ())
	}
	mc := func(a ...string) error {
		argv := append([]string{"--instances", area}, a...)
		if pretty && len(a) > 0 {
			switch a[0] {
			case "diagnose", "services", "service", "versions", "profile", "tune", "clean-temp", "compact", "prune", "storage", "archive":
				return reportChild(tui, true, argv...)
			case "backup", "export", "restore", "import", "rollback":
				return reportChild(tui, false, argv...)
			}
		}
		return openTUI(argv...)
	}
	switch name {
	case "-h", "--help", "help":
		hubHelp()
		return nil
	case "--version":
		name = "version"
	case "__complete":
		return completeHub(area, v)
	case "shell":
		if len(v) != 1 || (v[0] != "install" && v[0] != "remove") {
			return errors.New("use hub shell install|remove")
		}
		return registerHub(root, v[0] == "remove")
	case "ctl":
		return run(v)
	case "mc":
		return mc(v...)
	}
	a, ok := findAction(name)
	if !ok {
		return fmt.Errorf("comando desconhecido %q • use hub help", name)
	}
	fields := strings.Fields(a.fields)
	if len(v) > len(fields) || len(v) < len(fields) && !strings.HasPrefix(fields[len(v)], "[") {
		return fmt.Errorf("uso: hub %s %s", name, a.fields)
	}
	id := ""
	if len(v) > 0 {
		id = v[0]
	}
	if a.takesID() && len(v) > 0 && !instances.ValidID(id) {
		return errors.New("ID inválido")
	}
	switch name {
	case "list":
		s, err := instances.Open(area)
		if err != nil {
			return err
		}
		defer s.Close()
		if len(s.Entries) == 0 {
			fmt.Println("Nenhuma instância cadastrada. Use hub install.")
			return nil
		}
		fmt.Printf("%-24s  %-8s  %-12s  %s\n", "Instância", "Porta", "Limite MiB", "Mundo")
		for _, srv := range s.Fleet(0).Servers {
			fmt.Printf("%-24s  %-8d  %-12d  %s\n", srv.ID, srv.Game, srv.Limit, srv.World)
		}
		return nil
	case "uninstall":
		fmt.Println("Remove o atalho e desativa a instalação local. Preserva mundos, backups, imagens, serviços systemd e a cópia administrativa.")
		if !confirmHub(root, "desinstalar", pretty) {
			return errors.New("operação cancelada")
		}
		return imageTransaction("native-detach", root, ".crias-native", "native", false, nil)
	case "version":
		fmt.Println(hubversion.String("hub"))
		return nil
	case "setup":
		if pretty {
			return welcome([]string{"-root", root, "-choice", "0"})
		}
		return welcome([]string{"-root", root, "-guided"})
	case "terraria", "clean":
		choice := "3"
		if name == "clean" {
			choice = "5"
		}
		return welcome([]string{"-root", root, "-choice", choice})
	case "install":
		p := []string{"setup", "auto"}
		if len(v) > 0 {
			_, seed, err := firstGame("1", id)
			if err != nil {
				return err
			}
			p = append(p, seed...)
		}
		return mc(p...)
	case "play":
		return mc("live", "auto")
	case "session":
		return mc("session", "auto")
	case "switch":
		return mc("switch", "auto", id)
	case "services":
		return mc("host")
	case "status":
		if id == "" {
			return mc("services")
		}
		if pretty {
			return reportChild(filepath.Join(root, "native/bin", controller), true, "service-status", "minecraft@"+id)
		}
		return run([]string{"service-status", "minecraft@" + id})
	case "start", "stop", "restart":
		unit := "minecraft@" + id + ".service"
		if !confirmHub(name+" "+unit, unit, pretty) {
			return errors.New("operação cancelada • confirme a unidade em terminal interativo")
		}
		return mc("service", name, id, "--confirm", unit)
	case "manage", "console":
		s, err := instances.Open(area)
		if err != nil {
			return err
		}
		defer s.Close()
		dir, err := s.Path(id)
		if err != nil {
			return err
		}
		if name == "manage" {
			return panel([]string{"-game", "minecraft", "-dir", dir})
		}
		if pretty && amethystUI() {
			return rconPanel(dir, s.Entries[id].Server.RCON)
		}
		return run([]string{"console", "-dir", dir, "-port", strconv.Itoa(s.Entries[id].Server.RCON)})
	case "restore", "rollback", "revert", "update":
		if name == "rollback" {
			fmt.Println("O mundo também volta ao backup pré-atualização.")
		}
		summary := strings.Join(args, " ")
		if name == "rollback" {
			summary += "\nO mundo também volta ao backup pré-atualização."
		}
		if !confirmHub(summary, name, pretty) {
			return errors.New("operação cancelada • confirme em terminal interativo")
		}
		switch name {
		case "restore":
			return mc(name, id, v[1])
		case "rollback":
			return mc(name, id, "--confirm", v[1])
		case "revert":
			return nativeCommand("native-rollback", []string{"-root", root})
		default:
			return nativeCommand("native-update", []string{"-root", root, "-file", id, "-sha256", v[1]})
		}
	case "info":
		return nativeCommand("native-status", []string{"-root", root})
	case "verify":
		if pretty {
			return reportChild(tui, true, "--instances", id, "verify-zip", v[1])
		}
		return child(tui, "--instances", id, "verify-zip", v[1])
	case "recover":
		if pretty {
			return reportChild(tui, false, "--instances", id, "recover-zip", v[1], v[2])
		}
		return child(tui, "--instances", id, "recover-zip", v[1], v[2])
	case "tune", "compact", "prune", "clean-temp":
		if len(v) == len(fields) {
			v = append(slices.Clone(v[:len(v)-1]), "--confirm", v[len(v)-1])
		}
	case "doctor":
		if id == "" {
			return hostAudit(nil)
		}
		return mc("diagnose", id)
	case "monitor":
		return openTUI("--telemetry")
	case "hardware":
		return run([]string{"hardware-report"})
	case "optimize":
		if id == "" {
			id = "balanced"
		}
		return runtimeTuning([]string{"-profile", id})
	case "java":
		flag := "-version"
		if strings.HasSuffix(id, ".mrpack") {
			flag = "-file"
		}
		return run([]string{"java-plan", flag, id})
	case "releases":
		opts := []string{"versions", "-project", id}
		if len(v) > 1 {
			opts = append(opts, "-minecraft", v[1])
		}
		if len(v) > 2 {
			opts = append(opts, "-loader", v[2])
		}
		return modrinth(opts)
	case "fetch":
		opts := []string{"fetch", "-project", id, "-output", v[1]}
		if len(v) > 2 {
			opts = append(opts, "-version", v[2])
		}
		return modrinth(opts)
	case "search":
		return modrinth([]string{"search", "-query", id})
	}
	return mc(append([]string{name}, v...)...)
}
func confirmHub(action, word string, panel bool) bool {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return false
	}
	if panel && amethystUI() {
		v, ok := field("Confirmar operação", "Digite "+word+" para confirmar", action, "", true, false)
		return ok && v == word
	}
	fmt.Printf("%q • digite %s para confirmar > ", action, word)
	var got string
	n, err := fmt.Scanln(&got)
	return n == 1 && err == nil && got == word
}

var errReload = errors.New("instalação alterada")

// Keep interactive actions in the same dispatch table as the CLI. Each
// prompt supplies exactly one argument, so paths may contain spaces.
func toolbox(root string, ask func(string) string) error {
	var categories []option
	for i, g := range groups {
		key := strconv.Itoa(i + 1)
		categories = append(categories, option{key, key + "  " + g.title, g.commands})
	}
	categories = append(categories, option{"7", "7  Atualizar pelo GitHub", "Versões oficiais do Hub"}, option{"8", "8  Selecionar modpack", "Navegar por arquivos .mrpack"}, option{"9", "9  Discord e acesso remoto", "Configurar integração, Tailscale e SSH"})
	if amethystUI() {
		categories = append(categories, option{"10", "10  Operações avançadas", "Instâncias, configurações de mods, cópias e sistema"})
	}
	lastAction := make([]string, len(groups))
	var last string
	group := -1
	for {
		var choice string
		if group < 0 {
			choice = pickFrom("Ferramentas", "Escolha uma categoria", categories, ask, &last)
			if choice == "" || choice == "q" {
				return nil
			}
			if choice == "10" && amethystUI() {
				if err := advancedTools(root, ask); err != nil {
					presentError(err)
				}
				continue
			}
			if choice == "7" || choice == "8" || choice == "9" {
				var err error
				switch choice {
				case "7":
					err = releaseMenu(root, ask)
				case "8":
					var path string
					path, err = browse("", ".mrpack", false, ask)
					if err == nil && path != "" {
						err = panelRun(root, []string{"install", path})
					}
				case "9":
					err = remoteMenu(root, ask)
				}
				if errors.Is(err, errReload) {
					return err
				}
				if err != nil {
					presentError(err)
				}
				ask("Enter para continuar")
				continue
			}
			if n, e := strconv.Atoi(choice); e == nil && n >= 1 && n <= len(groups) {
				group = n - 1
				continue
			}
		} else {
			g := groups[group]
			names := strings.Fields(g.commands)
			var items []option
			for i, name := range names {
				a, _ := findAction(name)
				items = append(items, option{name, fmt.Sprintf("%2d  %s", i+1, a.label), "hub " + name + " " + a.fields})
			}
			choice = pickFrom(g.title, "Digite um comando ou use as setas", items, ask, &lastAction[group])
			if choice == "" || choice == "q" {
				group = -1
				continue
			}
			if i, e := strconv.Atoi(choice); e == nil && i >= 1 && i <= len(names) {
				choice = names[i-1]
			}
		}
		a, ok := findAction(choice)
		if !ok {
			fmt.Println("Ação inválida")
			continue
		}
		args := []string{choice}
		cancel := false
		for _, field := range strings.Fields(a.fields) {
			if field == "[CÓDIGO]" && amethystUI() {
				break
			}
			var values []string
			area := filepath.Join(root, "instances")
			switch field {
			case "ID", "[ID]":
				values = hubIDs(area)
				if len(values) == 0 {
					if field == "ID" {
						_ = present("Catálogo vazio", "Crie uma instância em Instalar.")
						cancel = true
					}
					break
				}
			case "[PERFIL]":
				values = []string{"balanced", "eco", "performance"}
			case "[MODO]":
				values = []string{"recent", "boot", "alerts", "follow"}
			case "AÇÃO":
				values = []string{"install", "remove"}
			case "TOKEN", "[TOKEN]":
				if len(args) > 1 {
					if st, err := instances.Open(area); err == nil {
						if e := st.Entries[args[1]]; e != nil {
							values = slices.Clone(e.BackupOrder)
							slices.Reverse(values)
						}
						st.Close()
					}
				}
			}
			if cancel || field == "[ID]" && len(values) == 0 {
				break
			}
			optional := strings.HasPrefix(field, "[")
			var val string
			if len(values) > 0 {
				val = chooseValue(a.label+" • "+field, values, optional, ask)
				if val == skipField {
					break
				}
				if val == "" && interactiveMenu() {
					cancel = true
					break
				}
			} else {
				if field == "ZIP" || field == "PERFIL_JSON" || field == "COFRE" {
					var err error
					val, err = browse("", map[string]string{"ZIP": ".zip", "PERFIL_JSON": ".json"}[field], field == "COFRE", ask)
					if err != nil {
						presentError(err)
						cancel = true
						break
					}
				} else {
					if amethystUI() {
						value, ok := toolField(a, field, args[1:], optional)
						if !ok {
							cancel = true
							break
						}
						val = value
					} else {
						val = ask(field + " (Enter pula opcional ou cancela)")
					}
				}
			}
			if val == "" {
				cancel = !optional
				break
			}
			args = append(args, val)
		}
		if !cancel {
			if !amethystUI() {
				fmt.Println("Comando • hub " + choice + " " + a.fields)
			}
			if err := panelRun(root, args); err != nil {
				presentError(err)
			} else if choice == "uninstall" || choice == "update" || choice == "revert" {
				return errReload
			}
			if ask("Enter para continuar ou q para voltar") == "q" {
				return nil
			}
		}
	}
}

var groups = []struct{ title, commands string }{
	{"Minecraft e sessão local", "install play session switch list path manage console import profile java"},
	{"Serviços systemd", "services status start stop restart logs"},
	{"Backups, versões e recuperação", "backup versions restore rollback archive export verify recover"},
	{"Recursos e manutenção", "monitor hardware doctor optimize clean tune storage compact prune clean-temp"},
	{"Modrinth e Terraria", "search releases fetch terraria"},
	{"Hub e terminal", "setup info version update revert shell uninstall"},
}
