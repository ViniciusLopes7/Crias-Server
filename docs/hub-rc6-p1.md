# RC6 · Jogos, backups e acesso remoto

Este guia descreve a segunda rodada da RC6. A terceira acrescenta a [busca de ações](hub-rc6-p2.md). Para a instalação do serviço Minecraft e a migração do Bash, veja [Rede e serviços](hub-rc6.md). Use o [instalador da RC6](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc6) para acessar esses menus.

Abra `hub` com a conta que instalou o programa. Use as setas e Enter. O menu mostra as confirmações necessárias. Os números abaixo indicam a sequência de opções desde a tela inicial.

| Quero… | Caminho |
| --- | --- |
| Instalar Terraria ou tModLoader | **3 → 1** para o servidor oficial ou **3 → 2** para o ZIP do tModLoader |
| Abrir outra pasta de Terraria | **3 → 3** |
| Consultar ou controlar a unidade existente do Terraria | **3 → 4** |
| Preparar .NET e dependências no Arch | **3 → 5** |
| Programar cópias do Minecraft publicado | **8 → 4 → escolha o serviço → Backups automáticos** |
| Atualizar o próprio Hub | **9 → 7** |
| Instalar um arquivo .mrpack | **9 → 8** |
| Preparar o Discord, o Tailscale ou o SSH | **9 → 9** |

## Primeiro mundo de Terraria

1. Para vanilla, informe a build oficial e confira o resumo. Para tModLoader, prepare as dependências e selecione uma distribuição confiável com `tModLoader.dll` na raiz do ZIP. Confira a soma exibida com a do fornecedor quando disponível. O instalador recusa links, caminhos que saem do destino e a substituição de uma pasta existente.
2. Abra **Mundo e senha**. Confira a senha gerada em um terminal privado. Escolha um mundo existente ou defina o nome do próximo mundo. Os dois modos usam a porta 7777 por padrão. Pare o outro servidor se ele já ocupa essa porta.
3. No tModLoader, abra **Mods do tModLoader**. Adicione um arquivo `.tmod` confiável e informe o nome interno. Abra a lista de novo para ativá-lo. Confira também as dependências dos mods. A troca de estado atualiza `Mods/enabled.json` para a próxima partida.
4. Use **Iniciar e controlar servidor**. O painel envia comandos ao processo, mostra o fim do arquivo `hub-console.log` e oferece ações para listar jogadores, salvar, enviar um aviso, parar ou reiniciar. A exibição do PID indica que o processo foi criado. Verifique **Ver console** para confirmar que o mundo terminou de carregar.

**Esc dentro do controle do servidor pede ao jogo que salve e encerre.** Mantenha a sessão aberta enquanto jogar. Para administração persistente de uma unidade já instalada em `/opt/terraria-server`, use **3 → 4**. A instalação local e essa unidade usam pastas separadas.

## Cópias agendadas

A ativação pede uma primeira cópia e programa o timer para 0h, 6h, 12h e 18h no horário do host. A retenção é de sete arquivos. O systemd pode recuperar uma execução perdida ao reativar o timer. Se a primeira tentativa falhar, confira o estado da agenda antes de repetir.

| Origem | Onde ficam as cópias | Quando a agenda funciona |
| --- | --- | --- |
| Serviço Minecraft criado pela RC6 | `/var/lib/crias-backups/ID/archives` | Timer do sistema, inclusive após reboot |
| Terraria ou tModLoader local | Pasta irmã do jogo com sufixo `-backups` | Timer do usuário. Para executar sem login, o gerenciador de usuário precisa permanecer ativo. |
| Minecraft no painel 2 | Catálogo de instâncias | O mecanismo local depende da sessão com a JVM ativa. |

### Minecraft

Em **Backups automáticos**, escolha **Ativar e copiar agora**. A conta do jogo lê os dados persistidos sem abrir RCON. O Hub compara os arquivos ao fim da cópia, ignora os logs ativos habituais e exige `level.dat` preenchido. Se detectar mudanças, descarta a tentativa. Uma cópia em uso não garante a consistência de transações de todos os mods. Para uma migração, pare o jogo e faça uma cópia adicional.

Use **Próxima execução** e **Ver registros** para conferir o resultado. Reserve espaço para os arquivos temporários, o ZIP e a verificação. Em mundos grandes, a leitura e a validação das cópias anteriores podem consumir bastante disco e CPU.

Para recuperar dados, use **Exportar cópia para minha conta** e selecione uma pasta privada. Guarde o SHA-256. Em **9 → Backups, versões e recuperação**, escolha a ação de recuperação de ZIP com uma pasta nova e o hash. A cópia recuperada usa localhost, com RCON e Query desligados. A unidade original continua apontando para os dados em `/srv`. O timer exige o registro de serviço gerado na publicação da RC6.

