package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

// Snapshots are deliberately excluded from the confirmation token.
// They measure the entire host, including changes from other processes.
type cleanupUsage struct {
	AvailableRAMMiB *int
	FreeUsrMiB      *int
}
type cleanupComparison struct {
	Before, After, Delta cleanupUsage
}

func captureUsage() cleanupUsage {
	var u cleanupUsage
	if r, e := instances.Resources(); e == nil {
		u.AvailableRAMMiB = &r.AvailableMiB
	}
	var st syscall.Statfs_t
	if e := syscall.Statfs("/usr", &st); e == nil {
		n := int(st.Bavail * uint64(st.Bsize) >> 20)
		u.FreeUsrMiB = &n
	}
	return u
}
func compareUsage(a, b cleanupUsage) *cleanupComparison {
	diff := func(x, y *int) *int {
		if x == nil || y == nil {
			return nil
		}
		n := *y - *x
		return &n
	}
	return &cleanupComparison{Before: a, After: b, Delta: cleanupUsage{
		AvailableRAMMiB: diff(a.AvailableRAMMiB, b.AvailableRAMMiB), FreeUsrMiB: diff(a.FreeUsrMiB, b.FreeUsrMiB),
	}}
}

// An empty filtered list-unit-files can exit with status 1. Read the
// complete inventory and distinguish an idle CUPS from a failed query.
func printingUnits(run hostCommand) ([]string, error) {
	var r auditReport
	units := auditUnits(run, &r)
	if !r.RuntimeRead || !r.StartupRead {
		return nil, errors.New("estado ou inicialização do CUPS indisponível")
	}
	return printingBlockers(units), nil
}
func printingBlockers(units map[string]auditUnit) []string {
	var busy []string
	for name, u := range units {
		if !strings.HasPrefix(name, "cups") {
			continue
		}
		if strings.HasPrefix(u.Startup, "enabled") || u.Runtime != "" && !strings.HasPrefix(u.Runtime, "inactive/") && !strings.HasPrefix(u.Runtime, "failed/") {
			busy = append(busy, name)
		}
	}
	slices.Sort(busy)
	return busy
}

func checkPrintQueue(root fs.FS) error {
	const dir = "var/spool/cups"
	st, e := fs.Lstat(root, dir)
	if errors.Is(e, fs.ErrNotExist) {
		return nil
	}
	if e != nil || !st.IsDir() {
		return errors.New("diretório da fila CUPS indisponível")
	}
	entries, e := fs.ReadDir(root, dir)
	if e != nil {
		return fmt.Errorf("fila CUPS: %w", e)
	}
	for _, d := range entries {
		n := d.Name()
		if n == "tmp" && d.IsDir() {
			if files, e := fs.ReadDir(root, dir+"/tmp"); e == nil && len(files) == 0 {
				continue
			}
		}
		return errors.New("há arquivos na fila ou no histórico do CUPS, revise /var/spool/cups antes de remover")
	}
	return nil
}

func wizardOptions(input string, choices []string) ([]string, error) {
	var args []string
	for _, key := range strings.Fields(strings.ReplaceAll(input, ",", " ")) {
		if len(key) != 1 || key[0] < '1' || int(key[0]-'1') >= len(choices) {
			return nil, errors.New("selecione somente números exibidos")
		}
		opt := choices[key[0]-'1']
		if opt == "" {
			return nil, errors.New("componente indisponível, confira a auditoria")
		}
		if !slices.Contains(args, opt) {
			args = append(args, opt)
		}
	}
	return args, nil
}
func cleanupWizard(ask func(string) string) error {
	fmt.Println("SERVIDOR DEDICADO  /  PRÉVIA DE LIMPEZA")
	r := collectAudit(os.DirFS("/"), runHost)
	args, err := cleanupSelection(r, ask, interactiveMenu())
	if err != nil || len(args) == 0 {
		return err
	}
	if amethystUI() {
		w := firstWizard{ask: ask, run: runHost}
		w.action("host-clean", args, "remover")
		return w.outcome()
	}
	return reportChild("/proc/self/exe", true, append([]string{"host-clean"}, args...)...)
}

func chooseCleanup(r auditReport, ask func(string) string) ([]string, error) {
	return cleanupSelection(r, ask, false)
}
func cleanupSelection(r auditReport, ask func(string) string, menu bool) ([]string, error) {
	var choices, labels []string
	for _, g := range r.Groups {
		option := g.option
		if option == "" {
			if g.Advice != "" {
				fmt.Println("Revisão manual •", g.Name, "—", g.Advice)
			}
			continue
		}
		state := "revisar bloqueios na opção 6"
		selected := ""
		switch {
		case !r.PackagesRead:
			state = "inventário indisponível"
		case len(g.Packages) == 0:
			state = "ausente"
		case len(g.Processes) > 0:
			state = "em uso"
		case g.Preview != "":
			state = "disponível para prévia"
			selected = option
		}
		choices = append(choices, selected)
		labels = append(labels, g.Name)
		fmt.Printf("%d  %s  |  %s\n", len(choices), g.Name, state)
		if len(g.Packages) > 0 {
			fmt.Println("   ", strings.Join(g.Packages, ", "))
		}
	}
	fmt.Println("Rede, acesso remoto, interface gráfica e timers ficam fora da remoção.")
	for _, n := range r.Notes {
		fmt.Println(n)
	}
	if !slices.ContainsFunc(choices, func(s string) bool { return s != "" }) {
		_ = present("Limpeza opcional", "Nenhum grupo disponível para remoção. Consulte a auditoria do sistema.")
		return nil, nil
	}
	if menu {
		var selected []string
		for {
			options := []option{{"0", "0  Pular limpeza", "Manter os componentes instalados"}}
			for i, flag := range choices {
				if flag == "" {
					continue
				}
				key := fmt.Sprint(i + 1)
				mark := "[ ]"
				if slices.Contains(selected, key) {
					mark = "[x]"
				}
				options = append(options, option{key, key + "  " + mark + " " + labels[i], "Enter marca ou desmarca o grupo"})
			}
			if len(selected) > 0 {
				options = append(options, option{"r", "r  Revisar seleção", "Mostrar prévia sem remover pacotes"})
			}
			key := pick("Limpeza opcional", "Confira teclado, rede e filas de impressão", options, ask)
			switch key {
			case "", "0":
				return nil, nil
			case "r":
				return wizardOptions(strings.Join(selected, " "), choices)
			}
			if i := slices.Index(selected, key); i >= 0 {
				selected = slices.Delete(selected, i, i+1)
			} else {
				selected = append(selected, key)
			}
		}
	}
	return wizardOptions(ask("Grupos separados por espaço ou Enter para sair"), choices)
}
