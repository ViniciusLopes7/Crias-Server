package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

type firstWizard struct {
	game   func() string
	source func() (string, error)
	ask    func(string) string
	run    hostCommand
	arch   bool
	root   string
	done   []string
	notes  []string
}

func firstGame(game, source string) (plan, []string, error) {
	if game == "3" {
		p, e := dependencies([]string{"-game", "terraria"})
		return p, nil, e
	}
	if game != "1" {
		return plan{}, nil, errors.New("jogo inválido")
	}
	if source == "" {
		return plan{}, nil, nil
	}
	opt := "-version"
	if strings.HasSuffix(source, ".mrpack") {
		path, e := filepath.Abs(source)
		if e != nil {
			return plan{}, nil, e
		}
		opt, source = "-mrpack", path
	}
	if len(source) > 4096 || strings.IndexFunc(source, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return plan{}, nil, errors.New("origem inválida")
	}
	seed := []string{opt, source}
	p, e := dependencyPlan(append([]string{"-game", "minecraft"}, seed...), true)
	return p, seed, e
}

func (w *firstWizard) start(h instances.ResourceReport) (string, []string, error) {
	fmt.Println("\n[1/5] Jogo  |  q sai sem desfazer ações já confirmadas")
	var game string
	if w.game != nil {
		game = w.game()
	} else {
		game = w.ask("1 Minecraft  ·  3 Terraria  ·  Enter sai")
	}
	if game == "" || game == "q" {
		return "", nil, nil
	}
	source := ""
	if game == "1" {
		if h.GameBudgetMiB < 1024 {
			return "", nil, errors.New("Minecraft exige pelo menos 1024 MiB após a reserva do host")
		}
		if w.source != nil {
			var err error
			source, err = w.source()
			if err != nil {
				return "", nil, err
			}
		} else {
			source = w.ask("Versão Vanilla ou caminho .mrpack ( / abre arquivos )  ·  Enter para Modrinth, outros loaders ou retomada")
		}
		if source == "/" {
			var err error
			source, err = browse("", ".mrpack", false, w.ask)
			if err != nil || source == "" {
				return "", nil, err
			}
		}
		if source == "q" {
			return "", nil, nil
		}
	}
	p, seed, err := firstGame(game, source)
	if err != nil {
		return "", nil, err
	}
	fmt.Println("[2/5] Diagnóstico")
	fmt.Printf("Reserva base %d MiB para sistema, Hub e serviços  |  teto de partida agora %d MiB\n", h.HostReserve(), h.StartBudget())
	if p.Java > 0 {
		fmt.Printf("Minecraft %s  |  Java %d recomendado\n", p.Version, p.Java)
	} else if game == "1" {
		fmt.Println("Java depende da versão. Confira o runtime no painel antes de iniciar.")
	}
	if w.arch {
		audit := collectAudit(os.DirFS("/"), w.run)
		fmt.Printf("Auditoria  |  %d serviços em destaque  |  %d timers\n", len(audit.TopServices), len(audit.Timers))
		var details string
		if w.graphical() {
			details = pick("Primeira instalação · 2/5", fmt.Sprintf("RAM para partida %d MiB · %d serviços · %d timers", h.StartBudget(), len(audit.TopServices), len(audit.Timers)), []option{{"next", "Continuar", "Revisar a preparação do host"}, {"detalhes", "Ver auditoria", "Consultar os resultados antes de continuar"}}, w.ask)
			if details == "" {
				return "", nil, nil
			}
		} else {
			details = w.ask("Digite detalhes para ver a auditoria ou Enter para continuar")
		}
		switch details {
		case "q":
			return "", nil, nil
		case "detalhes":
			if w.graphical() {
				var text strings.Builder
				printAudit(&text, audit)
				if err := showReport("Auditoria do sistema", []string{text.String()}); err != nil {
					return "", nil, err
				}
			} else {
				printAudit(os.Stdout, audit)
			}
		}
		if !w.prepareAdmin(systemAdmin()) {
			return "", nil, nil
		}
		fmt.Println("[3/5] Limpeza opcional  |  confira teclado, rede, áudio e filas antes de remover")
		cancelled := false
		args, e := cleanupSelection(audit, func(string) string {
			v := w.ask("Grupos separados por espaço ou Enter para pular")
			if v == "q" {
				cancelled = true
				return ""
			}
			return v
		}, w.game != nil)
		if cancelled {
			return "", nil, nil
		}
		if e != nil {
			return "", nil, e
		}
		if len(args) > 0 && !w.action("host-clean", args, "remover") {
			return "", nil, nil
		}
		fmt.Println("[4/5] Dependências e ajustes opcionais")
		if !w.prepare(p, h) {
			return "", nil, nil
		}
	} else {
		if !w.prepareAdmin(systemAdmin()) {
			return "", nil, nil
		}
		w.note("Fora do Arch Linux, a limpeza e os ajustes de pacotes foram pulados.")
	}
	fmt.Println("[5/5] Revisão")
	for _, a := range w.done {
		fmt.Println("Concluído •", a)
	}
	target := "Terraria"
	dir := "terraria"
	if game == "1" {
		target, dir = "Minecraft", "instances"
	}
	fmt.Printf("%s  |  %q\n", target, filepath.Join(w.root, dir))
	if len(seed) > 0 {
		fmt.Printf("Origem sugerida %q  |  rascunho existente tem prioridade\n", seed[1])
	}
	if w.graphical() {
		open, err := w.reviewInstall(target, dir, seed, h)
		if !open {
			return "", nil, err
		}
	} else if w.ask("Digite continuar para abrir a configuração do jogo ou Enter para sair") != "continuar" {
		return "", nil, nil
	}
	return game, seed, nil
}