### Terraria e tModLoader

No painel do jogo, escolha **Backup automático** depois de salvar o primeiro mundo. O ZIP precisa conter um arquivo `.wld`. O modo tML inclui os dados complementares do mundo e, por padrão, os mods locais. Confira a opção `BACKUP_INCLUDE_MODS` de instalações externas.

Use **Restaurar ZIP em outra pasta**, selecione o modo e confira o resumo. Compare a soma exibida com um registro independente. A extração preserva o destino original. Reinstale a distribuição e confira os caminhos absolutos de mundo antes de iniciar a cópia.

## Arquivos e atualizações

No navegador, entre nas pastas com Enter. **Pasta anterior** sobe um nível. **Início** volta à pasta pessoal. **Digitar caminho** aceita um caminho absoluto. O seletor ignora links e filtra os arquivos pela extensão. No primeiro assistente de Minecraft, digitar `/` no campo de origem também abre o seletor de modpacks.

Em **9 → 7**, o Hub consulta as 30 publicações mais recentes do repositório e lista as que incluem o ZIP nativo, o manifesto de somas e a identificação do código. A lista distingue pré-releases. Confira a revisão atual e a escolhida, pois a lista também pode incluir versões antigas. Antes da troca, feche outras sessões e guarde o catálogo. O Hub compara SHA-256 e a revisão dos dois binários com a publicação. Essas conferências dependem da confiança no repositório.

Reabra `hub` após atualizar. Se usa serviços, escolha **8 → Preparar controlador administrativo** para alinhar a cópia do sistema. Para voltar, use **9 → Hub e terminal → Reverter o próprio Hub**. Uma versão anterior pode desconhecer campos do catálogo novo. [Guia de atualização](updates.md).

## Discord, Tailscale e SSH

Em **9 → 9**, escolha a integração.

- **Discord** pede a unidade, os IDs do servidor e do cargo administrador e o token do bot com entrada oculta. O Hub gera uma pasta privada nova em sua raiz. O arquivo `agent.yaml` usa sintaxe JSON compatível com o leitor YAML do agente. O arquivo `.env` contém as variáveis do bot. Cada arquivo tem modo 0600. Não compartilhe esses arquivos. O modelo usa bot e agente na mesma máquina, porta 8473 em localhost e RCON desligado. A instalação dos processos e a autorização da unidade continuam separadas. Consulte o [agente](../discord-agent/README.md) e o [bot](../discord-bot/README.md).
- **Tailscale** instala o pacote necessário, habilita o serviço e oferece o login. Conclua a autenticação e confira o endereço. Use o menu 8 para selecionar a rede do Minecraft.
- **SSH** permite consultar o estado e instalar e habilitar o serviço. Confira as interfaces, as contas autorizadas e o firewall do host antes de confirmar. O assistente preserva a configuração do SSH e as regras do firewall.

## Homologação da P1 em 28 de dezembro de 2026

A [execução #409](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52422614184) passou em 8 minutos e 39 segundos com o [código f80c543](https://github.com/ViniciusLopes7/Crias-Server/commit/f80c54387846013f50e005b4c5894ad8b6c7a5f5).

| Ambiente | O que foi conferido |
| --- | --- |
| Arch no QEMU | O Hub ativou o timer de Minecraft, criou um ZIP, restaurou em outra área e comparou o conteúdo de `world/level.dat`. Após o reboot, o teste verificou o timer habilitado e ativo, acionou o serviço de backup e encontrou pelo menos dois arquivos. |
| Regressão no QEMU | O processo Java respondeu na LAN, voltou após uma queda forçada e respondeu após o reboot. O teste do timer de sistema do Terraria restaurou o mundo sintético. |
| Ambiente local | Passaram 296 testes com detecção de concorrência. Uma sessão de terminal com executável simulado cobriu a instalação de tModLoader, salvamento, parada e escolha de novo mundo. |
| Integrações locais | O agente e o bot carregaram arquivos gerados com credenciais fictícias. O teste do atualizador simulou as respostas HTTP e trocou os binários locais da RC5 pelos da RC6. |

O teste da agenda Minecraft antecipou a segunda cópia. Não houve espera de seis horas. O timer de usuário do Terraria local ainda precisa ser observado entre sessões. Também faltam partidas com jogos reais, autenticação externa do Discord e do Tailscale, uma conexão de outro dispositivo via SSH e atualização pela rede com uma publicação da RC6.
