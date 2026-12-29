package amethyst

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestColorIndependentMarkers(t *testing.T) {
	var plain string
	for _, color := range []bool{false, true} {
		f := Frame{Width: 63, Color: color, Focus: "edit"}
		f.Title("Servidor")
		f.Buttons("active", Button{"active", "Ativo"}, Button{"edit", "Editar"})
		f.Warning("Exclusão permanente")
		content := strings.Join(f.Lines, "\n")
		if !color {
			plain = content
		}
		if color != strings.Contains(content, "\x1b[") || ansi.Strip(content) != plain || !strings.Contains(plain, "◆[Ativo") || !strings.Contains(plain, "›[Editar") || !strings.Contains(plain, "! Exclusão") {
			t.Fatal(content)
		}
	}
}
