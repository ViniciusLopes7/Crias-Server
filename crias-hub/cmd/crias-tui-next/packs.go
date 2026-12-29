package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/provision"
)

type packScreen struct {
	lines                []string
	guided               bool
	source, field        int
	optional             bool
	packInput, baseInput string
	offset               int
	plan                 packPlan
	step, input, current string
	spec                 instances.Server
	review               *instances.Proposal
}
type reviewed struct {
	plan packPlan
	p    *instances.Proposal
	err  error
}

func (w *packScreen) selectSource(n int) {
	if w.source == 0 {
		w.packInput = w.input
	} else {
		w.baseInput = w.input
	}
	w.source = n
	if n == 0 {
		w.input = w.packInput
	} else {
		w.input = w.baseInput
	}
}

func (m liveModel) packKey(v tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := v.String()
	if m.pack.step == "history" || m.pack.step == "details" {
		w := &m.pack
		back, shortcut := "review", "d"
		if w.step == "history" {
			back, shortcut = "versions", "h"
		}
		switch k {
		case shortcut, "esc":
			w.step = back
			w.lines = nil
			w.offset = 0
		case "ctrl+c":
			m.pack = packScreen{}
		default:
			if m.width >= 64 && m.height >= 17 {
				w.offset = scrollReport(k, w.offset, len(w.lines), m.pageSize())
			}
		}
		return m, nil
	}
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
	case "advanced":
		w.adjust(k)
	case "versions":
		if !m.classic && (k == "u" || k == "v" && m.state.java.Store.Entries[w.spec.ID].Rollback != "") {
			m.pack = packScreen{}
			return m.Update(v)
		}
		if !m.classic && k == "h" {
			history := m.state.java.Store.Entries[w.spec.ID].History
			if len(history) > 0 {
				w.step = "history"
				w.offset = 0
				w.lines = nil
				for i := len(history) - 1; i >= 0; i-- {
					w.lines = append(w.lines, fmt.Sprintf("%4d   %s", i+1, history[i]))
				}
			}
		}
		return m, nil
	case "review":
		if k == "f5" && w.guided && w.current == "" && w.plan.report != nil && w.plan.report.Downloads >= 100 {
			r, err := instances.Resources()
			if err != nil {
				m.msg = err.Error()
				return m, nil
			}
			next, err := heavyProfile(w.review.Spec, m.fleet, r)
			if err != nil {
				m.msg = err.Error()
				return m, nil
			}
			w.review.Spec = next
			w.spec = next
			w.review.Accept = false
			m.msg = "Sugestão aplicada à prévia. Confira e aceite a EULA."
			return m, nil
		}
		if k == "d" && len(w.plan.details) > 0 {
			w.step = "details"
			w.offset = 0
			m.reflowChanges()
			return m, nil
		}
		if k == "j" && w.current == "" && w.review.Java.Suggested != nil {
			if w.review.Spec.JavaMajor == 0 {
				w.review.SelectSuggested()
			} else {
				w.review.Spec.JavaMajor = 0
				w.review.Spec.JavaLayout = ""
			}
			w.review.Accept = false
			m.msg = "Java alterado. Revise e aceite a EULA."
			return m, nil
		}
		if k == "e" {
			w.review.Accept = !w.review.Accept
			m.msg = ""
		}
		if k == "enter" {
			if !w.review.Accept {
				m.msg = "Aceite a EULA com e para confirmar."
				return m, nil
			}
			if len(m.fleet.Running) > 0 {
				m.msg = "Pare todas as JVMs locais."
				return m, nil
			}
			m.msg = ""
			if w.current == "" {
				m.proposal = w.review
				m.pending = "install"
			} else {
				m.pending = "update"
			}
			m.busy = true
			return m, m.perform
		}
	default:
		m.msg = ""
		if w.step == "file" && w.current == "" {
			switch k {
			case "left", "right":
				d := 1
				if k == "left" {
					d = -1
				}
				w.selectSource((w.source + len(sources) + d) % len(sources))
				return m, nil
			case "f3":
				w.step = "advanced"
				return m, nil
			case "f4":
				if w.source == 0 {
					w.optional = !w.optional
				}
				return m, nil
			}
		}
		switch k {
		case "enter":
			if w.step == "id" {
				spec, err := m.state.java.Store.Profile(w.input)
				if err != nil {
					m.msg = err.Error()
					return m, nil
				}
				spec = fitProfile(spec, m.fleet.Budget)
				w.spec = spec
				w.input = w.packInput
				if w.source != 0 {
					w.input = w.baseInput
				}
				w.step = "file"
				w.guided = true
				m.restoreDraft()
				return m, nil
			}
			m.busy = true
			return m, m.reviewPack(nil)
		case "ctrl+u":
			w.input = ""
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
	if w.step == "details" {
		n := len(w.plan.details)
		end := min(n, w.offset+max(1, m.height-4))
		return append([]string{fmt.Sprintf("MUDANÇAS %d–%d/%d | ↑↓ PgUp PgDown | Esc volta", w.offset+1, end, n)}, w.plan.details[w.offset:end]...)
	}
	if m.busy {
		if m.pending == "install" || m.pending == "update" {
			return []string{"Instalando " + w.spec.ID, "Aguarde a publicação da nova geração..."}
		}
		return []string{"Minecraft | " + w.spec.ID, "Verificando origem e distribuição. Aguarde..."}
	}
	if w.step == "advanced" || w.step == "file" && w.current == "" {
		return m.sourceLines()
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
		plan := w.plan
		loader := plan.loader
		if plan.installer != "" {
			loader += " | instalador " + plan.installer
		}
		lines := []string{title + " | " + p.Spec.ID, p.Name + " " + p.Version, "Minecraft " + p.Minecraft + " | " + loader, p.JavaReview(), choice, fmt.Sprintf("Porta %d | %d MiB | %d arquivos | %d opcionais fora", p.Spec.Game, p.Spec.Limit, plan.downloads, plan.skipped), "SHA-256 do pacote", p.Hash[:32], p.Hash[32:]}
		if w.guided && w.current == "" && plan.report != nil && plan.report.Downloads >= 100 {
			lines[4] = fmt.Sprintf("F5 sugerir RAM e CPU | %d arquivos | %d fora", plan.downloads, plan.skipped)
			if p.Java.Suggested != nil {
				lines[4] += " | j Java"
			}
			lines[5] = fmt.Sprintf("Porta %d | heap %d | RAM %d MiB | CPU %d%%", p.Spec.Game, p.Spec.Heap, p.Spec.Limit, p.Spec.CPU)
		}
		if plan.clean != nil {
			lines = lines[:6]
			lines[1] = "Distribuição oficial • servidor limpo"
			lines[5] = fmt.Sprintf("%s | heap %d | limite %d MiB", p.Spec.Endpoint(), p.Spec.Heap, p.Spec.Limit)
		} else if plan.optional {
			lines[6] = "SHA-256 do pacote | inclui opcionais"
		}
		if len(plan.base) == 64 {
			lines = append(lines, "SHA-256 da distribuição", plan.base[:32], plan.base[32:])
		}
		notice := "https://aka.ms/MinecraftEULA | revise antes de aceitar"
		if w.current != "" {
			notice = "d detalhes | conflitos de configuração impedem a troca"
		}
		return append(lines, notice, fmt.Sprintf("e alterna EULA Minecraft | %s", map[bool]string{true: "aceita", false: "pendente"}[p.Accept]), "Enter confirma | Esc cancela", m.msg)
	}
	title := "Arquivo .mrpack ou modrinth:slug@versão | " + w.spec.ID
	if w.step == "id" {
		title = "Nova instância | ID"
	}
	input := []rune(w.input)
	return []string{title, "> " + string(input[max(0, len(input)-(m.width-5)/2):]), m.msg, "Enter avança | Esc cancela"}
}

func (m liveModel) reviewPack(prepared *instances.Proposal) tea.Cmd {
	return func() tea.Msg {
		p := prepared
		if prepared != nil {
			copy := *prepared
			p = &copy
		}
		if p == nil {
			var err error
			if m.pack.current == "" {
				if err = m.checkInstallProfile(m.pack.spec); err != nil {
					return reviewed{err: err}
				}
				if m.pack.source != 0 {
					return m.reviewBase()
				}
			}
			file := m.pack.input
			if remote, ok := strings.CutPrefix(file, "modrinth:"); ok {
				file, err = m.fetchReview(remote)
				if err != nil {
					return reviewed{err: err}
				}
			}
			p, err = instances.Review(m.pack.spec, file, m.pack.current, false)
			if err != nil {
				return reviewed{err: err}
			}
			p.SelectSuggested()
		}
		plan, err := previewPack(m.state.java.Ctx, p, m.pack.optional)
		if err == nil && p.Current != "" {
			plan.details, err = m.state.java.Store.PreviewUpdate(m.state.java.Ctx, p, plan.report.Checksums, plan.report.Bytes)
			if err == nil {
				plan.details = append([]string{"Novo " + plan.loader}, plan.details...)
			}
		}
		return reviewed{p: p, plan: plan, err: err}
	}
}

// Keep at most one remote archive for this live session. Local files are never removed.
func (m liveModel) fetchReview(remote string) (string, error) {
	slug, v, pinned := strings.Cut(remote, "@")
	if slug == "" || pinned && v == "" || m.state.downloads == "" {
		return "", errors.New("use modrinth:slug ou modrinth:slug@versão")
	}
	q := provision.PackQuery{Project: slug, Version: v}
	if !pinned && m.pack.current != "" {
		var meta instances.PackIndex
		entry := m.state.java.Store.Entries[m.pack.spec.ID]
		if entry == nil || json.Unmarshal(entry.Pack, &meta) != nil || meta.Dependencies["minecraft"] == "" {
			return "", errors.New("perfil sem versão, informe slug@versão")
		}
		q.Minecraft = meta.Dependencies["minecraft"]
		q.Loader = "vanilla"
		for k := range meta.Dependencies {
			if k != "minecraft" {
				q.Loader = strings.TrimSuffix(k, "-loader")
			}
		}
	}
	ctx, cancel := context.WithTimeout(m.state.java.Ctx, 4*time.Minute)
	defer cancel()
	_, data, err := provision.FetchPack(ctx, q)
	if err != nil {
		return "", err
	}
	path := filepath.Join(m.state.downloads, "selection.mrpack")
	return path, os.WriteFile(path, data, 0600)
}

func setupScreen(args []string) (packScreen, error) {
	w := packScreen{step: "id"}
	if len(args) == 0 {
		return w, nil
	}
	if len(args) != 2 || args[1] == "" || len(args[1]) > 4096 || printable(args[1]) != args[1] {
		return w, errors.New("origem inválida")
	}
	switch args[0] {
	case "-version":
		if _, err := instances.RecommendedJava(args[1]); err != nil {
			return w, err
		}
		w.source, w.baseInput = 1, args[1]
	case "-mrpack":
		if !filepath.IsAbs(args[1]) || !strings.HasSuffix(args[1], ".mrpack") {
			return w, errors.New("informe o caminho absoluto do .mrpack")
		}
		w.packInput = args[1]
	default:
		return w, errors.New("use -version ou -mrpack")
	}
	return w, nil
}

// Keep generated profiles consistent between the wizard and hub profile.
func fitProfile(s instances.Server, b instances.Budget) instances.Server {
	if b.Memory >= 1024 && b.Memory < s.Limit {
		s.Limit = b.Memory
		s.Heap = max(512, s.Limit-1024)
	}
	if b.CPU > 0 {
		s.CPU = min(s.CPU, b.CPU)
	}
	return s
}
