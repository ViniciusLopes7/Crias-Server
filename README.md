<p align="center">
  <a href="https://viniciuslopes7.github.io/Crias-Server/hub/#painel"><img src="assets/images/branding/crias-hub-banner.png" width="100%" alt="Crias Hub — Minecraft e Terraria no Arch Linux"></a>
</p>

<p align="center">
  <a href="https://github.com/ViniciusLopes7/Crias-Server/releases/latest"><img src="https://img.shields.io/github/v/release/ViniciusLopes7/Crias-Server?label=est%C3%A1vel&color=78dab4&style=flat&labelColor=302b43" alt="Última versão estável"></a>
  <a href="https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc7"><img src="https://img.shields.io/badge/pr%C3%A9--release-RC7-bc9aff?logo=go&logoColor=white&style=flat&labelColor=302b43" alt="Pré-release RC7 em Go"></a>
  <a href="https://github.com/ViniciusLopes7/Crias-Server/actions/workflows/ci.yml?query=branch%3Amain"><img src="https://img.shields.io/github/actions/workflow/status/ViniciusLopes7/Crias-Server/ci.yml?branch=main&label=CI%20main&logo=githubactions&logoColor=white&style=flat&labelColor=302b43" alt="CI da branch main"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/ViniciusLopes7/Crias-Server?label=licen%C3%A7a&color=94bbf7&style=flat&labelColor=302b43" alt="Licença MIT"></a>
  <a href="https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52638957479"><img src="https://img.shields.io/badge/QEMU-Arch%20Linux-c7b1ff?logo=archlinux&logoColor=white&style=flat&labelColor=302b43" alt="Homologação da RC7 no Arch Linux em QEMU"></a>
</p>

<p align="center">
  <a href="https://viniciuslopes7.github.io/Crias-Server/hub/">Site do projeto</a> · <a href="https://viniciuslopes7.github.io/Crias-Server/hub/#painel">Experimentar a RC7</a> · <a href="docs/README.md">Documentação</a> · <a href="https://github.com/ViniciusLopes7/Crias-Server/releases">Versões</a>
</p>

# Crias Hub · RC7

O **Amethyst Grafite** é o painel do Crias Hub para Minecraft e Terraria no Arch Linux x86-64. Digite `hub` no terminal local ou por SSH para escolher uma instância, ajustar a memória ou consultar backups. Use o mouse ou o teclado.

**Esta é uma pré-release em Go.** Se você usa `sudo crias-tui`, consulte o [guia da versão estável em Bash](https://github.com/ViniciusLopes7/Crias-Server/tree/main#depois-da-instalação) ou veja [como migrar](docs/hub-rc6.md). Os jogos e seus ambientes de execução são instalados separadamente.

## Experimente antes de instalar

[Abra a demonstração do Amethyst](https://viniciuslopes7.github.io/Crias-Server/hub/#painel) e clique dentro do terminal. Pressione **R** para editar a RAM de uma instância, **Esc** para voltar e **F6** para consultar o sistema. A demonstração usa dados de exemplo e não altera seu servidor.

## Instalar a RC7 por download

Use uma conta comum no Arch Linux x86-64, **sem sudo**. Antes de atualizar, feche os jogos locais e guarde uma cópia externa dos dados.

1. No [site do Crias Hub](https://viniciuslopes7.github.io/Crias-Server/hub/#instalar), clique em **Baixar hub.sh**.
2. Abra o terminal na pasta onde salvou o arquivo e execute

```bash
bash hub.sh
```

3. Se faltarem pacotes, confira a lista. Digite **`instalar`** para autorizar o pacman ou pressione **Enter** para cancelar. Só essa etapa exige privilégios de administrador. O pacman pode pedir uma segunda confirmação.
4. Na primeira instalação, siga o assistente do [Amethyst Grafite](docs/hub-rc7.md). Depois, abra um novo terminal e digite **`hub`**.

<details>
<summary>Estou no terminal ou por SSH, sem navegador</summary>

No Bash do servidor, cole a linha inteira, incluindo os parênteses.

```bash
(s=$(curl -qfsS https://viniciuslopes7.github.io/Crias-Server/)&&[[ $s = *FIM_RC7 ]]&&bash<<<$s)
```

Se tiver wget em vez de curl, use a alternativa abaixo. O script poderá instalar o curl com sua autorização.

```bash
(s=$(wget -nv -t1 -O- https://viniciuslopes7.github.io/Crias-Server/)&&[[ $s = *FIM_RC7 ]]&&bash<<<$s)
```

Os dois comandos aguardam a transferência completa e exigem a marca final `FIM_RC7` antes de executar o [script](https://github.com/ViniciusLopes7/Crias-Server/blob/gh-pages/index.html). [Veja como identificar o erro](docs/tutorial.md#se-o-primeiro-download-falhar).

Sem curl ou wget, transfira o arquivo `hub.sh` para o servidor e execute-o na pasta de destino com Bash. Consulte o [guia do Arch Minimal](docs/tutorial.md).

</details>

O [hub.sh](https://github.com/ViniciusLopes7/Crias-Server/blob/gh-pages/hub/hub.sh) e a instalação pelo terminal conferem o SHA-256 do binário da [RC7](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc7) antes de executá-lo. O destino padrão é `~/.local/share/crias-hub`.

Na RC6 padrão, digite `atualizar` para confirmar a atualização. Se a RC7 já estiver instalada, o script verifica os arquivos e tenta concluir o registro do comando, sem baixar o binário novamente. Se o atalho estiver ausente, confirme com `registrar`. Para outra pasta, use o [roteiro de atualização](docs/updates.md). Para migrar do Bash, consulte [Rede e serviços](docs/hub-rc6.md).

<details>
<summary>Prefiro baixar e conferir o instalador manualmente</summary>

O download manual exige curl, mktemp, sha256sum e chmod já instalados. Em uma instalação nova, use uma conta comum e execute o bloco abaixo.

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

Use um terminal de pelo menos 64 colunas e 17 linhas. No Amethyst, **F2** abre a lista de áreas. Para acessar as ferramentas, digite **9** e pressione **Enter**. [Acompanhe a primeira instalação](docs/tutorial.md).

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
