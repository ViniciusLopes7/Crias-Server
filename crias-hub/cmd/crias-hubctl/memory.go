package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

type memoryForm struct {
	dashboard
	fields              []string
	cursor              int
	fresh, review, save bool
}
type allocation struct {
	reserve, budget, total, cpu int
	server                      instances.Server
}

func (m dashboard) memoryForm() memoryForm {
	w := memoryForm{dashboard: m, fresh: true}
	if m.system {
		w.fields = []string{strconv.Itoa(m.host.CustomReserveMiB)}
	} else if s, ok := m.selectedServer(); ok {
		w.fields = []string{strconv.Itoa(s.Limit), strconv.Itoa(s.Heap)}
	}
	return w
}

func (w memoryForm) plan() (allocation, error) {
	h := w.host.Hardware
	var p allocation
	if len(w.fields) == 0 {
		return p, errors.New("instância ausente")
	}
	n, e := strconv.Atoi(w.fields[0])
	if e != nil {
		return p, errors.New("Digite a memória em MiB")
	}
	if w.system {
		if n != 0 && (n < h.BaseReserve() || n > h.MemoryMiB-1024) {
			return p, fmt.Errorf("Use 0 ou %d a %d MiB", h.BaseReserve(), h.MemoryMiB-1024)
		}
		h.CustomReserveMiB = n
		p.reserve = n
	} else {
		s, ok := w.selectedServer()
		if !ok {
			return p, errors.New("instância ausente")
		}
		s.Limit = n
		s.Heap, e = strconv.Atoi(w.fields[1])
		if n < 1024 || n > min(h.GameBudget(), 2097152) {
			return p, fmt.Errorf("RAM permitida de 1024 a %d MiB", min(h.GameBudget(), 2097152))
		}
		if e != nil || s.Heap < 512 || s.Heap > min(n-512, 1048576) {
			return p, fmt.Errorf("Heap de 512 a %d MiB · deixe 512 MiB livres", min(n-512, 1048576))
		}
		p.server = s
	}
	p.budget = h.GameBudget()
	for _, s := range w.catalog {
		if s.ID == p.server.ID {
			s = p.server
		}
		if w.system && n != 0 && s.Limit > p.budget {
			return p, fmt.Errorf("%s precisa de %d MiB · reduza a reserva", s.ID, s.Limit)
		}
		p.total += s.Limit
		p.cpu += s.CPU
	}
	return p, nil
}

