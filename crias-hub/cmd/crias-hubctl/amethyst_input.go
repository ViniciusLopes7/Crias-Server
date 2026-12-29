package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/charmbracelet/x/ansi"
)

func amethystUI() bool { return interactiveMenu() && os.Getenv("HUB_UI") != "classic" }

// A single-line value is always passed as data. Typed confirmations are
// checked by the operation itself and never submitted by a mouse click.
type inputSheet struct {
	title, context, value, issue   string
	secret, typed, accepted, color bool
	width, height, offset, right   int
	rows                           []string
}

func (s inputSheet) Init() tea.Cmd { return nil }
func (s inputSheet) page() int     { return max(1, s.height-10) }
func (s inputSheet) last() int     { return max(0, len(s.rows)-s.page()) }
func (s *inputSheet) resize(w, h int) {
	s.width, s.height = w, h
	if w < 40 || h < 12 {
		return
	}
	s.rows = nil
	for _, line := range strings.Split(strings.TrimSpace(s.context), "\n") {
		if line != "" {
			s.rows = append(s.rows, strings.Split(ansi.Hardwrap(cleanText(line), min(112, w-1), false), "\n")...)
		}
	}
	s.offset = min(s.offset, s.last())
}
func (s inputSheet) frame() amethyst.Frame {
	f := amethyst.Frame{Width: max(0, min(112, s.width-1)), Color: s.color}
	if s.width < 40 || s.height < 12 {
		f.Text("Amplie para 40×12 ou Esc para voltar")
		return f
	}
	f.Title(" ◆ " + s.title)
	for _, line := range s.rows[s.offset:min(len(s.rows), s.offset+s.page())] {
		f.Text(line)
	}
	if s.last() > 0 {
		f.Buttons("", amethyst.Button{ID: "pgup", Label: "PgUp"}, amethyst.Button{ID: "pgdown", Label: fmt.Sprintf("PgDn %d/%d", min(s.offset+s.page(), len(s.rows)), len(s.rows))})
	}
	v := s.value[:len(s.value)-s.right]
	suffix := s.value[len(s.value)-s.right:]
	if s.secret {
		suffix = strings.Repeat("•", utf8.RuneCountInString(suffix))
		v = strings.Repeat("•", utf8.RuneCountInString(v))
	}
	if n := ansi.StringWidth(v); n > f.Width-8 {
		v = ansi.TruncateLeft(v, n-(f.Width-9), "…")
	}
	f.Box("Entrada", "> "+v+"▏"+suffix)
	if s.issue != "" {
		f.Warning(s.issue)
	} else if s.offset < s.last() {
		f.Text(" Leia até o fim para continuar.")
	} else if s.typed {
		f.Text(" Confirme com Enter no teclado.")
	} else {
		f.Text(" ← → editar · Enter continua · Esc volta")
	}
	controls := []amethyst.Button{{ID: "clear", Label: "Limpar"}, {ID: "esc", Label: "Esc Voltar"}}
	if !s.typed {
		controls = append([]amethyst.Button{{ID: "enter", Label: "Continuar"}}, controls...)
	}
	f.Buttons("", controls...)
	return f
}
func (s inputSheet) View() tea.View { f := s.frame(); return f.View() }
func (s inputSheet) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(tea.MouseMsg); ok && amethyst.MouseMode() == tea.MouseModeNone {
		return s, nil
	}
	k, text := "", ""
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		s.resize(v.Width, v.Height)
		return s, nil
	case tea.KeyPressMsg:
		k, text = v.String(), v.Text
	case tea.PasteMsg:
		text = v.Content
	case tea.MouseClickMsg:
		if v.Button == tea.MouseRight {
			k = "esc"
		} else if v.Button == tea.MouseLeft {
			f := s.frame()
			k = f.Hit(v.X, v.Y)
		}
	case tea.MouseWheelMsg:
		if v.Button == tea.MouseWheelUp {
			k = "up"
		} else if v.Button == tea.MouseWheelDown {
			k = "down"
		}
	}
	if k == "esc" || k == "ctrl+c" {
		s.value = ""
		s.right = 0
		return s, tea.Quit
	}
	if s.width < 40 || s.height < 12 {
		return s, nil
	}
	if s.issue != "" && k == "enter" {
		return s, nil
	}
	if text != "" || k == "clear" || k == "ctrl+u" || k == "backspace" {
		s.issue = ""
	}
	pos := len(s.value) - s.right
	switch k {
	case "left":
		_, n := utf8.DecodeLastRuneInString(s.value[:pos])
		s.right += n
	case "right":
		_, n := utf8.DecodeRuneInString(s.value[pos:])
		s.right -= n
	case "home":
		s.offset = 0
	case "end":
		s.offset = s.last()
	case "pgup":
		s.offset -= s.page()
	case "pgdown":
		s.offset += s.page()
	case "up":
		s.offset--
	case "down":
		s.offset++
	case "ctrl+u", "clear":
		s.value = ""
		s.right = 0
	case "backspace":
		_, n := utf8.DecodeLastRuneInString(s.value[:pos])
		s.value = s.value[:pos-n] + s.value[pos:]
	case "enter":
		if s.offset < s.last() {
			s.offset += s.page()
			break
		}
		s.accepted = true
		return s, tea.Quit
	default:
		if text != "" {
			if !utf8.ValidString(text) || cleanText(text) != text || len(text)+len(s.value) > 4096 {
				s.issue = "Uma linha de até 4096 bytes."
			} else {
				s.value = s.value[:pos] + text + s.value[pos:]
			}
		}
	}
	s.offset = max(0, min(s.offset, s.last()))
	return s, nil
}
func field(title, prompt, detail, initial string, typed, secret bool) (string, bool) {
	_, plain := os.LookupEnv("NO_COLOR")
	s := inputSheet{title: title, context: detail + "\n" + prompt, value: initial, typed: typed, color: !plain, secret: secret}
	out, err := tea.NewProgram(s).Run()
	if err != nil {
		return "", false
	}
	result := out.(inputSheet)
	if !result.accepted {
		return "", false
	}
	return result.value, true
}
func askTerminal(in *bufio.Scanner) func(string) string {
	return func(prompt string) string {
		if amethystUI() {
			if strings.HasPrefix(prompt, "Enter para ") {
				// Reports and nested panels already wait for the operator.
				return ""
			}
			v, _ := field("Crias Hub", prompt, "", "", strings.Contains(strings.ToLower(prompt), "digite "), false)
			return strings.TrimSpace(v)
		}
		fmt.Print(prompt + " > ")
		if !in.Scan() {
			return ""
		}
		return strings.TrimSpace(in.Text())
	}
}
func reviewInput(ask func(string) string, detail, prompt string) string {
	if !amethystUI() {
		if ask == nil {
			return ""
		}
		fmt.Println(detail)
		return ask(prompt)
	}
	v, _ := field("Revisar operação", prompt, detail, "", true, false)
	return strings.TrimSpace(v)
}
func present(title, text string) error {
	if amethystUI() {
		return showReport(title, []string{text})
	}
	fmt.Println(text)
	return nil
}
func presentError(err error) {
	if amethystUI() {
		_ = showReport("Não foi possível concluir", []string{err.Error()})
		return
	}
	fmt.Printf("Aviso: %q\n", err.Error())
}

func toolField(a hubAction, name string, previous []string, optional bool) (string, bool) {
	label := strings.Trim(name, "[]")
	hints := map[string]string{"SHA256": "SHA-256 esperado · 64 caracteres", "CÓDIGO": "Código da prévia", "TEXTO": "Nome ou termo de busca", "PASTA": "Caminho absoluto", "PASTA_NOVA": "Nova pasta de destino", "DESTINO": "Caminho de destino", "PROJETO": "Identificador do projeto", "VERSÃO_OU_MRPACK": "Versão ou caminho do arquivo .mrpack", "BACKUPS": "Número de backups a manter", "HISTÓRICO": "Gerações anteriores a manter"}
	if h := hints[label]; h != "" {
		label = h
	}
	if optional {
		label += " · Enter em branco pula"
	} else {
		label += " · obrigatório"
	}
	value, ok := field(a.label, label, strings.Join(previous, "\n"), "", name == "[CÓDIGO]", false)
	return strings.TrimSpace(value), ok
}
