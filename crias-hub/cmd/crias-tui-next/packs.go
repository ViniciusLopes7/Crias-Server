package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

type packScreen struct {
	step, input, current string
	spec                 instances.Server
	review               *instances.Proposal
}
type reviewed struct {
	p   *instances.Proposal
	err error
}

func (m liveModel) packKey(v tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := v.String()
	if k == "esc" || k == "ctrl+c" {
		m.pack = packScreen{}
		m.msg = ""
		return m, nil
	}
	if m.width < 64 || m.height < 17 {
		return m, nil
	}
	w := &m.pack
	switch w.step {
	case "versions":
		return m, nil
	case "review":
		if k == "j" && w.current == "" && w.review.Java.Suggested != nil {
			if w.review.Spec.JavaMajor == 0 {
				w.review.SelectSuggested()
			} else {
				w.review.Spec.JavaMajor = 0
				w.review.Spec.JavaLayout = ""
			}
			return m, nil
		}
		if k == "e" {
			w.review.Accept = !w.review.Accept
			m.msg = ""
		}
		if k == "enter" {
			if w.current != "" && !w.review.Accept {
				m.msg = "Aceite o EULA para iniciar o teste."
				return m, nil
			}
			if len(m.fleet.Running) > 0 {
				m.msg = "Pare todas as JVMs locais."
				return m, nil
			}
			m.msg = ""
			if w.current == "" {
				m.proposal = w.review
				m.pack = packScreen{}
				m.pending = "install"
			} else {
				m.pending = "update"
			}
			m.busy = true
			return m, m.perform
		}
	default:
		m.msg = ""
		switch k {
		case "enter":
			if w.step == "id" {
				spec, err := m.state.java.Store.Profile(w.input)
				if err != nil {
					m.msg = err.Error()
					return m, nil
				}
				w.spec = spec
				w.input = ""
				w.step = "file"
				return m, nil
			}
			m.busy = true
			req := *w
			return m, func() tea.Msg {
				p, e := instances.Review(req.spec, req.input, req.current, false)
				if e == nil {
					p.SelectSuggested()
				}
				return reviewed{p, e}
			}
		case "backspace":
			_, n := utf8.DecodeLastRuneInString(w.input)
			w.input = w.input[:len(w.input)-n]
		default:
			if v.Text != "" && printable(v.Text) == v.Text && len(w.input)+len(v.Text) <= 4096 {
				w.input += v.Text
			}
		}
	}
	return m, nil
}
func (m liveModel) packLines() []string {
	w := m.pack
	if m.busy {
		return []string{"MRPack | " + w.spec.ID, "Aguarde a conclusão da operação..."}
	}
	if w.step == "versions" {
		e := m.state.java.Store.Entries[w.spec.ID]
		var meta struct {
			Name, VersionID, SHA256 string
			Dependencies            map[string]string
		}
		_ = json.Unmarshal(e.Pack, &meta)
		label := strings.TrimSpace(meta.Name + " " + meta.VersionID)
		if label == "" {
			label = "Sem nome ou versão registrados"
		}
		lines := []string{"VERSÕES | " + w.spec.ID, label, "Minecraft " + meta.Dependencies["minecraft"], "Geração " + e.Current, fmt.Sprintf("%d anteriores | %d backups", len(e.History), len(e.Backups))}
		if len(meta.SHA256) == 64 {
			lines = append(lines, "SHA-256", meta.SHA256[:32], meta.SHA256[32:])
		}
		if e.Rollback != "" {
			lines = append(lines, "Backup para retorno", e.Rollback)
		}
		return append(lines, "Esc volta ao painel")
	}
	if w.step == "review" {
		p := w.review
		title := "INSTALAR"
		if w.current != "" {
			title = "ATUALIZAR"
		}
		choice := "Perfil mantido. Ajuste o Java em e antes de atualizar."
		if w.current == "" {
			choice = "Sem JDK fixável sugerido. Confira o Java do PATH."
			if p.Java.Suggested != nil {
				choice = "j alterna sugestão e PATH"
			}
		}
		return []string{title + " | " + p.Spec.ID, p.Name + " " + p.Version, "Minecraft " + p.Minecraft, p.JavaReview(), choice, fmt.Sprintf("Porta %d | limite %d MiB", p.Spec.Game, p.Spec.Limit), "SHA-256", p.Hash[:32], p.Hash[32:], "Use somente pacotes confiáveis.", "Atualizar executa o pacote com uma cópia do mundo.", fmt.Sprintf("e alterna aceite do EULA Minecraft | %s", map[bool]string{true: "aceito", false: "pendente"}[p.Accept]), "Enter confirma | Esc cancela", m.msg}
	}
	title := "Caminho do MRPack | " + w.spec.ID
	if w.step == "id" {
		title = "Nova instância | ID"
	}
	input := []rune(w.input)
	return []string{title, "> " + string(input[max(0, len(input)-(m.width-5)/2):]), m.msg, "Enter avança | Esc cancela"}
}
