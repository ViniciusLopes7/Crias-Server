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

## Operações pelo menu na P4.5

Depois de instalar a compilação da RC7-dev, abra `hub` como usuário comum. Clique em **9 Ferramentas** ou use **F2 → Todas as ferramentas**. Os números identificam opções do menu. Para escolher pelo teclado, digite o número e pressione **Enter**.

| Quero… | Caminho |
| --- | --- |
| Ajustar CPU, disco ou memória comprimida | **Sistema → 4 Recursos e desempenho**. Escolha um ajuste ou combine vários na mesma revisão. |
| Desfazer ajustes | No mesmo menu, escolha **Desfazer ajustes desta inicialização**. Para a ZRAM do próximo boot, use **Remover ZRAM criada pelo Hub**. |
| Revisar uma limpeza | **Sistema → 5**. Confira bloqueios e pacotes. A reinstalação em **Recursos e desempenho** recupera pacotes disponíveis no catálogo, sem restaurar arquivos ou estados anteriores dos serviços. |
| Administrar o Minecraft | **Ferramentas → Minecraft e sessão local → Arquivos, voz, Chunky e configurações**. Escolha a instância antes de editar. |
| Editar um mod | **Ferramentas → 10 Operações avançadas → Configurações dos mods**. No painel do jogo, use também **Arquivos → config → Editar configuração de mods**. |
| Usar RCON | Em **Operações avançadas → Controlador**, prepare o RCON local. Depois de reiniciar o jogo, abra **Minecraft e sessão local → Console RCON**. Confira o comando do jogo e digite **enviar**. |
| Acompanhar a geração de chunks | Abra **Chunky** na administração do Minecraft. Informe a porta RCON e escolha uma consulta ou um intervalo. O mod deve estar instalado. |
| Ler o diário ao vivo | **Ferramentas → Serviços systemd → Journal**. Escolha a instância e **follow**. A roda pausa a exibição. **End** retoma e **Esc** encerra a leitura. |
| Recuperar dados | **Backups, versões e recuperação** para a instância. Para um ZIP só do mundo, abra **Restaurar ZIP de mundo** na administração do Minecraft ou **Restaurar ZIP** no Terraria. Use uma pasta nova e confira o conteúdo antes de trocar o mundo. |
| Verificar exportações ou limitar ZIPs | **Operações avançadas → Verificar pasta exportada**, **Recuperar pasta exportada** ou **Retenção de ZIPs no cofre**. |
| Consultar falhas ou retomar um backup | **Operações avançadas → Controlador**. Ali ficam o diagnóstico do provisionamento e a retomada do salvamento após interrupção. |
| Buscar modpacks | **Ferramentas → Modrinth e Terraria** para buscar, consultar versões e baixar. **Selecionar modpack** abre o navegador de arquivos locais. |
| Atualizar o próprio Hub | **Ferramentas → Atualizar pelo GitHub** ou **Hub e terminal** para um pacote local. Confira versão e hash. Reabra `hub` após trocar os binários. |

### Conferir antes de gravar

Nos novos formulários, use **←** e **→** para posicionar o cursor, **Ctrl+U** para limpar e **Esc** para cancelar o campo. Use a roda, **PgUp** e **PgDn** para ler uma revisão longa. Na última página, digite a palavra solicitada e confirme com **Enter**. Nas prévias de retenção, compactação, temporários e perfil de recursos, o Hub encaminha o código da prévia automaticamente. Se o plano mudar, refaça a revisão.

Para editar um mod, pare o jogo, escolha uma linha e altere o texto. **Revisar e salvar** mostra as diferenças. Digite **SALVAR** para guardar a versão anterior em `.crias-config` e gravar a alteração. Para desfazer, abra o mesmo arquivo, escolha **Carregar cópia anterior**, selecione a data e revise novamente antes de salvar. **Esc** na lista de linhas descarta o rascunho.

