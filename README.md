<p align="center">
  <a href="#instalação-rápida"><img src="assets/images/branding/crias-server-banner.png" width="100%" alt="Crias-Server — Minecraft e Terraria no Arch Linux"></a>
</p>

<p align="center">
  <a href="https://github.com/ViniciusLopes7/Crias-Server/releases/latest"><img src="https://img.shields.io/github/v/release/ViniciusLopes7/Crias-Server?label=est%C3%A1vel&color=78dab4&style=flat&labelColor=302b43" alt="Última versão estável"></a>
  <a href="https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc7"><img src="https://img.shields.io/badge/pr%C3%A9--release-RC7-bc9aff?logo=go&logoColor=white&style=flat&labelColor=302b43" alt="Pré-release RC7 em Go"></a>
  <a href="https://github.com/ViniciusLopes7/Crias-Server/actions/workflows/ci.yml?query=branch%3Amain"><img src="https://img.shields.io/github/actions/workflow/status/ViniciusLopes7/Crias-Server/ci.yml?branch=main&label=CI%20main&logo=githubactions&logoColor=white&style=flat&labelColor=302b43" alt="CI da branch main"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/ViniciusLopes7/Crias-Server?label=licen%C3%A7a&color=94bbf7&style=flat&labelColor=302b43" alt="Licença MIT"></a>
</p>

<p align="center">
  <a href="https://viniciuslopes7.github.io/Crias-Server/hub/">Site do projeto</a> · <a href="https://viniciuslopes7.github.io/Crias-Server/hub/#painel">Experimentar a RC7</a> · <a href="docs/README.md">Documentação</a> · <a href="https://github.com/ViniciusLopes7/Crias-Server/releases">Versões</a>
</p>

# Crias-Server

Esta página ensina a instalar e usar a **versão estável em Bash**. Com o painel `sudo crias-tui`, você administra servidores de Minecraft e Terraria no Arch Linux, configura backups e acompanha os serviços do sistema. O acesso remoto por Tailscale e o controle por Discord são opcionais.

