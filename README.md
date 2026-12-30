# Crias-Server

O **Crias Hub** é um painel de terminal para administrar Minecraft e Terraria em Arch Linux x86-64. Você pode usar o painel no próprio servidor ou por SSH. O Hub inclui um controlador e uma interface em Go. Os jogos e seus runtimes são instalados separadamente.

## Instalar a RC7 por download

No Arch Linux x86-64, com Bash, curl e sha256sum, execute como usuário comum, **sem sudo**. Se já usa o Hub, feche os jogos locais e guarde uma cópia externa dos dados antes de atualizar.

```sh
curl -fsSL https://viniciuslopes7.github.io/Crias-Server | bash
```

O comando executa o [script do projeto](https://github.com/ViniciusLopes7/Crias-Server/blob/gh-pages/index.html), baixa a [pré-release RC7](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc7) e compara o SHA-256 do instalador com o valor fixado no script. Na primeira instalação, abre o assistente do [Amethyst Grafite](docs/hub-rc7.md). Depois, abra um novo terminal e digite **`hub`**.

O destino padrão é `~/.local/share/crias-hub`. Quem já usa a RC6 nesse destino pode confirmar a atualização digitando `atualizar`. Se a mesma RC7 já estiver instalada, o comando preserva a instalação. Para outra pasta, use o [roteiro de atualização](docs/updates.md). Para migrar do Bash, consulte [Rede e serviços](docs/hub-rc6.md).

<details>
<summary>Prefiro baixar e conferir o instalador manualmente</summary>

Em uma instalação nova, use uma conta comum e execute o bloco abaixo.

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

</details>

No Amethyst, use **F2** para ver a lista de áreas ou **9** para abrir as ferramentas. [Acompanhe a primeira instalação](docs/tutorial.md).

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