func (w *firstWizard) prepare(p plan, h instances.ResourceReport) bool {
	hw := inspectHost(os.DirFS("/"), h)
	zram := false
	if hw.SuggestedZramMiB > 0 {
		fmt.Printf("ZRAM sugerida pelo orçamento visível: %d MiB. A configuração usa a RAM do host.\n", hw.SuggestedZramMiB)
		switch w.optionalReview("Memória comprimida · 4/5", fmt.Sprintf("Sugestão de ZRAM · %d MiB", hw.SuggestedZramMiB), "Revisar ZRAM para o próximo boot", "zram", "Digite zram para revisar memória comprimida no próximo boot ou Enter para pular") {
		case "q":
			return false
		case "zram":
			zram = true
			p.Packages = append(p.Packages, "zram-generator")
		}
	}
	if len(p.Packages) > 0 && !w.packages(p) {
		return false
	}
	if zram && !w.action("host-zram", nil, "aplicar") {
		return false
	}
	var args []string
	if len(hw.Governors) > 0 {
		profile := w.optionalSetting("CPU temporária  ·  eco, balanced, performance ou Enter para manter", []string{"eco", "balanced", "performance"})
		if profile == "q" {
			return false
		}
		if profile != "" {
			if instances.ProfileGovernor(profile) == "" {
				fmt.Println("Perfil inválido, CPU mantida.")
			} else {
				args = append(args, "-profile", profile)
			}
		}
	}
	disks := eligibleDisks(os.DirFS("/"), hw)
	if len(disks) > 0 {
		fmt.Println("Discos internos e escalonadores propostos", disks)
		disk := w.optionalSetting("Disco interno para ajuste temporário ou Enter para manter", slices.Sorted(maps.Keys(disks)))
		if disk == "q" {
			return false
		}
		if disk != "" {
			if _, ok := disks[disk]; ok {
				args = append(args, "-disk", disk)
			} else {
				fmt.Println("Disco desconhecido, mantido.")
			}
		}
	}
	if hw.ZramOnly && hw.Swappiness != nil && *hw.Swappiness < 100 {
		switch w.optionalReview("Memória comprimida · 4/5", "Somente ZRAM ativa", "Revisar swappiness 100", "ajustar", "Somente ZRAM ativa. Digite ajustar para revisar swappiness 100 ou Enter para manter") {
		case "q":
			return false
		case "ajustar":
			args = append(args, "-zram")
		}
	}
	return len(args) == 0 || w.action("host-tuning", args, "aplicar")
}

func (w *firstWizard) packages(p plan) bool {
	out, err := w.run(false, pacman, "-Qq")
	if err != nil || strings.TrimSpace(out) == "" {
		w.note("Inventário indisponível. Confira as dependências antes de iniciar.")
		return true
	}
	p.inventory(out)
	if len(p.Missing) == 0 {
		fmt.Println("Pacotes do plano presentes.")
		return true
	}
	switch reviewInput(w.ask, fmt.Sprintln("Pacotes ausentes", strings.Join(p.Missing, " ")), "Digite instalar para usar sudo e pacman ou Enter para pular") {
	case "q":
		return false
	case "instalar":
		if err := installMissing(p, setupHost(p.Missing, w.run)); err != nil {
			w.note(fmt.Sprintf("Confira os pacotes antes de iniciar. %v", err))
		} else {
			w.done = append(w.done, "dependências verificadas")
		}
	default:
		w.recordMissing(p)
	}
	return true
}

