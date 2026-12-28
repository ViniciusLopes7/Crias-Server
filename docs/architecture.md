# Como o Hub organiza os servidores

O instalador entrega dois executáveis. `crias-hubctl` administra a instalação, a integração do terminal e operações do host. `crias-tui-next` mantém o painel de instâncias e a telemetria. O comando `hub` da RC5 é um atalho para o controlador instalado.

## Três formas de operar

| Entrada | Destino | Ciclo de vida |
| --- | --- | --- |
| `hub install` e `hub play` | Catálogo Minecraft da conta | A sessão supervisiona os processos locais. |
| `hub ctl setup` | Pasta independente informada com `-output` | Não cria entrada no catálogo. `hub terraria` usa esse fluxo na pasta Terraria da raiz. |
| `hub services` | Unidades do systemd | O sistema opera a cópia implantada. Preparar arquivos de uma unidade não transfere mundos. |

## Mapa da instalação

A raiz padrão é `~/.local/share/crias-hub`. A opção `-root` muda a raiz pessoal.

| Caminho | Conteúdo |
| --- | --- |
| `native/bin/` | Par de executáveis ativo. |
| `.crias-native/` | Imagens instaladas. O link `native` seleciona uma imagem. |
| `instances/registry.json` | Cadastro dos IDs e referências às gerações e aos backups. |
| `terraria/` | Instalação gerida pela opção Terraria. |
| `~/.local/bin/hub` | Atalho do usuário. Pode apontar para uma raiz personalizada. |
| `/usr/local/bin/crias-hubctl` | Controlador administrativo opcional, atualizado separadamente. |
| `/srv/crias/minecraft/ID` | Arquivos da cópia implantada para o serviço. |

A sessão mantém o catálogo bloqueado para coordenar alterações. O autocompletar lê os IDs do registro publicado. Uma atualização de modpack prepara e testa uma geração antes de trocar a referência ativa. A atualização do próprio Hub troca a imagem de executáveis. [Veja como reverter cada operação](updates.md).

## Onde alterar o código

| Área | Ponto de entrada |
| --- | --- |
| Ações, ajuda e menus | [Controlador](../crias-hub/cmd/crias-hubctl/cli.go) e [instalador](../crias-hub/cmd/crias-hubctl/quick.go) |
| Sessão e atalhos | [Painel](../crias-hub/cmd/crias-tui-next/live.go) e [comandos](../crias-hub/cmd/crias-tui-next/manage.go) |
| Catálogo, cópias e cotas | [Instâncias](../crias-hub/internal/instances) |
| Instalação dos jogos | [Provisionamento](../crias-hub/internal/provision) e [administração](../crias-hub/internal/gameadmin) |
| Serviços | [D-Bus](../crias-hub/internal/systembus) |
| Discord opcional | [Bot Python](../discord-bot/README.md), [protocolo gRPC](../discord-agent/proto/crias.proto) e [agente Go](../discord-agent/README.md) |
