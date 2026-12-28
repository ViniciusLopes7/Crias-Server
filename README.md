# Crias-Server

O **Crias Hub** é um painel de terminal para administrar Minecraft e Terraria em Arch Linux x86-64. Você pode usar o painel no próprio servidor ou por SSH. O Hub inclui um controlador e uma interface em Go. Os jogos e seus runtimes são instalados separadamente.

## Qual versão usar?

| Quero… | Caminho | Como reabrir |
| --- | --- | --- |
| Instalar por download, sem Git ou Go | [Pré-release C03 RC4](docs/hub-rc.md) | `"$HOME/.local/share/crias-hub/native/bin/crias-hubctl" welcome` |
| Usar o comando `hub` e completar nomes com Tab | [Compilar a RC5 homologada](docs/hub-arch.md#pelo-repositório) | `hub` em um terminal novo |

A [RC5 passou no Arch em QEMU](docs/hub-rc5-audit.md). O download abaixo continua na **RC4**. Para testar a RC5 em outra pasta, escolha uma raiz separada e veja como [isolar o atalho](docs/hub-arch.md#pelo-repositório).

## Instalar a RC4 por download

Use uma conta comum com `curl` e `sha256sum`. O comando cria uma pasta em seu diretório pessoal, baixa o instalador e confere a soma antes de abrir o assistente. Se já usa o Hub, consulte [atualização e reversão](docs/updates.md) primeiro.

```sh
(
  set -eu
  pasta=$(mktemp -d "$HOME/crias-XXXXXXXX")
  cd "$pasta"
  printf 'Instalador em %s\n' "$pasta"
  curl --fail-early -fsSLO 'https://github.com/ViniciusLopes7/Crias-Server/releases/download/hub-c03-rc4/crias-install{,.sha256}'
  sha256sum -c crias-install.sha256
  chmod 700 crias-install
  ./crias-install -guided
)
```

O destino padrão é `~/.local/share/crias-hub`. No assistente, escolha **1** para Minecraft ou **3** para Terraria. As alterações administrativas pedem confirmação própria. [Acompanhe a primeira instalação](docs/tutorial.md).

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
