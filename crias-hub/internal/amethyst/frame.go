// Package amethyst shares terminal cell geometry between rendering and input.
package amethyst

import (
	"os"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type Button struct{ ID, Label string }
type Region struct {
	ID          string
	X, Y, Width int
}
type Frame struct {
	Width   int
	Color   bool
	Focus   string
	Lines   []string
	Regions []Region
}

func MouseMode() tea.MouseMode {
	if os.Getenv("HUB_MOUSE") == "0" || os.Getenv("HUB_UI") == "classic" {
		return tea.MouseModeNone
	}
	return tea.MouseModeCellMotion
}
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return ' '
		}
		return r
	}, s)
}
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = ansi.Truncate(Clean(s), w, "…")
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}
func (f *Frame) style(s, code string) string {
	if !f.Color {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}
func (f *Frame) Hit(x, y int) string {
	for _, r := range f.Regions {
		if r.Y == y && x >= r.X && x < r.X+r.Width {
			return r.ID
		}
	}
	return ""
}
func (f *Frame) Title(s string) {
	f.Lines = append(f.Lines, f.style(fit(s, f.Width), "1;38;5;225;48;5;235"))
}
func (f *Frame) Text(s string) {
	f.Lines = append(f.Lines, f.style(fit(s, f.Width), "38;5;189;48;5;234"))
}

// Warning keeps a visible marker on terminals without color.
func (f *Frame) Warning(text string) {
	f.Lines = append(f.Lines, f.style(fit(" ! "+text, f.Width), "1;38;5;222;48;5;234"))
}
func (f *Frame) Box(title string, rows ...string) {
	w := f.Width - 2
	heading := ansi.Truncate(" "+Clean(title)+" ", w, "…")
	f.Lines = append(f.Lines, f.style("╭"+heading+strings.Repeat("─", w-ansi.StringWidth(heading))+"╮", "38;5;183;48;5;235"))
	for _, s := range rows {
		f.Lines = append(f.Lines, f.style("│ "+fit(s, w-2)+" │", "38;5;255;48;5;235"))
	}
	f.Lines = append(f.Lines, f.style("╰"+strings.Repeat("─", w)+"╯", "38;5;103;48;5;235"))
}

// Buttons occupy the exact visible cells of their labels, excluding gaps.
func (f *Frame) Buttons(active string, buttons ...Button) {
	var row strings.Builder
	x := 0
	for i, b := range buttons {
		width := (f.Width - x - (len(buttons) - i - 1)) / (len(buttons) - i)
		f.Regions = append(f.Regions, Region{b.ID, x, len(f.Lines), width})
		code, mark := "38;5;253;48;5;237", " "
		if b.ID == active {
			code, mark = "38;5;225;48;5;60", "◆"
		}
		if b.ID == f.Focus {
			code, mark = "1;38;5;234;48;5;183", "›"
		}
		row.WriteString(f.style(mark+"["+fit(b.Label, width-3)+"]", code))
		x += width
		if i < len(buttons)-1 {
			row.WriteByte(' ')
			x++
		}
	}
	f.Lines = append(f.Lines, row.String())
}
func (f *Frame) View() tea.View {
	v := tea.NewView(strings.Join(f.Lines, "\n"))
	v.AltScreen = true
	v.MouseMode = MouseMode()
	return v
}

func JavaLabel(label string) string {
	if label == "0" {
		return "padrão"
	}
	return label
}
