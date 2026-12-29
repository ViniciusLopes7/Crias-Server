# RC7-dev · Primeiros passos com o Amethyst Grafite

A versão em desenvolvimento está em `feat/instances-lab`. Para testar, use uma compilação dessa branch em ambiente de testes. A [pré-release RC6](../README.md#instalar-a-rc6-por-download) continua disponível para instalação.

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
| Sistema → 7 | Abre o Monitor do computador. |
| Ctrl+F | Inicia uma busca sem acionar atalhos. Digite, por exemplo, `rede` e clique no resultado ou pressione Enter. |
| Sistema → 4 | Abre o gerenciamento de recursos existente. |
| F5 | Atualiza os dados da tela inicial. |
| F2 | Abre a lista de todas as áreas. |

A seleção vale para a sessão. Ao abrir o Hub, confira a primeira instância do catálogo, que pode estar desligada. RAM planejada e heap são valores de configuração. O consumo residente de um processo é uma medição diferente.

Nos seletores, **? Detalhes** abre o texto da opção em um painel de leitura. Use a roda ou as setas para ler e **Esc** para voltar. Nos painéis Amethyst, **◆** identifica a opção ativa ou principal, **›** indica o foco e **!** chama atenção para avisos. Esses sinais continuam visíveis sem cores.

## Consultar o computador

Na tela inicial, clique em **Sistema → Monitor**. No painel de Minecraft, **F6** abre um resumo do computador sem sair da instância. A reserva aparece como manual quando você definiu um valor personalizado.

| No Monitor | Como usar |
| --- | --- |
| Visão geral | Consulte CPU, memória, armazenamento e sensores. **H** alterna o histórico entre 1, 5, 15 e 60 minutos. |
| Servidores | Confira as unidades padrão de Minecraft e Terraria do systemd. As instâncias locais ficam em **Servidores → Abrir painel** na tela inicial. |
| Hardware | Clique em **Detalhes** e use a roda ou os botões de página. **Esc** retorna ao resumo. |
| Backups | Consulte o espaço de `/` e as instruções para encontrar as agendas. Essa tela não verifica cópias nem mede outros volumes. |
| Sistema | Consulte os estados dos serviços monitorados. |
| Configurações | **P** alterna entre coleta balanceada, econômica e detalhada. A escolha vale para a sessão e não altera o perfil de energia do computador. |

Clique em uma aba, use a roda ou pressione **1–6**. **/** busca uma área, **?** abre a ajuda e **Q** sai do Monitor. Em modo clássico, ASCII ou de 16 cores, o Monitor mantém a apresentação anterior com navegação pelo teclado.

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
| **? · Ajuda** | Consulte os atalhos por tarefa. Use **F6** no painel para ver os recursos do computador ou **G** para consultar o histórico. |
| **F8 · Mensagem** | Quando faltar espaço, clique em **F8 Ver tudo**. Use a roda, as setas ou **PgUp/PgDown** para ler. **Home/End** vão ao início ou ao fim. **Esc** volta ao painel. |
| **E · Perfil** | Clique no campo, use **Limpar campo** e digite o novo valor. O Hub verifica alterações de RAM e CPU contra o orçamento da sessão e confere a capacidade do host ao salvar. |
| **J · Jogo** | Ajuste jogadores e distâncias ou clique na dificuldade. Confira os valores anteriores e novos. O Hub cria um backup antes de gravar o arquivo `server.properties`. |
| **A · Agenda** | Escolha 30 minutos, 2 horas ou desative. Para outro intervalo, limpe o campo e digite um valor entre `1m` e `168h`. A agenda vale para a JVM local iniciada pelo Hub. |
| **L · Logs** | Use a roda para consultar linhas anteriores e **End Seguir** para acompanhar as novas. **F8** abre o trecho capturado com quebra de linhas. Também funciona no diário do serviço. |
| **C · Console** | Com o jogo em execução, digite o comando sem barra, revise o texto e confirme com **Enter**. |
| **R · Restaurar** | Navegue pelas cópias, confira o mundo e o identificador do backup, depois revise. O Hub exige **Enter** para publicar a nova geração. |
| **P · Retenção** | Ajuste quantas cópias manter ou use **F4** para comparar gerações com backups verificados. Percorra a lista com a roda ou os botões. A exclusão continua exigindo a digitação de `EXCLUIR` e **Enter**. |

Pare as JVMs locais antes de alterar perfil, propriedades, retenção ou restaurar uma cópia. Nos formulários, a roda muda o campo selecionado. O botão direito equivale a **Esc**. Em revisões de console e restauração, o primeiro **Esc** cancela a confirmação e o segundo fecha o painel.

## Instalar ou atualizar um modpack

No painel do Minecraft, **Tab → Ações** abre a busca. Digite parte do nome da ação, clique no resultado ou pressione **Enter**. Para criar, atualizar ou reverter uma instância, pare primeiro as JVMs locais.

### Criar uma instância

1. Escolha **Instalar instância** ou pressione **I**. Digite um ID como `survival-2`.
2. Para usar um pacote, selecione **MRPack / Modrinth**. Digite ou cole o caminho de um arquivo `.mrpack` ou uma referência como `modrinth:slug@versão`. **F4** alterna os mods opcionais do servidor. Para um servidor limpo, selecione Vanilla, Fabric, Quilt, Forge ou NeoForge e informe a versão do Minecraft.
3. Em **F3 Avançado**, escolha porta ou heap e use os botões de ajuste. **Enter** volta à origem. **Esc** cancela o assistente inteiro.
4. Clique em **Revisar**. Confira o pacote, a versão do Minecraft, o Java, os limites e as somas de verificação. Se houver sugestão de Java, **J** alterna a seleção. Quando disponível, **F5** propõe recursos para um pacote grande.
5. Leia a [EULA do Minecraft](https://aka.ms/MinecraftEULA). Se concordar, pressione **E** e depois **Enter** para confirmar. Alterar a escolha do Java ou aplicar a sugestão de recursos exige novo aceite.

O Hub separa o texto do pacote da versão do servidor limpo enquanto você troca a origem. **Ctrl+U** limpa o campo. Terminais com suporte à colagem delimitada aceitam uma linha por vez.

### Conferir uma atualização

- **H · Versões** mostra o pacote, a geração ativa e quantos backups existem. Quando há gerações anteriores, **H · Histórico** lista os identificadores, começando pelo mais recente.
- **U · Atualizar** abre a origem do novo pacote. Depois da verificação, escolha **D · Mudanças** para consultar adições, remoções, configurações locais, avisos e espaço estimado. Use a roda ou **PgUp/PgDown**. **Esc** retorna à revisão. A lista de mudanças não aplica a atualização.
- **V · Reverter** só aparece em Versões quando há um backup de retorno. Confira os identificadores antes de confirmar. **A reversão também restaura o mundo anterior à atualização.** Se quiser preservar o progresso mais recente, crie outro backup antes.
- **F · Diagnóstico local** verifica Java, inicialização, EULA, propriedades, portas, disco, RAM e CPU. Role a lista para ler os problemas completos. As verificações de serviços ficam em outra ação.

## Administrar o Terraria

Abra **Servidores → Novo / outro jogo → Terraria**. Se ainda não há um Minecraft no catálogo, use a opção **3** na tela inicial. Escolha a distribuição oficial, o tModLoader ou uma instalação em outra pasta.

O painel lê porta TCP, limite de jogadores e nome do mundo da configuração local. Se não conseguir ler esses dados, mostra a pasta da instalação. Use as setas para percorrer as colunas ou **Tab** para avançar uma opção. A tecla **?** mostra detalhes da seleção.

- **Servidor e arquivos** reúne saúde da porta, arquivos, hardware, configuração, backup e desfazer.
- **Partida e mods** abre o controle do servidor e o gerenciamento de mods do tModLoader.
- **Cópias e mundo** reúne a agenda de backup, a restauração em outra pasta, o console recente e as opções de mundo e senha.

Durante uma partida local, clique para selecionar e pressione **Enter** para executar. **Esc** abre a revisão de saída. Pressione **Esc** novamente para manter a partida ou **Enter** para pedir ao Terraria que salve e encerre. Reiniciar também exige revisão e nova autorização de partida. Se o processo encerrar sozinho enquanto o menu estiver aberto, o Hub volta ao fluxo do painel.

## Instalar e automatizar

Na **Primeira instalação**, selecione o jogo. No Arch, o diagnóstico da etapa 2 permite consultar a auditoria. A limpeza e os ajustes são opcionais. Na etapa 5, abra **Ver relatório da instalação** para conferir destino, origem sugerida, reserva de RAM e etapas concluídas. Se houver dependências pendentes ou ajustes que ficaram na prévia, o assistente destaca o relatório. Leia as observações, pressione **Esc** e escolha se deseja abrir a configuração do jogo ou sair. Sair preserva as ações já concluídas. Os comandos administrativos continuam exigindo confirmação explícita no terminal.

### Serviço do Minecraft

- Em **Minecraft → S Serviços**, selecione a unidade. Consulte perfil, logs recentes, alertas, registros do boot e agendas. O Hub mostra controles de partida e parada conforme o estado retornado pelo systemd. Confira o nome e pressione **Enter** para confirmar. Sair desse painel mantém os serviços em execução.
- Para configurar automação, abra **Rede e serviços → Gerenciar serviço instalado** e selecione o perfil publicado. A linha de estado separa a execução atual, o boot e a recuperação.
- **Ativar no boot** confere o orçamento e as portas dos perfis habilitados. O Hub consulta a unidade novamente após habilitar ou desabilitar o boot. Uma habilitação temporária não conta como persistente. A mudança de boot não inicia nem encerra a partida atual.
- **Recuperar após falha** ativa novas tentativas após 15 segundos, com limite de três partidas em cinco minutos. Consulte os logs e corrija a causa antes de usar **Limpar falha**.

Ao ativar a agenda pelo systemd, o Hub confere se o timer está ativo e habilitado de forma permanente antes de solicitar a primeira cópia. Ao desativar, confere se ele está inativo e desabilitado. Se os estados divergirem, consulte o nome da unidade e os estados esperados e encontrados na mensagem. A alteração pode ter sido aplicada parcialmente.

A agenda de backup do Terraria usa o systemd do usuário. Sem sessão aberta, ela depende de o gerenciador do usuário continuar ativo. O estado de um timer por si só não comprova a integridade das cópias.

## Compatibilidade e limites

- Em terminais pequenos, amplie a janela ou use F2 na tela inicial. Ações ocultas ficam bloqueadas ao reduzir o painel.
- Use `HUB_UI=classic hub` para entrar pelo menu anterior, `HUB_MOUSE=0 hub` para dispensar o mouse ou `NO_COLOR=1 hub` para desligar as cores.
- O mouse depende do terminal. A entrada de texto e as confirmações sensíveis continuam no teclado. Abaixo de 64×17, os seletores usam a lista compacta a partir de 30×8.
- A lista de processos usa uma amostra fixa, ordenada por memória residente. Filtre pelo nome ou parte do PID. Use **F5** para atualizar e **Ctrl+U** para limpar o filtro. Não exibe argumentos nem variáveis de ambiente.

## Repetir o teste de terminal

Na raiz do repositório, com pelo menos 3200 MiB de RAM detectável, Bash, jq, Python 3, pexpect e o instalador acompanhado do pacote nativo da mesma compilação, execute como usuário comum.

```sh
python3 tests/hub-rc7-pty.py /caminho/para/crias-install
python3 tests/hub-terraria-pty.py /caminho/para/crias-install
```

O primeiro teste usa um HOME temporário, cria duas instâncias de exemplo, testa a busca, o Monitor, o perfil de coleta e a leitura de logs com mouse e teclado, edita a segunda instância, verifica o cancelamento e o conflito de edição, salva e remove a reserva personalizada, confere versões e diagnóstico, cancela os assistentes de instalação e atualização, cancela a partida e o backup, redimensiona o terminal de 64×17 para 38×10 e 80×24 e verifica o modo clássico e os dados de teste.

O segundo teste usa um processo simulado que registra os comandos recebidos. Verifica se cancelar a saída mantém a sessão, se o jogo recebe o pedido de salvamento e se a parada só ocorre após confirmação.

A matriz de testes da interface cobre 64×17, 65×18, 79×20, 80×24, 100×30, 112×32 e 160×40, com e sem cores. Ela verifica largura em células, altura, controles, extremidades das áreas de clique e espaços entre botões. Para repetir a matriz, execute `go test ./cmd/crias-tui-next -run TestAmethystVisualMatrix` em `crias-hub/`.

Também foi testada localmente a atualização de uma compilação da RC6 para RC7-dev com dados de exemplo. Ainda falta validar a operação com jogo em execução, o Arch com systemd e a homologação em QEMU.
