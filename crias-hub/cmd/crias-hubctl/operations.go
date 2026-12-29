package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

func selectIP(ask func(string) string) (string, error) {
	list, err := instances.Endpoints()
	if err != nil {
		return "", err
	}
	var items []option
	for _, a := range list {
		items = append(items, option{a.IP, a.Mode + "  " + a.IP + "  " + a.Device, "Somente Minecraft TCP • RCON e Query desligados"})
	}
	summary := "LAN ou Tailscale conectado • sem alteração de firewall"
	if len(items) == 1 {
		summary = "Nenhuma interface privada visível • somente local"
	}
	ip := pick("Rede do jogo", summary, items, ask)
	if ip == "" {
		return "", nil
	}
	for _, a := range list {
		if ip == a.IP {
			return ip, nil
		}
	}
	return "", errors.New("selecione um endereço listado")
}

func administrative(in io.Reader, args ...string) error {
	if err := systemAdmin().verify(); err != nil {
		return fmt.Errorf("prepare o controlador pelo menu 8: %w", err)
	}
	cmd := exec.Command("/usr/bin/sudo", append([]string{"--", adminController}, args...)...)
	cmd.Dir = "/"
	cmd.Stdin = in
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func unitAction(s instances.Server, action string) error {
	p, err := buildUnitPlan(s)
	if err != nil {
		return err
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	in := bytes.NewReader(data)
	switch action {
	case "create":
		return administrative(in, "host-unit", "-confirm", p.Confirm)
	case "resume":
		return administrative(in, "host-unit", "-resume", "-confirm", p.Confirm)
	case "start":
		return administrative(in, "host-start", "-confirm", p.Confirm)
	default:
		return administrative(in, "host-policy", action, p.Confirm)
	}
}

func deployFromCatalog(root string, st *instances.Store, s instances.Server, create bool) error {
	p, err := buildUnitPlan(s)
	if err != nil {
		return err
	}
	local, err := st.UnitProfile(s.ID)
	if err != nil {
		return err
	}
	if local != s {
		return errors.New("perfil local diverge do serviço. Confira a origem antes de copiar")
	}
	dir, err := st.Path(s.ID)
	if err != nil {
		return err
	}
	if err = s.CheckUnitFiles(dir); err != nil {
		return err
	}
	if err = s.CheckAddress(); err != nil {
		return err
	}
	vault, err := os.MkdirTemp(root, ".transfer-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(vault)
	fmt.Println("Verificando a cópia antes de transferir…")
	a, err := st.Archive(context.Background(), s.ID, vault, "")
	if err != nil {
		return err
	}
	f, err := os.Open(filepath.Join(vault, a.Name))
	if err != nil {
		return err
	}
	defer f.Close()
	if create {
		if err = unitAction(s, "create"); err != nil {
			return err
		}
	}
	if err = administrative(f, "host-deploy", "-sha256", a.SHA256, "-confirm", p.Confirm); err != nil {
		return fmt.Errorf("confira o serviço. Se ainda vazio, escolha Concluir cópia: %w", err)
	}
	_ = present("Serviço criado", s.Root()+" · Inicie pelo menu 8. Boot e recuperação são opcionais.")
	return nil
}

func serviceProfiles(st *instances.Store) (map[string]instances.Server, error) {
	profiles := map[string]instances.Server{}
	paths, err := filepath.Glob("/etc/systemd/system/.crias-*.json")
	if err != nil {
		return nil, err
	}
	for _, path := range paths {
		data, err := safefs.Local(path, 64<<10)
		if err != nil {
			return nil, err
		}
		p, err := readUnitPlan(bytes.NewReader(data))
		if err != nil || receipt(p.Profile) != path {
			return nil, fmt.Errorf("perfil inválido em %q", path)
		}
		profiles[p.Profile.ID] = p.Profile
	}
	for id := range st.Entries {
		if _, ok := profiles[id]; ok {
			continue
		}
		s, err := st.UnitProfile(id)
		if err != nil {
			continue
		}
		if _, err = os.Stat("/etc/systemd/system/" + s.Unit()); err == nil {
			profiles[id] = s
		}
	}
	return profiles, nil
}

func operations(root string, ask func(string) string) error {
	action := pick("Rede e serviços", "Minecraft • escolha onde o mundo será usado", numbered(
		"Estado e controle ao vivo", "Rede da instância local", "Publicar como serviço", "Gerenciar serviço instalado", "Migrar Minecraft do Bash", "Preparar controlador administrativo", "Retomar instalação interrompida"), ask)
	err := operation(root, action, ask)
	if err == nil && interactiveMenu() && action != "" && action != "1" && action != "4" {
		ask("Enter para voltar ao início")
	}
	return err
}

func operation(root, action string, ask func(string) string) error {
	switch action {
	case "":
		return nil
	case "1":
		return panelRun(root, []string{"services"})
	case "6":
		w := firstWizard{root: root, ask: ask, run: runHost}
		w.prepareAdmin(systemAdmin())
		if amethystUI() {
			return w.outcome()
		}
		return nil
	}
	st, err := instances.Open(filepath.Join(root, "instances"))
	if err != nil {
		return err
	}
	defer st.Close()
	if action == "5" {
		return migrateMenu(root, st, nil, ask)
	}
	profiles, err := serviceProfiles(st)
	if err != nil {
		return err
	}
	var ids []string
	if action == "4" {
		for id := range profiles {
			ids = append(ids, id)
		}
	} else {
		for id := range st.Entries {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return errors.New("nenhuma instância para esta ação. Crie ou migre um Minecraft primeiro")
	}
	slices.Sort(ids)
	id := chooseValue("Escolha a instância", ids, false, ask)
	if id == "" {
		return nil
	}
	if !slices.Contains(ids, id) {
		return errors.New("ID ausente")
	}
	s, installed := profiles[id]
	if action == "4" {
		return manageService(root, st, s, ask)
	}
	local, err := st.UnitProfile(id)
	if err != nil {
		return err
	}
	path, err := st.Path(id)
	if err != nil {
		return err
	}
	fmt.Printf("Catálogo %q • %s • %d MiB • CPU %d%%\n", path, local.Endpoint(), local.Limit, local.CPU)
	switch action {
	case "2":
		if installed {
			return errors.New("esta cópia já tem serviço. Use Gerenciar serviço instalado → Rede")
		}
		ip, err := selectIP(ask)
		if err != nil || ip == "" {
			return err
		}
		if reviewInput(ask, fmt.Sprintf("Novo endereço %s:%d • confira lista de acesso, mods e firewall antes de compartilhar.\n", ip, local.Game), "Digite aplicar para criar uma geração com esta rede") != "aplicar" {
			return nil
		}
		if err = st.Network(id, ip); err == nil {
			return present("Rede salva", "Inicie em Instâncias Minecraft.")
		}
		return err
	case "3":
		if installed {
			return errors.New("serviço existente. Use Gerenciar serviço instalado")
		}
		if reviewInput(ask, fmt.Sprintf("Destino %s • conta %s • %s\nO catálogo permanece como cópia inicial. Mudanças posteriores ficam no serviço. A partida local deste ID será bloqueada.\n", local.Root(), local.User(), local.Unit()), "Digite publicar para criar e copiar com sudo, sem iniciar") != "publicar" {
			return nil
		}
		return deployFromCatalog(root, st, local, true)
	case "7":
		if reviewInput(ask, local.Unit()+" · "+local.Root(), "Digite retomar para concluir os arquivos pendentes do mesmo perfil") != "retomar" {
			return nil
		}
		if err = unitAction(local, "resume"); err == nil {
			return present("Instalação retomada", "Agora use Gerenciar serviço instalado → Concluir cópia.")
		}
		return err
	}
	return errors.New("opção inválida")
}

func manageService(root string, st *instances.Store, s instances.Server, ask func(string) string) error {
	var last string
	for {
		info, err := runHost(false, systemctl, "show", "-p", "ActiveState,UnitFileState,Restart", s.Unit())
		if err != nil {
			return err
		}
		state := serviceSummary(info)
		opts := []option{
			{"inspect", "Endereço e validação", "Verificar arquivos do serviço e endereço atual"},
			{"start", "Iniciar e verificar", "Aguardar o protocolo Minecraft"},
			{"stop", "Parar", "Encerrar a JVM do serviço"},
			{"network", "Rede do serviço", "Trocar o IP com o serviço parado"},
			{"boot-on", "Ativar no boot", "Conferir cotas e portas dos serviços habilitados"},
			{"boot-off", "Desativar no boot", "Manter o estado atual"},
			{"retry-on", "Recuperar após falha", "Intervalo de 15 s • até 3 partidas em 5 min"},
			{"retry-off", "Desligar recuperação", "Voltar à partida manual após falha"},
			{"reset", "Limpar falha", "Zerar o limite de tentativas após corrigir a causa"},
			{"copy", "Concluir cópia", "Somente para destino vazio"},
			{"return", "Retornar ao catálogo", "Criar outro ID com o serviço parado"},
			{"logs", "Logs recentes", "Consultar o diário da unidade"},
			{"adapt", "Compatibilidade RC5", "Aceitar a parada normal do Java em uma unidade anterior do Hub"},
			{"backups", "Backups automáticos", "Agenda, registros e cópias do serviço"},
		}
		var choices []option
		for i, opt := range opts {
			key := fmt.Sprint(i + 1)
			choices = append(choices, option{key, key + "  " + opt.label, opt.hint})
		}
		choice := pickSections(s.ID+" • "+s.Root(), state, choices, ask, &last, false, []menuSection{{0, "Serviço e rede"}, {4, "Inicialização e recuperação"}, {8, "Manutenção e cópias"}})
		i := slices.IndexFunc(choices, func(o option) bool { return o.key == choice })
		if i < 0 {
			return nil
		}
		err = serviceOperation(root, st, s, state, opts[i], ask)
		if err != nil || !interactiveMenu() {
			return err
		}
		if opts[i].key == "return" {
			ask("Enter para voltar ao início")
			return nil
		}
		ask("Enter para voltar ao serviço")
		profiles, err := serviceProfiles(st)
		if err != nil {
			return err
		}
		refreshed, ok := profiles[s.ID]
		if !ok {
			return errors.New("serviço ausente após a operação")
		}
		s = refreshed
	}
}

func serviceSummary(info string) string {
	props := map[string]string{}
	for _, line := range strings.Split(info, "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok {
			props[k] = v
		}
	}
	display := func(k string, labels map[string]string) string {
		v := props[k]
		if v == "" {
			return "?"
		}
		if label, ok := labels[v]; ok {
			return label
		}
		return cleanText(v)
	}
	return display("ActiveState", map[string]string{"active": "Ativo", "inactive": "Parado", "failed": "Falhou", "activating": "Iniciando", "deactivating": "Parando"}) + " • Boot " + display("UnitFileState", map[string]string{"enabled": "sim", "disabled": "não"}) + " • Recuperação " + display("Restart", map[string]string{"on-failure": "após falha", "no": "não", "always": "sempre"})
}

func serviceOperation(root string, st *instances.Store, s instances.Server, state string, opt option, ask func(string) string) error {
	op := opt.key
	fmt.Println(opt.label, "•", opt.hint)
	if op == "backups" {
		return snapshotMenu(s, ask)
	}
	if op == "logs" {
		return reportChild("/proc/self/exe", true, "logs", "minecraft@"+s.ID, "recent")
	}
	if op == "return" {
		return migrateMenu(root, st, &s, ask)
	}
	if op == "network" {
		ip, err := selectIP(ask)
		if err != nil || ip == "" {
			return err
		}
		s.Bind = ip
		fmt.Println("Novo endereço", s.Endpoint(), "• confira firewall e lista de acesso. RCON e Query serão desligados.")
	}
	fmt.Println("Serviço", s.Unit(), "•", s.Root(), "•", state)
	if op != "inspect" && reviewInput(ask, fmt.Sprintf("%s · %s\n%s · %s\n%s", opt.label, s.Unit(), s.Endpoint(), state, opt.hint), "Digite confirmar para aplicar a operação com sudo") != "confirmar" {
		return nil
	}
	if op == "copy" {
		return deployFromCatalog(root, st, s, false)
	}
	if err := unitAction(s, op); err != nil {
		return err
	}
	_ = present("Serviço", "Operação concluída em "+s.Unit()+"\n"+s.Endpoint()+" · "+s.Root())
	return nil
}
