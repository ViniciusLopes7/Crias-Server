package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/charmbracelet/x/ansi"
)

func sampleMemory(system bool) memoryForm {
	h := instances.Hardware{MemoryMiB: 8192, CPUPercent: 400}
	return dashboard{width: 64, height: 17, system: system, selected: "beta", catalog: []instances.Server{{ID: "alpha", Limit: 4096, Heap: 2048, CPU: 200}, {ID: "beta", Limit: 2048, Heap: 1536, CPU: 200}}, host: instances.ResourceReport{Hardware: h, GameBudgetMiB: h.GameBudget()}}.memoryForm()
}
func TestMemoryBudgets(t *testing.T) {
	w := sampleMemory(false)
	for _, pair := range [][]string{{"1023", "512"}, {"2048", "1537"}, {"7374", "512"}, {"2048", "511"}, {"", "512"}} {
		w.fields = pair
		if _, err := w.plan(); err == nil {
			t.Fatal(pair)
		}
	}
	w.fields = []string{"4096", "3584"}
	p, err := w.plan()
	if err != nil || p.server.ID != "beta" || p.total != 8192 || p.cpu != 400 || !strings.Contains(strings.Join(w.frame().Lines, ""), "excedem") {
		t.Fatal(p, err)
	}
	w = sampleMemory(true)
	for _, v := range []string{"1", "4097", "999999999"} {
		w.fields[0] = v
		if _, err = w.plan(); err == nil {
			t.Fatal(v)
		}
	}
	w.fields[0] = "2048"
	if p, err = w.plan(); err != nil || p.budget != 6144 {
		t.Fatal(p, err)
	}
}
func TestMemoryReview(t *testing.T) {
	t.Setenv("HUB_MOUSE", "1")
	t.Setenv("HUB_UI", "")
	for _, system := range []bool{true, false} {
		w := sampleMemory(system)
		send := func(msg tea.Msg) tea.Cmd { m, c := w.Update(msg); w = m.(memoryForm); return c }
		for _, r := range "2048" {
			send(tea.KeyPressMsg{Code: r, Text: string(r)})
		}
		if w.fields[0] != "2048" {
			t.Fatal(w.fields)
		}
		for _, reg := range w.frame().Regions {
			if reg.ID == "+0" {
				send(tea.MouseClickMsg{Button: tea.MouseLeft, X: reg.X, Y: reg.Y})
			}
		}
		if w.fields[0] != "2176" {
			t.Fatal(w.fields)
		}
		enter := tea.KeyPressMsg{Code: tea.KeyEnter}
		for i := 0; i < 2; i++ {
			f := w.frame()
			if len(f.Lines) >= w.height {
				t.Fatal(f.Lines)
			}
			for _, line := range f.Lines {
				if ansi.StringWidth(line) >= w.width || strings.Contains(line, "…") {
					t.Fatal(line)
				}
			}
			if i == 0 {
				send(enter)
			}
		}
		if !w.review || w.save {
			t.Fatal("review")
		}
		send(tea.MouseClickMsg{X: 2, Y: 4, Button: tea.MouseLeft})
		send(tea.WindowSizeMsg{Width: 38, Height: 10})
		if send(enter) != nil || w.save {
			t.Fatal("hidden commit")
		}
		send(tea.WindowSizeMsg{Width: 64, Height: 17})
		if send(enter) == nil || !w.save {
			t.Fatal("save")
		}
	}
}
