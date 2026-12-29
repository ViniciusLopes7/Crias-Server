# RC7-dev · Primeiros passos com o Amethyst Grafite

A prova de conceito está em `feat/instances-lab`. Para testar, use uma compilação dessa branch em ambiente de testes. A [pré-release RC6](../README.md#instalar-a-rc6-por-download) continua disponível para instalação.

## Abrir e navegar

Execute `hub` em um terminal interativo de pelo menos 64 colunas e 17 linhas. Clique nas opções ou use o teclado. O rodapé mostra os atalhos disponíveis em cada tela.

| Na tela inicial | O que acontece |
| --- | --- |
| Servidores → S | Escolhe uma instância local de Minecraft sem ligar o servidor. Confira o nome antes de abrir o painel. |
| Servidores → R | Ajusta a RAM planejada e o heap do Java da instância selecionada. |
| Abrir painel | Mostra as ações da instância escolhida. A partida e o backup pedem confirmação pelo teclado. |
| Novo / outro jogo | Abre a criação de Minecraft, Terraria ou a instalação guiada. |
| F6 | Alterna entre Servidores e Sistema. |
| Sistema → R | Ajusta a reserva para o sistema e mostra o orçamento restante. |
| Sistema → P | Lista os processos visíveis por memória residente. Digite o nome ou PID para filtrar. |
| Sistema → 4 | Abre o gerenciamento de recursos existente. |
| F5 | Atualiza os dados da tela inicial. |
| F2 | Abre o menu clássico para acessar os demais fluxos. |

A seleção vale para a sessão. Ao abrir o Hub, confira a primeira instância do catálogo, que pode estar desligada. RAM planejada e heap são valores de configuração. O consumo residente de um processo é uma medição diferente.

## Ajustar a memória

1. Em **Servidores**, escolha a instância com **S**. Confira o nome e abra **Editar RAM**.
2. Digite o valor em MiB. O primeiro número substitui o campo selecionado. Clique no outro campo ou pressione **Tab**. As setas verticais e os botões de ajuste mudam 128 MiB por vez.
3. Deixe pelo menos 512 MiB fora do heap para o restante da JVM. Por exemplo, para 4096 MiB de RAM planejada, use no máximo 3584 MiB de heap.
4. Selecione **Revisar** e confira o total para todos os perfis. Pressione **Enter** para salvar. **Esc** volta à edição e outro **Esc** cancela.

O perfil entra em vigor na próxima partida local. O editor não reinicia jogos nem altera serviços já publicados. Se o catálogo mudar durante a revisão, abra o editor novamente.

Em **Sistema → Reserva de RAM**, digite **0** para restaurar o cálculo automático. A reserva personalizada precisa respeitar o mínimo automático, deixar ao menos 1024 MiB para jogos e permitir que cada perfil caiba individualmente. O Hub guarda a preferência em `~/.config/crias-hub/reserve-mib`. Ela vale para os processos do Hub desse usuário e não bloqueia RAM no Linux.

O aviso de excesso conjunto permite manter perfis que serão usados alternadamente. Na partida local, o Hub verifica as instâncias ativas, a RAM disponível naquele momento, a margem de partida e o limite de CPU. Na soma dos perfis, 100% corresponde a um núcleo.

Enquanto **Sistema** está aberto, a tela atualiza a RAM, a utilização geral de CPU e o espaço livre no volume do Hub a cada dois segundos. A CPU precisa de duas amostras. Use **P** para investigar processos individuais.

## Administrar o Minecraft

Escolha uma instância em **Servidores** e clique em **Abrir painel**. Confira o ID exibido no topo antes de mudar algo. Para localizar as demais operações, pressione **Tab** e digite parte do nome.

| Painel | Como usar |
| --- | --- |
| **E · Perfil** | Clique no campo, use **Limpar campo** e digite o novo valor. O Hub verifica alterações de RAM e CPU contra o orçamento da sessão e confere a capacidade do host ao salvar. |
| **J · Jogo** | Ajuste jogadores e distâncias ou clique na dificuldade. Confira os valores anteriores e novos. O Hub cria um backup antes de gravar o arquivo `server.properties`. |
| **A · Agenda** | Escolha 30 minutos, 2 horas ou desative. Para outro intervalo, limpe o campo e digite um valor entre `1m` e `168h`. A agenda vale para a JVM local iniciada pelo Hub. |
| **L · Logs** | Use a roda para consultar linhas anteriores e **End Seguir** para acompanhar as novas. |
| **C · Console** | Com o jogo em execução, digite o comando sem barra, revise o texto e confirme com **Enter**. |
| **R · Restaurar** | Navegue pelas cópias, confira o mundo e o identificador do backup, depois revise. O Hub exige **Enter** para publicar a nova geração. |
| **P · Retenção** | Ajuste quantas cópias manter. A exclusão continua exigindo a digitação de `EXCLUIR` e **Enter**. |

Pare as JVMs locais antes de alterar perfil, propriedades, retenção ou restaurar uma cópia. Nos formulários, a roda muda o campo selecionado. O botão direito equivale a **Esc**. Em revisões de console e restauração, o primeiro **Esc** cancela a confirmação e o segundo fecha o painel.

## Compatibilidade e limites

- Em terminais pequenos, amplie a janela ou use F2 na tela inicial. Ações ocultas ficam bloqueadas ao reduzir o painel.
- Use `HUB_UI=classic hub` para entrar pelo menu anterior, `HUB_MOUSE=0 hub` para dispensar o mouse ou `NO_COLOR=1 hub` para desligar as cores.
- O mouse depende do terminal. Alguns assistentes, confirmações e o controle de sessão do Terraria ainda usam o teclado.
- A lista de processos usa uma amostra fixa, ordenada por memória residente. Filtre pelo nome ou parte do PID. Use **F5** para atualizar e **Ctrl+U** para limpar o filtro. Não exibe argumentos nem variáveis de ambiente.

## Repetir o teste de terminal

Na raiz do repositório, com pelo menos 3200 MiB de RAM detectável, Bash, jq, Python 3, pexpect e o instalador acompanhado do pacote nativo da mesma compilação, execute como usuário comum.

```sh
python3 tests/hub-rc7-pty.py /caminho/para/crias-install
```

O teste usa um HOME temporário, cria duas instâncias de exemplo, envia eventos de mouse e teclado, edita a segunda instância, verifica o cancelamento e o conflito de edição, salva e remove a reserva personalizada, cancela a partida e o backup, redimensiona o terminal de 64×17 para 38×10 e 80×24 e verifica o modo clássico e os dados de teste.

Na primeira rodada local também foi testada a atualização de uma compilação da RC6 para RC7-dev com dados de exemplo. Ainda falta validar a operação com jogo em execução, o Arch com systemd e a homologação em QEMU.
