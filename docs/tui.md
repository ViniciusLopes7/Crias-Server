# Operar pelo Amethyst Grafite da RC7

**Pré-release RC7** · Veja [como buscar ações no painel](hub-rc7.md) e os [menus de jogos e manutenção](hub-rc6-p1.md).


Digite `hub` e use **F2** para ver o menu numerado. Nas listas, mova a seleção com as setas ou Tab, pressione Enter para abrir e Esc para voltar. Use **?** ou **F1** para consultar a opção destacada. Em campos de caminho, digite o caminho sem aspas. No shell, use aspas quando houver espaços.

| Menu principal | Ação equivalente |
| --- | --- |
| 0 · Primeira instalação | `hub setup` |
| 1 · Criar Minecraft | `hub install` |
| 2 · Instâncias locais | `hub play` |
| 3 · Terraria | `hub terraria` |
| 4, 5 e 6 · Host, limpeza e auditoria | `hub hardware`, `hub clean` e `hub doctor` |
| 7 · Telemetria | `hub monitor` |
| 8 · Serviços | `hub services` |
| 9 · Ferramentas | Selecione uma categoria ou digite a ação sem `hub`. |

## Onde o painel termina

A opção **9** reúne as 46 ações da CLI curta. Você pode escolher ações, IDs e backups em listas. Para caminhos, versões, hashes e confirmações, o Hub pode pedir que você digite o valor. O assistente de serviços prepara arquivos para revisão. A implantação inicial no Arch, a habilitação no boot, o acesso externo ao Minecraft e a ativação dos timers ainda exigem ações fora do painel. O fluxo de Terraria imprime o comando de partida ao concluir a instalação.

## Dentro de Instâncias locais

| Quero… | Tecla |
| --- | --- |
| Selecionar, revisar início ou parada | ↑, ↓ e Enter |
| Alternar entre exclusivo e simultâneo | **m** |
| Instalar, ver versões, atualizar ou reverter | **i**, **h**, **u**, **v** |
| Abrir console, logs ou telemetria | **c**, **l**, **t** |
| Criar backup, restaurar ou agendar | **b**, **r**, **a** |
| Ver disco, retenção ou histórico | **d**, **p**, **g** |
| Editar perfil, recursos ou jogo | **e**, **o**, **j** |
| Preparar definições, sincronizar ou consultar serviços | **n**, **y**, **s** |
| Ver host, diagnóstico ou teste | **F6**, **w**, **f** |

A tecla depende da tela. Por exemplo, **d** mostra o disco na lista e as diferenças na revisão da atualização. Use **?** fora de formulários. **q** encerra a sessão e os jogos locais após a confirmação solicitada.

Reserve 64 colunas por 17 linhas para o painel local e 30 por 8 para o seletor. Em um terminal simples, `TERM=dumb hub` abre os menus em texto. Os painéis interativos ainda exigem um terminal compatível. Veja a [referência de comandos](hub-cli.md).
