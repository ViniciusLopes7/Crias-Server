# Crias-Server

O **Crias Hub** é um painel de terminal para administrar Minecraft e Terraria em Arch Linux x86-64. Você pode usar o painel no próprio servidor ou por SSH. O Hub inclui um controlador e uma interface em Go. Os jogos e seus runtimes são instalados separadamente.

## Instalar a RC7 por download

A [pré-release C03 RC7](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc7) inclui os dois binários para Linux x86-64. Depois da instalação, digite `hub` para abrir o [Amethyst Grafite](docs/hub-rc7.md). Use o mouse ou o teclado para alternar entre **Servidores** e **Sistema**. A instalação pelo pacote dispensa Git e Go.

**Já usa o Hub?** Faça uma cópia externa dos mundos e das configurações antes de testar. No Hub Go, siga o [roteiro de atualização](docs/updates.md). Para trazer um servidor Bash, escolha **8 → Migrar Minecraft do Bash** e [revise os dados antes de copiar](docs/hub-rc6.md). A instalação por si só mantém os mundos antigos separados.

Use uma conta comum com `curl` e `sha256sum`. O comando cria uma pasta em seu diretório pessoal, baixa o instalador e confere a soma antes de abrir o assistente.

```sh
(
  set -eu
  pasta=$(mktemp -d "$HOME/crias-XXXXXXXX")
  cd "$pasta"
  printf 'Instalador em %s\n' "$pasta"
  curl --fail-early -fsSLO 'https://github.com/ViniciusLopes7/Crias-Server/releases/download/hub-c03-rc7/crias-install{,.sha256}'
  sha256sum -c crias-install.sha256
  chmod 700 crias-install
  ./crias-install -guided
)
```

Abra um novo terminal e digite `hub` em minúsculas. A opção **9** reúne as ferramentas por categoria. O destino padrão é `~/.local/share/crias-hub`. No assistente, escolha **1** para Minecraft ou **3** para Terraria. As alterações administrativas pedem confirmação própria. [Acompanhe a primeira instalação](docs/tutorial.md).

Para consultar a versão anterior, veja a [pré-release RC6](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc6). A [homologação da RC7 no Arch](docs/hub-rc7.md#p5--homologação-em-29-de-dezembro-de-2026) descreve os testes e os limites desta versão.

## O que você quer fazer agora?

| Tarefa | Guia |
| --- | --- |
| Criar um servidor ou importar um modpack | [Minecraft](docs/minecraft/README.md) · [MRPack e Modrinth](docs/minecraft/modpacks.md) |
| Jogar com amigos e manter o servidor após sair do SSH | [Instâncias locais e systemd](docs/hub-rc6.md) · [Rede privada](docs/Tailscale.md) |
| Administrar um mundo Terraria | [Terraria e tModLoader](docs/hub-rc6-p1.md) |
| Localizar uma opção ou um comando | [Teclas do painel](docs/hub-rc7.md) · [CLI da RC7](docs/hub-cli.md) |
| Proteger o progresso antes de atualizar | [Backup e recuperação](docs/restore.md) · [Atualizações](docs/updates.md) |
| Investigar falhas ou falta de memória | [Diagnóstico](docs/tutorial.md#quando-algo-falhar) · [RAM, CPU e disco](docs/hardware-tuning.md) |

**Onde está o mundo ativo?** Ao fechar o painel de jogo local, o Hub encerra as JVMs da sessão. Um serviço systemd opera outra cópia do mundo. O backup do catálogo local só protege a cópia local.

[Documentação completa](docs/README.md) · [Arquitetura](docs/architecture.md) · [Como contribuir](CONTRIBUTING.md) · [Próximas etapas](ROADMAP.md) · [Histórico](CHANGELOG.md)
