# RC7-dev · Primeiros passos com o Amethyst Grafite

A prova de conceito está em `feat/instances-lab`. Para testar, use uma compilação dessa branch em ambiente de testes. A [pré-release RC6](../README.md#instalar-a-rc6-por-download) continua disponível para instalação.

## Abrir e navegar

Execute `hub` em um terminal interativo de pelo menos 64 colunas e 17 linhas. Clique nas opções ou use o teclado. O rodapé mostra os atalhos disponíveis em cada tela.

| Na tela inicial | O que acontece |
| --- | --- |
| Servidores → S | Escolhe uma instância local de Minecraft sem ligar o servidor. Confira o nome antes de abrir o painel. |
| Abrir painel | Mostra as ações da instância escolhida. A partida e o backup pedem confirmação pelo teclado. |
| Novo / outro jogo | Abre a criação de Minecraft, Terraria ou a instalação guiada. |
| F6 | Alterna entre Servidores e Sistema. |
| Sistema → P | Lista os processos visíveis por memória residente. Digite o nome ou PID para filtrar. |
| Sistema → 4 | Abre o gerenciamento de recursos existente. |
| F5 | Atualiza os dados da tela inicial. |
| F2 | Abre o menu clássico para acessar os demais fluxos. |

A seleção vale para a sessão. Ao abrir o Hub, confira a primeira instância do catálogo, que pode estar desligada. RAM planejada e heap são valores de configuração. O consumo residente de um processo é uma medição diferente.

## Compatibilidade e limites

- Em terminais pequenos, amplie a janela ou use F2 na tela inicial. Ações ocultas ficam bloqueadas ao reduzir o painel.
- Use `HUB_UI=classic hub` para entrar pelo menu anterior, `HUB_MOUSE=0 hub` para dispensar o mouse ou `NO_COLOR=1 hub` para desligar as cores.
- O mouse depende do terminal. Alguns assistentes, confirmações e o controle de sessão do Terraria ainda usam o teclado.
- A lista de processos é uma consulta manual de leitura em Linux. Não exibe argumentos nem variáveis de ambiente.
- A próxima rodada deve permitir editar a RAM por instância e a reserva do sistema no novo painel, validar o orçamento conjunto e explicar quando reiniciar.

## Repetir o teste de terminal

Na raiz do repositório, com Bash, jq, Python 3, pexpect e o instalador acompanhado do pacote nativo da mesma compilação, execute como usuário comum.

```sh
python3 tests/hub-rc7-pty.py /caminho/para/crias-install
```

O teste usa um HOME temporário, cria duas instâncias de exemplo, envia eventos de mouse e teclado, cancela a partida e o backup, redimensiona o terminal de 64×17 para 38×10 e 80×24 e verifica o modo clássico e os dados de teste.

Na primeira rodada local também foi testada a atualização de uma compilação da RC6 para RC7-dev com dados de exemplo. Ainda falta validar a operação com jogo em execução, o Arch com systemd e a homologação em QEMU.
