package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func (w *firstWizard) graphical() bool {
	return w.game != nil && interactiveMenu() && os.Getenv("HUB_UI") != "classic"
}

func (w *firstWizard) note(message string) {
	w.notes = append(w.notes, message)
	fmt.Println(message)
}

func (w *firstWizard) reviewLines(target, dir string, seed []string, h instances.ResourceReport) []string {
	lines := []string{target, "Destino  " + filepath.Join(w.root, dir)}
	if len(seed) > 1 {
		lines = append(lines, "Origem sugerida  "+seed[1], "Um rascunho existente tem prioridade.")
	}
	lines = append(lines, fmt.Sprintf("RAM reservada %d MiB · teto inicial %d MiB", h.HostReserve(), h.StartBudget()))
	if len(w.notes) > 0 {
		lines = append(lines, "", "Observações")
		for _, n := range w.notes {
			lines = append(lines, "• "+n)
		}
	}
	lines = append(lines, "", "Etapas concluídas")
	labels := map[string]string{"host-clean": "Limpeza do host", "host-tuning": "Ajustes do sistema", "host-zram": "ZRAM para o próximo boot"}
	if len(w.done) == 0 {
		lines = append(lines, "Nenhuma mudança registrada pelo assistente.")
	}
	for _, op := range w.done {
		label := labels[op]
		if label == "" {
			label = op
		}
		lines = append(lines, "• "+label)
	}
	return lines
}

func showReport(title string, lines []string) error {
	_, plain := os.LookupEnv("NO_COLOR")
	_, err := tea.NewProgram(amethyst.Report{EnterBack: true, Title: title, Body: lines, Color: !plain}).Run()
	return err
}
func (w *firstWizard) reviewInstall(target, dir string, seed []string, h instances.ResourceReport) (bool, error) {
	summary := fmt.Sprintf("%s · %d etapas aplicadas · %d observações", target, len(w.done), len(w.notes))
	hint := "Consulte origem, destino e alterações"
	if len(w.notes) > 0 {
		hint = w.notes[0]
	}
	items := []option{{"report", "Ver relatório da instalação", hint}, {"open", "Abrir configuração de " + target, filepath.Join(w.root, dir)}, {"exit", "Sair do assistente", "Manter as ações já confirmadas"}}
	last := "open"
	if len(w.notes) > 0 {
		last = "report"
	}
	for {
		switch pickFrom("Primeira instalação · 5/5", summary, items, w.ask, &last) {
		case "report":
			if err := showReport("Primeira instalação · Revisão", w.reviewLines(target, dir, seed, h)); err != nil {
				return false, err
			}
			last = "open"
		case "open":
			return true, nil
		default:
			return false, nil
		}
	}
}

func (w *firstWizard) optionalReview(title, summary, label, word, prompt string) string {
	if !w.graphical() {
		return w.ask(prompt)
	}
	choice := pick(title, summary, []option{{"skip", "Manter como está", "Pular este ajuste"}, {word, label, "Ver a prévia antes de aplicar"}}, w.ask)
	if choice == "" {
		return "q"
	}
	if choice == "skip" {
		return ""
	}
	return choice
}

func (w *firstWizard) recordMissing(p plan) {
	w.note("Dependências pendentes: " + strings.Join(p.Missing, ", "))
}
