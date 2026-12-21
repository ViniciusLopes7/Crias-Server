package ui

import (
	"charm.land/lipgloss/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/app"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/metrics"
	"math/rand"
	"strings"
	"testing"
)

func TestAuditViewport(t *testing.T) {
	count := 0
	for _, w := range []int{0, 1, 2, 20, 23, 24, 27, 40, 59, 60, 61, 79, 80, 99, 100, 120, 160} {
		for _, h := range []int{0, 1, 2, 4, 5, 6, 10, 19, 20, 21, 24, 29, 30, 40} {
			for _, o := range []Options{{}, {ASCII: true, Telemetry: &metrics.Snapshot{}}, {Color: true, Telemetry: &metrics.Snapshot{}}, {Color: true, Palette16: true, ASCII: true}} {
				for i := 0; i < 6; i++ {
					for _, key := range []string{"", "enter", "/", "?"} {
						s := app.New().Resize(w, h)
						s.Tab = i
						s, _ = s.Key(key)
						if key == "/" {
							s.Selection = 5
						}
						out := Render(s, o)
						count++
						if out != "" && (lipgloss.Width(out) >= w || strings.Count(out, "\n")+1 > h) {
							t.Fatalf("overflow %dx%d %q", w, h, out)
						}
						if key == "/" && s.SearchUsable() && !strings.Contains(out, "> 6") {
							t.Fatalf("selection invisible %dx%d %q", w, h, out)
						}
					}
				}
			}
		}
	}
	t.Log("frames", count)
	for _, w := range []int{60, 80, 100} {
		s := app.New().Resize(w, 20)
		s.Tab = 2
		s, _ = s.Key("enter")
		t.Logf("%dx20\n%s", w, Render(s, Options{Telemetry: &metrics.Snapshot{}}))
	}
}
func TestAuditKeys(t *testing.T) {
	r := rand.New(rand.NewSource(12345))
	s := app.New()
	keys := strings.Fields("q ctrl+c esc enter f6 f2 left right shift+tab tab / ? 1 2 3 4 5 6 backspace space á a d ç @ down up")
	for i := 0; i < 100000; i++ {
		if i%17 == 0 {
			s = s.Resize(r.Intn(140), r.Intn(50))
		}
		k := keys[r.Intn(len(keys))]
		n, quit := s.Key(k)
		if n.Tab < 0 || n.Tab >= 6 || n.Focus == app.FocusContext && !n.ContextVisible() || s.Overlay != app.OverlayNone && quit && k != "ctrl+c" {
			t.Fatalf("step %d %v", i, n)
		}
		s = n
		if quit {
			s = app.New()
		}
	}
}