// Preview as the user. Only the fixed system controller can revalidate
// and apply a host plan. Never elevate the copy in the user's home.
const adminController = "/usr/local/bin/crias-hubctl"

func (w *firstWizard) action(op string, args []string, word string) bool {
	exe, err := os.Executable()
	if err != nil {
		fmt.Println(err)
		return true
	}
	argv := append([]string{op}, args...)
	raw, err := w.run(false, exe, argv...)
	if err != nil {
		w.note(fmt.Sprintf("Prévia indisponível para %s. %v", op, err))
		return true
	}
	var preview struct {
		Confirm, File, Content      string
		Active, Packages, Reinstall []string
		Changes                     []hostChange
	}
	if json.Unmarshal([]byte(raw), &preview) != nil {
		w.note("Prévia inválida para " + op)
		return true
	}
	var info strings.Builder
	switch op {
	case "host-clean":
		fmt.Fprintln(&info, "Pacotes para remoção", strings.Join(preview.Packages, ", "))
		if len(preview.Active) > 0 {
			fmt.Fprintln(&info, "Bloqueios", strings.Join(preview.Active, ", "))
		}
		if len(preview.Reinstall) > 0 {
			if amethystUI() {
				fmt.Fprintln(&info, "Reinstalação disponível em Sistema → Recursos.")
			} else {
				fmt.Fprintln(&info, "Para reinstalar", strings.Join(preview.Reinstall, " "))
			}
		}
	case "host-tuning":
		for _, change := range preview.Changes {
			fmt.Fprintf(&info, "%q  %q → %q\n", change.File, change.Before, change.After)
		}
	case "host-zram":
		if slices.Contains(args, "-remove") {
			fmt.Fprintln(&info, "Remover a configuração abaixo")
		}
		fmt.Fprintf(&info, "%q no próximo boot\n%s\n", preview.File, preview.Content)
	default:
		return true
	}
	if !amethystUI() {
		fmt.Print(info.String())
	}
	if preview.Confirm == "" {
		if amethystUI() {
			_ = present("Nenhuma alteração", info.String())
		}
		return true
	}
	argv = append(argv, "-confirm", preview.Confirm)
	if ready, err := systemAdmin().status(); err != nil || !ready {
		if amethystUI() {
			_ = present("Somente prévia · prepare o controlador em Sistema", info.String())
		}
		w.note("Somente prévia para " + op + ". O controlador administrativo precisa ser verificado.")
		fmt.Println("Somente prévia. Confira se /usr/local/bin/crias-hubctl é uma cópia idêntica protegida pelo root. Argumentos para revisão administrativa:", strings.Join(argv, " "))
		return true
	}
	return w.confirmAction(op, argv, word, info.String())
}
func (w *firstWizard) confirmAction(op string, argv []string, word string, notes ...string) bool {
	switch reviewInput(w.ask, strings.Join(notes, "\n"), fmt.Sprintf("Digite %s para executar %s com sudo ou Enter para pular", word, adminController)) {
	case "q":
		return false
	case word:
		if _, err := w.run(true, "/usr/bin/sudo", append([]string{"--", adminController}, argv...)...); err != nil {
			w.note(fmt.Sprintf("Confira o estado do host antes de repetir. %v", err))
		} else {
			w.done = append(w.done, op)
		}
	}
	return true
}

func (w *firstWizard) optionalSetting(label string, values []string) string {
	if w.game == nil {
		return w.ask(label)
	}
	value := chooseValue(label, values, true, w.ask)
	if value == skipField {
		return ""
	}
	if value == "" {
		return "q"
	}
	return value
}

func guidedSource(ask func(string) string) (string, error) {
	var last string
	for {
		choice := pickFrom("Minecraft • origem", "1/5 • Escolha como começar", []option{
			{"1", "1  Vanilla", "Informar a versão para conferir o Java"},
			{"2", "2  Arquivo .mrpack", "Escolher um modpack no computador"},
			{"3", "3  Modrinth, outros loaders ou retomada", "Escolher no painel após o diagnóstico"},
		}, ask, &last)
		switch choice {
		case "1":
			v := ask("Versão do Minecraft (exemplo 1.21.1) • Enter volta")
			if v != "" {
				return v, nil
			}
		case "2":
			path, err := browse("", ".mrpack", false, ask)
			if path != "" || err != nil {
				return path, err
			}
		case "3":
			return "", nil
		default:
			return "q", nil
		}
	}
}
