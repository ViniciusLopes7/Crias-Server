# Jogar ou administrar pela rede privada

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
2. Verifique o endereço de escuta do jogo. Se estiver limitado a `127.0.0.1`, o IP privado da máquina por si só não permitirá entrar. Revise o modo de implantação antes de mudar a configuração.
3. Confira a porta do servidor correto. Em Minecraft, consulte `hub list` para o perfil local. No Terraria, consulte `config/serverconfig.txt`.
4. Teste a entrada de outra máquina autorizada. Se só a voz falhar, confira a [porta UDP do mod](minecraft/mods.md).

Para administrar pelo SSH, considere que encerrar a conexão pode interromper uma sessão local. Use um [serviço persistente](hub-minecraft-instances.md) quando o jogo precisar continuar. O [agente Discord](../discord-agent/README.md) é opcional e tem configuração própria.
