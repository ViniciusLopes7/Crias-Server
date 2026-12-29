package amethyst

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestReportPaging(t *testing.T) {
	t.Setenv("HUB_UI", "amethyst")
	for _, color := range []bool{false, true} {
		r := Report{Title: "Revisão", Body: []string{"\x1b[2J" + strings.Repeat("界", 2400), "FINAL"}, Color: color}
		for _, size := range [][2]int{{30, 8}, {64, 17}, {120, 35}} {
			r.Resize(size[0], size[1])
			send := func(v tea.Msg) { n, _ := r.Update(v); r = n.(Report) }
			send(tea.KeyPressMsg{Code: tea.KeyHome})
			t.Setenv("HUB_MOUSE", "0")
			wheel := tea.MouseWheelMsg{Button: tea.MouseWheelDown}
			send(wheel)
			if r.offset != 0 {
				t.Fatal("mouse disabled")
			}
			t.Setenv("HUB_MOUSE", "1")
			send(wheel)
			if r.offset != 1 {
				t.Fatal("wheel", size, r.offset, len(r.lines))
			}
			send(tea.KeyPressMsg{Code: tea.KeyEnd})
			f := r.frame()
			if len(f.Lines) >= size[1] || len(f.Regions) != 3 || !strings.Contains(strings.Join(f.Lines, ""), "FINAL") {
				t.Fatal(size, len(f.Lines), len(f.Regions))
			}
			for _, s := range f.Lines {
				if ansi.StringWidth(s) >= size[0] || !color && strings.Contains(s, "\x1b") {
					t.Fatal(s)
				}
			}
			if strings.Contains(strings.Join(r.lines, ""), "\x1b") {
				t.Fatal("escape")
			}
		}
	}
}
