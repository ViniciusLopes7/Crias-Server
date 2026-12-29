package main

import (
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

const firewall = "/usr/bin/firewall-cmd"

func privateV4(ip string) bool {
	a, e := netip.ParseAddr(ip)
	return e == nil && a.Is4() && a.IsPrivate()
}

func gameRule(source, port, protocol string) (string, error) {
	n, e := strconv.ParseUint(port, 10, 16)
	if e != nil || n < 1024 || !privateV4(source) || (protocol != "tcp" && protocol != "udp") {
		return "", errors.New("use IPv4 privado individual, porta de 1024 a 65535 e TCP ou UDP")
	}
	return fmt.Sprintf(`rule family="ipv4" source address="%s/32" port port="%d" protocol="%s" accept`, source, n, protocol), nil
}

func networkPanel(area string, ask func(string) string) error {
	if area == "10" {
		op := pick("Acesso remoto", "Mantenha uma sessão local de recuperação", numbered("Validar configuração SSH", "Editar ajustes locais do SSH", "Recarregar SSH após validação", "Bloquear conexões recebidas no Tailscale", "Voltar a aceitar conexões pelo Tailscale", "Permissões da rede Tailscale", "Conectar Tailscale"), ask)
		switch op {
		case "1":
			return verifySSH()
		case "2":
			if reviewInput(ask, "Abre o editor do sistema para /etc/ssh/sshd_config.d/90-crias-hub.conf. Um erro pode impedir o próximo acesso. O serviço não será recarregado.", "Digite editar para continuar") != "editar" {
				return nil
			}
			if err := child("/usr/bin/sudo", "-e", "--", "/etc/ssh/sshd_config.d/90-crias-hub.conf"); err != nil {
				return err
			}
			return verifySSH()
		case "3":
			if reviewInput(ask, "Confirme outro acesso ao computador antes de recarregar sshd.", "Digite recarregar") == "recarregar" {
				if err := child("/usr/bin/sudo", "--", "/usr/bin/sshd", "-t"); err != nil {
					return err
				}
				return child("/usr/bin/sudo", "--", systemctl, "reload", "sshd.service")
			}
		case "4", "5":
			desc := "Bloquear novas conexões Tailscale neste computador, inclusive acesso remoto."
			if op == "5" {
				desc = "Aceitar conexões conforme as permissões da rede Tailscale."
			}
			if reviewInput(ask, desc, "Digite alterar") == "alterar" {
				return child("/usr/bin/sudo", "--", "/usr/bin/tailscale", "set", "--shields-up="+strconv.FormatBool(op == "4"))
			}
		case "6":
			return externalPage("https://login.tailscale.com/admin/acls", ask)
		case "7":
			if ask("Digite conectar para iniciar a autorização") == "conectar" {
				return child("/usr/bin/sudo", "--", "/usr/bin/tailscale", "up")
			}
		}
		return nil
	}
	op := pick("Rede do computador", "Firewalld · acesso individual pela LAN", numbered("Zonas ativas", "Consultar regras da zona", "Permitir um jogador por uma hora", "Revogar permissão temporária", "Painel do roteador"), ask)
	switch op {
	case "":
		return nil
	case "1":
		return toolOutput(firewall, "--get-active-zones")
	case "5":
		addr := ask("IPv4 privado do roteador")
		if addr == "" {
			return nil
		}
		if !privateV4(addr) {
			return errors.New("informe o IPv4 privado do roteador")
		}
		return externalPage("https://"+addr+"/", ask)
	case "2", "3", "4":
		zone := ask("Nome da zona ativa do firewalld")
		if zone == "" {
			return nil
		}
		if !regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_-]{0,31}$`).MatchString(zone) {
			return errors.New("zona inválida")
		}
		if op == "2" {
			return toolOutput(firewall, "--zone="+zone, "--list-all")
		}
		source := ask("IPv4 privado do jogador na LAN")
		if source == "" {
			return nil
		}
		port := ask("Porta do jogo · nunca informe a porta RCON")
		if port == "" {
			return nil
		}
		protocol := chooseValue("Protocolo do jogo", []string{"tcp", "udp"}, false, ask)
		if protocol == "" {
			return nil
		}
		rule, err := gameRule(source, port, protocol)
		if err != nil {
			return err
		}
		args := []string{"--", firewall, "--zone=" + zone, "--add-rich-rule=" + rule, "--timeout=3600"}
		action := "permitir"
		if op == "4" {
			args[3] = "--remove-rich-rule=" + rule
			args = args[:4]
			action = "revogar"
		}
		if reviewInput(ask, "Zona "+zone+" · regra em execução\n"+rule+"\nA permissão temporária expira em uma hora.", "Digite "+action) == action {
			return child("/usr/bin/sudo", args...)
		}
	}
	return nil
}
func verifySSH() error {
	if err := child("/usr/bin/sudo", "--", "/usr/bin/sshd", "-t"); err != nil {
		return err
	}
	return present("SSH", "Sintaxe válida. Confira o acesso antes de recarregar.")
}
func externalPage(url string, ask func(string) string) error {
	if !amethystUI() {
		return present("Acesso externo", url)
	}
	if reviewInput(ask, strings.Join([]string{url, "Autorize no serviço externo. Sem navegador, use o endereço em outro dispositivo."}, "\n"), "Digite abrir para usar o navegador local ou Esc para voltar") == "abrir" {
		return child("/usr/bin/xdg-open", url)
	}
	return nil
}
