package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"golang.org/x/term"
)

func remoteMenu(root string, ask func(string) string) error {
	op := pick("Discord e acesso remoto", "Conexões do host • revise cada ativação", numbered("Gerar configuração do agente e bot Discord", "Consultar Tailscale", "Instalar e conectar Tailscale", "Consultar SSH", "Instalar e ativar SSH", "Ver endereços para jogadores", "Ver estado do agente Discord do sistema", "Rede, firewall e roteador", "Instalar e controlar Discord local", "Acesso SSH e Tailscale"), ask)
	switch op {
	case "8", "10":
		return networkPanel(op, ask)
	case "9":
		return discordPanel(root, ask)
	case "1":
		return discordMenu(root, ask)
	case "2":
		return toolOutput("/usr/bin/tailscale", "status")
	case "4":
		return toolOutput(systemctl, "--no-pager", "status", "sshd.service")
	case "7":
		return toolOutput(systemctl, "--no-pager", "status", "crias-agent.service")
	case "6":
		list, err := instances.Endpoints()
		if err != nil {
			return err
		}
		var info strings.Builder
		for _, a := range list {
			fmt.Fprintf(&info, "%s • %s • %s\n", a.Mode, cleanText(a.Device), a.IP)
		}
		return present("Endereços", info.String()+"Escolha o endereço do jogo no menu 8. Confira permissões da rede e firewall.")
	case "3", "5":
		mode := "tailscale"
		detail := "O daemon será ativado no boot. O login é separado."
		if op == "5" {
			mode = "openssh"
			detail = "O SSH aceitará conexões nas interfaces definidas pelo sshd. Confira autenticação e firewall."
		}
		if reviewInput(ask, detail, "Digite "+mode+" para instalar e habilitar no boot com sudo") != mode {
			return nil
		}
		if err := administrative(os.Stdin, "host-access", mode); err != nil {
			return err
		}
		if mode == "tailscale" && ask("Digite conectar para iniciar o login no Tailscale") == "conectar" {
			return child("/usr/bin/sudo", "--", "/usr/bin/tailscale", "up")
		}
	}
	return nil
}

func hostAccess(args []string) error {
	if os.Getuid() != 0 || os.Geteuid() != 0 || len(args) != 1 {
		return errors.New("use o assistente administrativo")
	}
	if _, err := os.Stat("/etc/arch-release"); err != nil {
		return err
	}
	unit := map[string]string{"openssh": "sshd.service", "tailscale": "tailscaled.service"}[args[0]]
	if unit == "" {
		return errors.New("serviço inválido")
	}
	if err := installMissing(plan{Packages: []string{args[0]}}, runHost); err != nil {
		return err
	}
	if _, err := runHost(true, systemctl, "enable", "--now", unit); err != nil {
		return err
	}
	_, err := runHost(false, systemctl, "is-active", "--quiet", unit)
	return err
}

var discordSecret = regexp.MustCompile(`^[A-Za-z0-9._-]{24,256}$`)

func discordFiles(root, unit, gameDir string, port int, guild, role, token string) (string, error) {
	for _, id := range []string{guild, role} {
		if n, e := strconv.ParseUint(id, 10, 64); e != nil || n == 0 || strconv.FormatUint(n, 10) != id {
			return "", errors.New("informe IDs numéricos do Discord")
		}
	}
	if !discordSecret.MatchString(token) {
		return "", errors.New("formato do token inválido")
	}
	stack := "minecraft"
	if unit == "terraria.service" {
		stack = "terraria"
	} else if !strings.HasPrefix(unit, "minecraft@") || !strings.HasSuffix(unit, ".service") || !instances.ValidID(strings.TrimSuffix(strings.TrimPrefix(unit, "minecraft@"), ".service")) {
		return "", errors.New("unidade inválida")
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", err
	}
	secret := hex.EncodeToString(key)
	cfg := map[string]any{
		"agent":    map[string]any{"bind_address": "127.0.0.1", "port": 8473, "auth_token": secret},
		"server":   map[string]any{"stack": stack, "service_name": strings.TrimSuffix(unit, ".service"), "server_dir": gameDir, "server_port": port, "rcon": map[string]bool{"enabled": false}},
		"features": map[string]any{"health_check": map[string]any{"passive": true, "interval_seconds": 300}},
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	env := fmt.Sprintf("DISCORD_TOKEN=%s\nDISCORD_GUILD_ID=%s\nDISCORD_ADMIN_ROLE_IDS=%s\nCRIAS_AGENT_HOST=http://127.0.0.1:8473\nCRIAS_AGENT_TOKEN=%s\n", token, guild, role, secret)
	if err = safefs.SafeDir(root, false); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(root, "discord-")
	if err != nil {
		return "", err
	}
	for file, b := range map[string][]byte{"agent.yaml": data, ".env": []byte(env)} {
		if err = os.WriteFile(filepath.Join(dir, file), b, 0600); err != nil {
			os.RemoveAll(dir)
			return "", err
		}
	}
	return dir, nil
}

func discordMenu(root string, ask func(string) string) error {
	profiles, err := serviceProfiles(&instances.Store{})
	if err != nil {
		return err
	}
	names := []string{"terraria.service"}
	for _, s := range profiles {
		names = append(names, s.Unit())
	}
	slices.Sort(names)
	unit := chooseValue("Serviço para o Discord", names, false, ask)
	if unit == "" {
		return nil
	}
	if !slices.Contains(names, unit) {
		return errors.New("serviço desconhecido")
	}
	dir, port := "/opt/terraria-server", 7777
	if unit != "terraria.service" {
		s := profiles[strings.TrimSuffix(strings.TrimPrefix(unit, "minecraft@"), ".service")]
		dir, port = s.Root(), s.Game
	} else {
		var value string
		if amethystUI() {
			var ok bool
			value, ok = field("Discord · Terraria", "Porta do serviço", "", "7777", false, false)
			if !ok {
				return nil
			}
		} else {
			value = ask("Porta do serviço Terraria (Enter usa 7777)")
		}
		if value != "" {
			port, err = strconv.Atoi(value)
			if err != nil || port < 1 || port > 65535 {
				return errors.New("porta inválida")
			}
		}
	}
	fmt.Println("Bot e agente na mesma máquina • RCON desligado. Arquivos privados novos, sem enviar mensagens ou ativar serviços.")
	guild := ask("ID do servidor Discord")
	if guild == "" {
		return nil
	}
	role := ask("ID do cargo administrador")
	if role == "" {
		return nil
	}
	if reviewInput(ask, fmt.Sprintf("%s · porta %d\nServidor Discord %s · cargo %s\nSomente arquivos privados, sem iniciar serviços.", unit, port, guild, role), "Digite gerar para salvar os segredos na pasta privada do Hub") != "gerar" {
		return nil
	}
	var token []byte
	if amethystUI() {
		v, ok := field("Discord · token privado", "Token do bot (oculto)", unit, "", true, true)
		if !ok {
			return nil
		}
		token = []byte(v)
	} else {
		fmt.Print("Token do bot (oculto) > ")
		token, err = term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
	}
	if err != nil {
		return err
	}
	defer clear(token)
	dst, err := discordFiles(root, unit, dir, port, guild, role, string(token))
	if err != nil {
		return err
	}
	return present("Configuração privada", fmt.Sprintf("%s\nSelecione Instalar e controlar Discord local. Autorize %s separadamente.", dst, unit))
}
