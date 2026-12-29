package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

// Generate the token from this exact preview. The controller rechecks the
// plan on commit. A partial or malformed report cannot authorize a change.
func reviewPlan(tui string, argv []string, title string, ask func(string) string) error {
	var data, diag displayBuffer
	cmd := exec.Command(tui, argv...)
	cmd.Stdout = &data
	cmd.Stderr = &diag
	if err := withProgress(title, cmd.Run); err != nil {
		return fmt.Errorf("%w · %s", err, diag.String())
	}
	var plan struct{ Confirm, Confirmation string }
	if data.truncated || json.Unmarshal(data.Bytes(), &plan) != nil {
		return errors.New("prévia incompleta")
	}
	token := plan.Confirmation
	if token == "" {
		token = plan.Confirm
	}
	var body displayBuffer
	if err := renderJSON(&body, bytes.NewReader(data.Bytes())); err != nil || body.truncated {
		return errors.New("não foi possível exibir toda a prévia")
	}
	if token == "" {
		return present(title, body.String())
	}
	if !shaRE.MatchString(token) {
		return errors.New("código da prévia inválido")
	}
	word := "EXCLUIR"
	if argv[2] == "tune" {
		word = "aplicar"
	}
	if reviewInput(ask, title+"\n"+body.String(), "Digite "+word+" para confirmar ou Esc para voltar") != word {
		return nil
	}
	return reportChild(tui, true, append(argv, "--confirm", token)...)
}
func advancedTools(root string, ask func(string) string) error {
	tui := filepath.Join(root, "native/bin", binary)
	area := filepath.Join(root, "instances")
	op := pick("Operações avançadas", "Instâncias, exportações e diagnóstico", numbered("Catálogo detalhado", "Unidade prevista do serviço", "Perfil da unidade", "Verificar pasta exportada", "Recuperar pasta exportada", "Retenção de ZIPs no cofre", "Verificar o Arch", "Relatório de auditoria detalhado", "Verificar perfil de serviço", "Configurações dos mods", "Rede do Simple Voice Chat", "Assistente de dependências", "Controlador · operações especializadas"), ask)
	switch op {
	case "":
		return nil
	case "1":
		return reportChild(tui, true, "--instances", area, "list")
	case "2", "3", "6", "10", "11":
		ids := hubIDs(area)
		if len(ids) == 0 {
			return errors.New("crie uma instância primeiro")
		}
		id := chooseValue("Instância", ids, false, ask)
		if id == "" {
			return nil
		}
		if op == "6" {
			dir, err := browse("", "", true, ask)
			if err != nil || dir == "" {
				return err
			}
			keep := ask("Quantidade de ZIPs a manter (mínimo 1)")
			if keep == "" {
				return nil
			}
			return reviewPlan(tui, []string{"--instances", dir, "prune-zip", id, keep}, "Retenção de ZIPs", ask)
		}
		if op == "10" || op == "11" {
			return localFiles(area, id, op == "11", ask)
		}
		return reportChild(tui, op == "3", "--instances", area, map[string]string{"2": "unit", "3": "unit-profile"}[op], id)
	case "4", "5":
		dir, err := browse("", "", true, ask)
		if err != nil || dir == "" {
			return err
		}
		hash := ask("SHA-256 esperado")
		if hash == "" {
			return nil
		}
		if op == "4" {
			return reportChild(tui, true, "--instances", dir, "verify", hash)
		}
		dst := ask("Pasta nova para recuperação")
		if dst == "" {
			return nil
		}
		return reportChild(tui, false, "--instances", dst, "recover", dir, hash)
	case "7":
		return reportChild("/proc/self/exe", true, "arch-check")
	case "8":
		return reportChild("/proc/self/exe", true, "host-audit", "-json")
	case "9":
		path, err := browse("", ".json", false, ask)
		if err != nil || path == "" {
			return err
		}
		return reportChild("/proc/self/exe", true, "service-check", path)
	case "12":
		game := chooseValue("Jogo", []string{"minecraft", "terraria"}, false, ask)
		if game == "" {
			return nil
		}
		args := []string{"-game", game}
		if game == "minecraft" {
			v := ask("Versão do Minecraft")
			if v == "" {
				return nil
			}
			args = append(args, "-version", v)
		}
		return dependencyPanel(root, args, ask)
	case "13":
		return controllerTools(root, ask)
	}
	return nil
}
func controllerTools(root string, ask func(string) string) error {
	op := pick("Controlador", "Escolha a operação", numbered("Preparar RCON local", "Retomar salvamento após backup interrompido", "Validar plano de provisionamento", "Diagnosticar portas do provisionamento", "Escolher utilitário de monitoramento", "Preparar gerenciador de arquivos", "Abrir gerenciador de arquivos do jogo"), ask)
	switch op {
	case "1", "2", "7":
		area := filepath.Join(root, "instances")
		ids := hubIDs(area)
		if len(ids) == 0 {
			return errors.New("crie uma instância primeiro")
		}
		id := chooseValue("Instância", ids, false, ask)
		if id == "" {
			return nil
		}
		st, err := instances.Open(area)
		if err != nil {
			return err
		}
		defer st.Close()
		dir, err := st.Path(id)
		if err != nil {
			return err
		}
		if op == "7" {
			return extraTools("files-open", []string{"-dir", dir})
		}
		port := fmt.Sprint(st.Entries[id].Server.RCON)
		action := map[string]string{"1": "setup-console", "2": "backup-resume"}[op]
		args := []string{action, "-dir", dir, "-port", port}
		if reviewInput(ask, dir+" · RCON "+port+" · "+action, "Digite aplicar para continuar") != "aplicar" {
			return nil
		}
		if op == "1" {
			args = append(args, "-apply")
		}
		return reportChild("/proc/self/exe", false, args...)
	case "3", "4":
		src, err := browse("", "", true, ask)
		if err != nil || src == "" {
			return err
		}
		return reportChild("/proc/self/exe", true, map[string]string{"3": "provision-check", "4": "provision-doctor"}[op], "-output", src)
	case "5":
		what := chooseValue("Monitor externo", []string{"cpu", "disk", "net"}, false, ask)
		if what == "" {
			return nil
		}
		if what == "disk" {
			return monitorTool([]string{"disk", root})
		}
		return monitorTool([]string{what})
	case "6":
		if reviewInput(ask, "Instalar Midnight Commander no Arch", "Digite instalar para continuar com sudo") == "instalar" {
			return administrative(os.Stdin, "setup-files", "-apply")
		}
	}
	return nil
}
func localFiles(area, id string, voice bool, ask func(string) string) error {
	st, err := instances.Open(area)
	if err != nil {
		return err
	}
	defer st.Close()
	dir, err := st.Path(id)
	if err != nil {
		return err
	}
	if voice {
		return reportChild("/proc/self/exe", true, "voice-network", "-dir", dir)
	}
	return configEditor(dir, "minecraft", ask)
}
func dependencyPanel(root string, args []string, ask func(string) string) error {
	p, err := dependencies(args)
	if err != nil {
		return err
	}
	w := firstWizard{root: root, ask: ask, run: runHost}
	if reviewInput(ask, strings.Join(p.Packages, ", "), "Digite instalar para conferir dependências com sudo") != "instalar" {
		return nil
	}
	if err = administrative(os.Stdin, append([]string{"host-install", "-apply"}, args...)...); err != nil {
		return err
	}
	w.done = append(w.done, "Dependências verificadas.")
	return w.outcome()
}

// A world backup has a different layout from a complete instance archive.
func restoreMinecraft(ask func(string) string) error {
	src, err := browse("", ".zip", false, ask)
	if err != nil || src == "" {
		return err
	}
	world := ask("Nome do mundo dentro do ZIP")
	if world == "" {
		return nil
	}
	parent, err := browse("", "", true, ask)
	if err != nil || parent == "" {
		return err
	}
	name := ask("Nome da nova pasta de recuperação")
	if name == "" {
		return nil
	}
	if !filepath.IsLocal(name) || name == "." || filepath.Base(name) != name {
		return errors.New("use um nome simples para a pasta")
	}
	dest := filepath.Join(parent, name)
	hash, err := controllerDigest(src)
	if err != nil {
		return err
	}
	args := []string{"backup-restore", "-file", src, "-sha256", hash, "-world", world, "-output", dest}
	if err = reportChild("/proc/self/exe", false, args...); err != nil {
		return err
	}
	if reviewInput(ask, fmt.Sprintf("%s → %s\nMundo %s · SHA-256 calculado %s", src, dest, world, hash), "Digite restaurar para extrair em uma pasta nova") != "restaurar" {
		return nil
	}
	return reportChild("/proc/self/exe", false, append(args, "-apply")...)
}
