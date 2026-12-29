package amethyst

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Report is a read-only sheet used both standalone and over a running panel.
// Only the page navigation buttons and the back button accept mouse clicks.
type Report struct {
	EnterBack     bool
	Title         string
	Body          []string
	Width, Height int
	Color         bool
	offset        int
	lines         []string
}

func (r *Report) Resize(width, height int) {
	r.Width, r.Height = width, height
	if width < 30 || height < 8 {
		return
	}
	r.lines = nil
	for _, s := range r.Body {
		for _, line := range strings.Split(s, "\n") {
			r.lines = append(r.lines, strings.Split(ansi.Hardwrap(Clean(line), min(112, width-1), false), "\n")...)
		}
	}
	r.clamp()
}
func (r Report) page() int { return max(1, r.Height-4) }
func (r *Report) clamp()   { r.offset = max(0, min(r.offset, len(r.lines)-r.page())) }
func (r Report) frame() Frame {
	f := Frame{Width: max(0, min(112, r.Width-1)), Color: r.Color}
	if r.Width < 30 || r.Height < 8 {
		f.Text("Amplie para 30×8 · Esc volta")
		return f
	}
	f.Title(" ◆ " + r.Title)
	end := min(len(r.lines), r.offset+r.page())
	for _, l := range r.lines[r.offset:end] {
		f.Text(l)
	}
	f.Text(fmt.Sprintf(" %d–%d/%d  ·  ↑↓ ou roda para ler", min(end, r.offset+1), end, len(r.lines)))
	prev, next, back := "PgUp Anterior", "PgDown Próxima", "Esc Voltar"
	if r.Width < 54 {
		prev, next, back = "PgUp", "PgDn", "Esc"
	}
	f.Buttons("", Button{"pgup", prev}, Button{"pgdown", next}, Button{"esc", back})
	return f
}
func (r Report) Init() tea.Cmd  { return nil }
func (r Report) View() tea.View { f := r.frame(); return f.View() }
func (r Report) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(tea.MouseMsg); ok && MouseMode() == tea.MouseModeNone {
		return r, nil
	}
	k := ""
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		r.Resize(v.Width, v.Height)
		return r, nil
	case tea.KeyPressMsg:
		k = v.String()
	case tea.MouseClickMsg:
		if v.Button == tea.MouseRight {
			k = "esc"
		} else if v.Button == tea.MouseLeft {
			f := r.frame()
			k = f.Hit(v.X, v.Y)
		}
	case tea.MouseWheelMsg:
		if v.Button == tea.MouseWheelDown {
			k = "down"
		} else if v.Button == tea.MouseWheelUp {
			k = "up"
		}
	}
	switch k {
	case "enter":
		if r.EnterBack {
			return r, tea.Quit
		}
	case "esc", "ctrl+c", "q":
		return r, tea.Quit
	case "up":
		r.offset--
	case "down":
		r.offset++
	case "pgup":
		r.offset -= r.page()
	case "pgdown":
		r.offset += r.page()
	case "home":
		r.offset = 0
	case "end":
		r.offset = len(r.lines)
	}
	r.clamp()
	return r, nil
}