> **Quer conhecer o novo Hub em Go?** A [RC7](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc7) traz o painel Amethyst Grafite com mouse e teclado. [Experimente no navegador](https://viniciuslopes7.github.io/Crias-Server/hub/#painel) ou [siga o guia de instalação da RC7](https://github.com/ViniciusLopes7/Crias-Server/tree/feat/instances-lab#instalar-a-rc7-por-download). O instalador e os comandos são diferentes dos usados na versão estável.

## Instalação rápida

Você precisa do [Arch Linux](https://archlinux.org/download/) instalado, acesso a `sudo`, conexão com a internet e `curl`. Execute o comando abaixo no terminal para instalar a versão estável.

```bash
curl -fsSL https://raw.githubusercontent.com/ViniciusLopes7/Crias-Server/main/crias-bootstrap.sh | sudo bash
```

O bootstrap baixa a **última versão estável**, verifica o checksum SHA-256 do pacote e abre o instalador. Siga os menus para escolher o jogo, a versão, os mods e as opções do sistema.

> **Atenção:** a `main` pode conter correções mais recentes que a última release. Consulte [Releases](https://github.com/ViniciusLopes7/Crias-Server/releases) antes de atualizar um servidor existente. Faça backup dos mundos e configurações antes de reinstalar ou trocar modpacks.

Se você preferir inspecionar o instalador antes da execução, consulte o [código do bootstrap](crias-bootstrap.sh) e siga o [guia completo de instalação](docs/tutorial.md).

## Depois da instalação

Use o hub no terminal para acessar as operações habituais:

```bash
sudo crias-tui             # menu de gerenciamento
sudo crias-tui --doctor    # diagnóstico de somente leitura
```

O diagnóstico `--doctor` e a instalação antecipada do hub já estão integrados à versão atual. Ele pode ser utilizado mesmo após uma instalação parcial para conferir serviços, RAM e acesso remoto.

No Hub, **Atualizações** permite verificar releases e atualizar somente as ferramentas do Crias-Server, sem reinstalar os jogos. O Arch Linux tem uma área de manutenção separada e exige o servidor parado. Consulte o [guia de atualizações](docs/updates.md).

Os serviços também podem ser operados diretamente pelo `systemd`:

```bash
sudo systemctl status minecraft   # ou terraria
sudo journalctl -u minecraft -n 80 --no-pager
```

Para comandos de backup, console, reconfiguração e restauração, consulte o [manual de operação](docs/tutorial.md) e os guias específicos de cada jogo.

## O que você pode configurar

| Área | Recursos disponíveis |
|---|---|
| **Minecraft** | Vanilla, Fabric, Quilt, Forge e NeoForge; seleção de versões e modpacks pelo Modrinth |
| **Modpacks próprios** | Importação de arquivos `.mrpack` locais, de pendrive ou por URL HTTPS direta |
| **Terraria** | Servidor vanilla e opção de tModLoader com mods |
| **Administração** | Hub com menus por setas (gum), gerenciador de arquivos, RCON interativo, Voice Chat, logs e ajustes de RAM/CPU |
| **Backup e recuperação** | Backups manuais e agendados por opção; backup com Minecraft ligado exige RCON para consistência; backup remoto desativado por padrão |
| **Atualizações** | Releases do Hub/scripts sem reinstalar jogos; manutenção Arch separada e confirmada; modpacks não são atualizados automaticamente |
| **Acesso remoto** | OpenSSH recomendado e testado antes do jogo; Tailscale opcional para SSH e amigos; agente Discord opcional |

O instalador usa `config.env` para definir os padrões. A maior parte das escolhas também pode ser feita nos menus interativos. Para instalações automatizadas, consulte a [configuração não interativa](docs/tutorial.md).

## Documentação

Escolha um guia conforme a tarefa:

| Preciso de... | Consulte |
|---|---|
| Instalar ou recuperar uma instalação | [Tutorial de operação](docs/tutorial.md) |
| Atualizar as ferramentas do Hub ou pacotes Arch | [Atualizações seguras](docs/updates.md) |
| Usar um `.mrpack` de pendrive ou link | [Modpacks Minecraft](docs/minecraft/modpacks.md) |
| Gerenciar Minecraft ou Terraria | [Minecraft](docs/minecraft/README.md) · [Terraria](docs/terraria/README.md) |
| Entender o hub e seus erros | [Interface TUI](docs/tui.md) |
| Ajustar RAM e investigar encerramento por OOM | [Tuning por hardware](docs/hardware-tuning.md) |
| Configurar VPN, segurança ou restaurar mundos | [Tailscale](docs/Tailscale.md) · [Segurança](docs/security.md) · [Restauração](docs/restore.md) |
| Conectar o bot e o agente Discord | [Agente Go](discord-agent/README.md) · [Bot Python](discord-bot/README.md) |
| Entender os testes e seus limites | [Validação QEMU](docs/testing-qemu.md) |

O [índice da documentação](docs/README.md) reúne todos os guias. Mudanças entre versões estão no [Changelog](CHANGELOG.md), e os recursos planejados no [Roadmap](ROADMAP.md).

## Qualidade e limites

A integração contínua executa testes Bash, Go e Python, valida caminhos de inicialização com Java 21/25 e utiliza uma VM QEMU com Arch Linux e `systemd` reais. A VM também exercita cenários de falha e serviços instalados, mas **não comprova que um modpack grande inicia um mundo jogável ou que clientes conseguem se conectar**. Os testes Minecraft atualmente param na EULA sem aceitá-la.

Para trabalhar no repositório:

```bash
git clone https://github.com/ViniciusLopes7/Crias-Server.git
cd Crias-Server
bash tests/run-all.sh
```

Veja o [guia de validação](docs/testing-qemu.md) antes de considerar uma instalação pronta para jogadores: o teste final com o modpack completo e clientes conectados deve ocorrer em hardware real.

## Qualidade e contribuição

Antes de enviar uma alteração, consulte [Como contribuir](CONTRIBUTING.md), os [critérios de engenharia](docs/engineering-quality.md), a [arquitetura](docs/architecture.md) e a [linha de base](docs/quality-baseline.md). Inclua os testes e a documentação de mudanças críticas no mesmo PR.

### Contribuição e licença

Bugs e sugestões podem ser registrados em [Issues](https://github.com/ViniciusLopes7/Crias-Server/issues). Para detalhes internos, consulte os [diretórios do projeto](docs/README.md) e o histórico das alterações. O projeto é distribuído sob licença [MIT](LICENSE).
