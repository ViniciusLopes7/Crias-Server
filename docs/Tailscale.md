# Jogar ou administrar pela rede privada

**RC6 em desenvolvimento** · Consulte os [novos menus e procedimentos](hub-rc6-p1.md).

O Hub pode incluir o pacote Tailscale no plano do Arch. Ativar o serviço, autenticar o dispositivo e autorizar outros usuários são etapas separadas.

## Conferir o servidor

O exemplo usa Minecraft 1.20.1. Revise a lista `Missing` antes de decidir o que instalar.

```sh
hub ctl host-plan -game minecraft -version 1.20.1 -tailscale
```

Se o Tailscale já estiver configurado, consulte o serviço e o endereço da máquina.

```sh
systemctl is-active tailscaled
tailscale status
tailscale ip -4
```

## Conferir a conexão

1. Confirme que o dispositivo do jogador tem acesso ao servidor na rede privada.
2. Verifique o endereço de escuta do jogo. Na RC5, a partida local de Minecraft e a primeira implantação gerenciada exigem `server-ip=127.0.0.1`, RCON e Query desligados. O IP da rede privada sozinho não permite entrar. Mudar apenas o IP no arquivo impede a validação local. Planeje o acesso de rede separadamente e teste com outro cliente antes de migrar o mundo.
3. Confira a porta do servidor correto. Em Minecraft, consulte `hub list` para o perfil local. No Terraria, consulte `config/serverconfig.txt`.
4. Teste a entrada de outra máquina autorizada. Se só a voz falhar, confira a [porta UDP do mod](minecraft/mods.md).

Para administrar pelo SSH, considere que encerrar a conexão pode interromper uma sessão local. Use um [serviço persistente](hub-minecraft-instances.md) quando o jogo precisar continuar. O [agente Discord](../discord-agent/README.md) é opcional e tem configuração própria.
