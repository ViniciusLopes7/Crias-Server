# Crias-Server

O **Crias Hub** é um painel de terminal para administrar Minecraft e Terraria em Arch Linux x86-64. Você pode usar o painel no próprio servidor ou por SSH. O Hub inclui um controlador e uma interface em Go. Os jogos e seus runtimes são instalados separadamente.

**Em desenvolvimento** · A [RC6](docs/hub-rc6.md) inclui migração do Bash, serviços Minecraft e [novos menus de Terraria, backups, atualização e acesso remoto](docs/hub-rc6-p1.md). A [busca de ações](docs/hub-rc6-p2.md) permite operar o Minecraft sem decorar os atalhos. O download abaixo instala a RC5.

## Instalar a RC5 por download

A [pré-release C03 RC5](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc5) oferece o comando `hub`, menus por setas e Tab. O instalador reúne os dois binários e dispensa Git e Go. A [homologação](docs/hub-rc5-audit.md) usou Arch em QEMU.

**Já usa o Hub Bash?** A RC5 não migra automaticamente mundos, contas ou serviços. Faça um backup e [teste em uma pasta separada](docs/hub-rc5.md) antes de trocar. Se já usa uma versão nativa em Go, siga o [roteiro de atualização](docs/updates.md).

Use uma conta comum com `curl` e `sha256sum`. O comando cria uma pasta em seu diretório pessoal, baixa o instalador e confere a soma antes de abrir o assistente.

```sh
(
  set -eu
  pasta=$(mktemp -d "$HOME/crias-XXXXXXXX")
  cd "$pasta"
  printf 'Instalador em %s\n' "$pasta"
  curl --fail-early -fsSLO 'https://github.com/ViniciusLopes7/Crias-Server/releases/download/hub-c03-rc5/crias-install{,.sha256}'
  sha256sum -c crias-install.sha256
  chmod 700 crias-install
  ./crias-install -guided
)
```

Abra um novo terminal e digite `hub` em minúsculas. A opção **9** reúne as ferramentas por categoria. O destino padrão é `~/.local/share/crias-hub`. No assistente, escolha **1** para Minecraft ou **3** para Terraria. As alterações administrativas pedem confirmação própria. [Acompanhe a primeira instalação](docs/tutorial.md).

## O que você quer fazer agora?

| Tarefa | Guia |
| --- | --- |
| Criar um servidor ou importar um modpack | [Minecraft](docs/minecraft/README.md) · [MRPack e Modrinth](docs/minecraft/modpacks.md) |
| Jogar com amigos e manter o servidor após sair do SSH | [Instâncias locais e systemd](docs/hub-minecraft-instances.md) · [Rede privada](docs/Tailscale.md) |
| Administrar um mundo Terraria | [Terraria](docs/terraria/README.md) · [tModLoader](docs/tmodloader.md) |
| Localizar uma opção ou um comando | [Teclas do painel](docs/tui.md) · [CLI da RC5](docs/hub-cli.md) |
| Proteger o progresso antes de atualizar | [Backup e recuperação](docs/restore.md) · [Atualizações](docs/updates.md) |
| Investigar falhas ou falta de memória | [Diagnóstico](docs/tutorial.md#quando-algo-falhar) · [RAM, CPU e disco](docs/hardware-tuning.md) |

**Onde está o mundo ativo?** Ao fechar o painel de jogo local, o Hub encerra as JVMs da sessão. Um serviço systemd opera outra cópia do mundo. O backup do catálogo local só protege a cópia local.

[Documentação completa](docs/README.md) · [Arquitetura](docs/architecture.md) · [Como contribuir](CONTRIBUTING.md) · [Próximas etapas](ROADMAP.md) · [Histórico](CHANGELOG.md)