func (w memoryForm) frame() amethyst.Frame {
	f := amethyst.Frame{Width: max(0, min(w.width-1, 112)), Color: w.color}
	if w.width < 64 || w.height < 17 {
		f.Text("Amplie para 64×17 • Esc voltar")
		return f
	}
	title := "Minecraft · " + w.selected
	labels := []string{"RAM planejada", "Heap Java"}
	s, _ := w.selectedServer()
	before := fmt.Sprintf("Atual  %d MiB de RAM  ·  %d MiB de heap", s.Limit, s.Heap)
	note := "Vale na próxima partida local. Serviços são separados."
	if w.system {
		title = "Sistema · Reserva de RAM"
		labels = []string{"Reserva"}
		before = fmt.Sprintf("Atual  %d MiB  ·  Automática %d MiB", w.host.HostReserve(), w.host.BaseReserve())
		note = "0 = automática. Só afeta o orçamento do Hub deste usuário."
	}
	f.Title(" ◆ " + title)
	f.Box("Antes da alteração", before, note)
	b := func(id, label string) amethyst.Button { return amethyst.Button{ID: id, Label: label} }
	if !w.review {
		f.Focus = strconv.Itoa(w.cursor)
	}
	for i, v := range w.fields {
		label := fmt.Sprintf("%s   %s MiB", labels[i], v)
		if w.system && v == "0" {
			label += "  ·  automática"
		}
		if w.review {
			f.Text(" " + label)
		} else {
			f.Buttons("", b(strconv.Itoa(i), label))
		}
	}
	if !w.review {
		key := strconv.Itoa(w.cursor)
		f.Buttons("", b("-"+key, "− 128 MiB"), b("+"+key, "+ 128 MiB"))
	}
	p, err := w.plan()
	if err != nil {
		f.Box("Revise o valor", err.Error())
	} else {
		status := "RAM e CPU dentro do orçamento"
		if p.total > p.budget || p.cpu > w.host.CPUPercent {
			status = "Todos juntos excedem o orçamento · use menos instâncias"
		}
		f.Box("Se todos os perfis rodarem juntos", fmt.Sprintf("RAM %d / %d MiB    CPU %d / %d%%", p.total, p.budget, p.cpu, w.host.CPUPercent), status)
	}
	if w.review {
		f.Box("Confirmar alteração?", "Enter salva  ·  Esc volta à edição")
		f.Buttons("", b("back", "Voltar à edição"))
	} else {
		f.Buttons("", b("review", "Revisar"), b("back", "Cancelar"))
		f.Text(" Digite MiB · Tab muda campo · ↑↓ ajusta · Enter revisa")
	}
	return f
}
func (w memoryForm) View() tea.View { f := w.frame(); return f.View() }
func (w memoryForm) Init() tea.Cmd  { return nil }
func (w memoryForm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	action := ""
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		w.width, w.height = v.Width, v.Height
		return w, nil
	case tea.KeyPressMsg:
		action = v.String()
		if action == "ctrl+c" {
			return w, tea.Quit
		}
	case tea.MouseClickMsg:
		if amethyst.MouseMode() == tea.MouseModeNone {
			return w, nil
		}
		if v.Button == tea.MouseRight {
			action = "back"
		} else if v.Button == tea.MouseLeft {
			f := w.frame()
			action = f.Hit(v.X, v.Y)
		}
	default:
		return w, nil
	}
	if action == "esc" || action == "back" {
		if w.review {
			w.review = false
			w.fresh = true
			return w, nil
		}
		return w, tea.Quit
	}
	if w.width < 64 || w.height < 17 {
		return w, nil
	}
	if w.review {
		if action == "enter" {
			w.save = true
			return w, tea.Quit
		}
		return w, nil
	}
	if _, mouse := msg.(tea.MouseClickMsg); mouse && len(action) > 0 && len(action) <= 2 {
		w.cursor = int(action[len(action)-1] - '0')
		w.fresh = true
		if len(action) == 1 {
			return w, nil
		}
		if action[0] == '+' {
			action = "up"
		} else {
			action = "down"
		}
	}
	v := w.fields[w.cursor]
	switch action {
	case "tab", "shift+tab", "left", "right":
		w.cursor = (w.cursor + 1) % len(w.fields)
		w.fresh = true
	case "enter", "review":
		_, err := w.plan()
		w.review = err == nil
	case "up", "down":
		n, _ := strconv.Atoi(v)
		step := 128
		if action == "down" {
			step = -128
		}
		if w.system {
			if n == 0 {
				n = w.host.BaseReserve()
			}
			if n+step < w.host.BaseReserve() {
				n = -step
			}
		}
		w.fields[w.cursor] = strconv.Itoa(max(0, min(999999999, n+step)))
		w.fresh = true
	case "backspace", "ctrl+u":
		if action == "ctrl+u" || len(v) == 0 {
			v = ""
		} else {
			v = v[:len(v)-1]
		}
		w.fields[w.cursor] = v
		w.fresh = false
	default:
		if len(action) == 1 && action[0] >= '0' && action[0] <= '9' {
			if w.fresh {
				v = ""
			}
			if len(v) < 9 {
				w.fields[w.cursor] = v + action
			}
			w.fresh = false
		}
	}
	return w, nil
}

func (m dashboard) editMemory(root string) error {
	if m.problem != "" || m.stale {
		return errors.New("atualize os recursos e o catálogo antes de editar")
	}
	form := m.memoryForm()
	if len(form.fields) == 0 {
		return errors.New("instância ausente")
	}
	out, err := tea.NewProgram(form).Run()
	if err != nil {
		return err
	}
	w := out.(memoryForm)
	if !w.save {
		return nil
	}
	return w.apply(root)
}
func (w memoryForm) apply(root string) error {
	p, err := w.plan()
	if err != nil {
		return err
	}
	area := filepath.Join(root, "instances")
	if _, e := os.Lstat(filepath.Join(area, "registry.json")); os.IsNotExist(e) && len(w.catalog) == 0 && w.system {
		return instances.SaveReserve(w.host.Hardware, p.reserve)
	}
	st, err := instances.Open(area)
	if err != nil {
		return err
	}
	defer st.Close()
	if !slices.Equal(st.Fleet(0).Servers, w.catalog) {
		return errors.New("catálogo mudou, revise novamente")
	}
	if w.system {
		return instances.SaveReserve(w.host.Hardware, p.reserve)
	}
	h, err := instances.DetectHardware()
	if err != nil {
		return err
	}
	if h != w.host.Hardware {
		return errors.New("recursos mudaram, revise novamente")
	}
	before, _ := w.selectedServer()
	return st.Configure(before, p.server)
}