O editor aceita arquivos de configuração de texto UTF-8 de até 256 KiB, com até 5.000 quebras de linha e 4.096 bytes por campo. Bloqueia links, arquivos ocultos e configurações que têm formulário próprio. Valida a sintaxe de arquivos `.json`. Para os demais formatos, confira a sintaxe e as regras do mod. A verificação da porta ajuda a detectar uma partida ativa, mas não substitui a parada do jogo.

### Rede e Discord

Abra **Ferramentas → 9 Discord e acesso remoto**.

- **Rede, firewall e roteador** consulta as zonas do firewalld. Com o serviço instalado e ativo, você pode permitir um IPv4 privado individual em uma porta TCP ou UDP por uma hora ou revogar a regra. Use a porta do jogo e mantenha o RCON privado. O atalho do roteador abre o endereço HTTPS informado. O login e o encaminhamento de portas dependem do equipamento.
- **Acesso SSH e Tailscale** permite verificar a sintaxe do SSH, abrir o editor do sistema, validar e recarregar o serviço, iniciar o login do Tailscale ou controlar as conexões recebidas. Mantenha acesso local ao alterar o SSH. As permissões da rede Tailscale são administradas na conta.
- **Gerar configuração do agente e bot Discord** cria arquivos privados. Use os IDs do servidor e do cargo administrador. O campo do token é oculto. O agente usa a porta local 8473. Escolha apenas uma integração ativa por vez.
- Em **Instalar e controlar Discord local**, selecione a configuração gerada e a raiz de uma cópia limpa e confiável do Crias-Server com `discord-agent` e `discord-bot`. A preparação executa o código dessa cópia como seu usuário. Requer Linux x86-64, Go 1.26 ou superior, Make, protoc, Python 3.12 com venv, acesso às dependências e systemd do usuário. A ativação é separada e conecta o bot ao Discord. Consulte o estado ou pare e desative pelo mesmo menu.

O Hub abre os editores de SSH e de permissões administrativas do sistema. A criação do aplicativo e o convite do bot dependem da conta Discord. O controle de serviços pelo agente exige autorização específica do administrador para a unidade selecionada. Quem não precisa desse controle pode deixar as permissões como estão. Senhas de sudo, perguntas do pacman e editores externos continuam sob controle do sistema. Em uma máquina sem navegador, use o endereço exibido em outro dispositivo.

## Compatibilidade e limites

- Em terminais pequenos, amplie a janela ou use F2 na tela inicial. Ações ocultas ficam bloqueadas ao reduzir o painel.
- Use `HUB_UI=classic hub` para entrar pelo menu anterior, `HUB_MOUSE=0 hub` para dispensar o mouse ou `NO_COLOR=1 hub` para desligar as cores.
- O mouse depende do terminal. A entrada de texto e as confirmações sensíveis continuam no teclado. Abaixo de 64×17, os seletores usam a lista compacta a partir de 30×8. Os novos campos de texto pedem pelo menos 40×12.
- A lista de processos usa uma amostra fixa, ordenada por memória residente. Filtre pelo nome ou parte do PID. Use **F5** para atualizar e **Ctrl+U** para limpar o filtro. Não exibe argumentos nem variáveis de ambiente.

## Repetir o teste de terminal

Na raiz do repositório, com pelo menos 3200 MiB de RAM detectável, Bash, jq, Python 3, pexpect e o instalador acompanhado do pacote nativo da mesma compilação, execute como usuário comum.

```sh
python3 tests/hub-rc7-pty.py /caminho/para/crias-install
python3 tests/hub-terraria-pty.py /caminho/para/crias-install
```

O primeiro teste usa um HOME temporário, cria duas instâncias de exemplo, testa a abertura das operações avançadas, o cancelamento de uma regra de firewall e da busca no Modrinth, o seletor de CPU, a busca, o Monitor, o perfil de coleta e a leitura de logs com mouse e teclado, edita a segunda instância, verifica o cancelamento e o conflito de edição, salva e remove a reserva personalizada, confere versões e diagnóstico, cancela os assistentes de instalação e atualização, cancela a partida e o backup, redimensiona o terminal de 64×17 para 38×10 e 80×24 e verifica o modo clássico e os dados de teste.

O segundo teste usa um processo simulado que registra os comandos recebidos. Verifica se cancelar a saída mantém a sessão, se o jogo recebe o pedido de salvamento e se a parada só ocorre após confirmação.

A matriz de testes da interface cobre 64×17, 65×18, 79×20, 80×24, 100×30, 112×32 e 160×40, com e sem cores. Ela verifica largura em células, altura, controles, extremidades das áreas de clique e espaços entre botões. Para repetir a matriz, execute `go test ./cmd/crias-tui-next -run TestAmethystVisualMatrix` em `crias-hub/`.

## P5 · Homologação em 29 de dezembro de 2026

A [execução 52638957479](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52638957479) passou no [commit 934a7f1](https://github.com/ViniciusLopes7/Crias-Server/commit/934a7f13dc98ec584670aefb04e3eedaf524cae8). O [job de homologação](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52638957479/job/162895666131) levou cerca de 7 min 15 s. Os registros da VM foram reunidos no artefato temporário `qemu-arch-logs`, com retenção de 14 dias.

| Ambiente | Resultado observado |
| --- | --- |
| Compilação local | O instalador e o ZIP foram montados e verificados. O `go vet` passou. Dos 347 testes principais com detector de corridas, 343 passaram localmente. Os quatro que exigem a VM passaram no Arch. |
| Atualização local | A instalação da RC6 foi atualizada para RC7-dev com duas instâncias de teste. Os mundos, arquivos personalizados, histórico de backup e ZIP verificado foram preservados. A edição de um mod pelo Amethyst e a recuperação da cópia anterior restauraram o conteúdo original byte a byte. |
| Arch em QEMU | Imagem oficial de nuvem x86-64, 2 CPUs virtuais e 3072 MiB. A instalação guiada em modo texto cobriu pular, preparar, atualizar e reutilizar o controlador administrativo. Os testes conferiram o catálogo, o systemd, o diário e os limites de recursos em cgroups. |
| Amethyst dentro da VM | Antes e depois do reboot, o usuário comum abriu o `hub` instalado sem forçar a interface. O teste usou mouse, consultou processos, abriu o seletor de CPU e cancelou uma edição de mod. O conteúdo original foi conferido nas duas passagens. |
| Serviço do Minecraft | A sonda Java respondeu pela rede da VM, parou normalmente pelo Hub e voltou após uma falha com outro PID, de 5812 para 5959. O teste restaurou uma cópia, exigiu mudança do identificador de boot e confirmou a resposta do serviço e a execução da agenda após reiniciar. |
| Terraria | A agenda voltou após o reboot. O mundo de teste restaurado do ZIP foi comparado ao original. Em outro terminal isolado, o simulador recebeu os comandos de salvamento e saída somente após as confirmações previstas. |
| Terminais do runner | Os testes dos dois painéis passaram com o instalador produzido pela execução. O percurso incluiu redimensionamento, teclado, mouse, RAM, reserva do sistema e modo clássico. |

A sonda Java implementa a resposta de status do Minecraft. O Terraria usou dados e processos simulados. Ainda faltam testes com os jogos completos, jogadores, modpack real, notebook físico e contas ou equipamentos externos. A VM partiu de uma imagem de nuvem do Arch com cloud-init. A instalação manual a partir do disco e a configuração do roteador ficaram fora desta homologação.

Para repetir no GitHub Actions, selecione **CI → Run workflow**, escolha a branch da RC7, marque apenas a validação do Hub em QEMU (`validate_hub_install`) e mantenha `create_release` desmarcada. O gatilho temporário da P5 foi retirado. Os testes permanecem no job **Arch VM (QEMU and systemd)** do [workflow de CI](../.github/workflows/ci.yml).
