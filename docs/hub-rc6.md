# RC6 · Minecraft no Arch

Para aprender a navegar, veja [Buscar ações na RC6](hub-rc6-p2.md). Para Terraria, tModLoader, atualizações, acesso remoto e cópias agendadas, veja o [guia da P1](hub-rc6-p1.md).

Use a [pré-release da RC6](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc6). Abra `hub` como usuário comum e escolha **8 · Rede, serviços e migração**. As setas e Enter funcionam nas listas. Esc volta. Só as ações administrativas usam sudo.

## Escolha o que fazer

| Objetivo | Caminho a partir da opção 8 |
| --- | --- |
| Instalar ou atualizar a cópia administrativa do controlador | Preparar controlador administrativo |
| Trazer o servidor antigo para o Hub | Migrar Minecraft do Bash |
| Compartilhar o jogo enquanto o painel local estiver aberto | Rede da instância local. Depois inicie no painel 2. |
| Deixar o jogo rodando depois de fechar o terminal | Publicar como serviço → Gerenciar serviço instalado → Iniciar e verificar resposta |
| Iniciar após reiniciar o computador | Gerenciar serviço instalado → Ativar no boot |
| Reiniciar após uma falha do processo | Gerenciar serviço instalado → Recuperar após falha |
| Ver o endereço em uso pelo serviço | Gerenciar serviço instalado → Endereço e validação |
| Trazer o mundo atualizado para a conta pessoal | Pare o serviço e escolha Copiar de volta ao catálogo. Use um novo ID. |

## Vir do Bash

1. Faça um backup independente. Pare o jogo antigo e confira se ele está programado para voltar após o reboot. A migração mantém o serviço e a agenda antigos intactos.
2. Selecione a instalação em `/opt/minecraft-server` ou uma pasta que sua conta consiga ler. No caminho padrão, o controlador lê os dados como usuário `minecraft`. Reserve espaço para o ZIP temporário, a extração e a nova geração.
3. Selecione `server.jar` ou o loader. Para loaders, informe as versões exatas do Minecraft e do loader. O Hub verifica os arquivos de inicialização reconhecidos e o aceite existente em `eula.txt`. Scripts de partida personalizados exigem revisão. Links, arquivos especiais e perfis incompatíveis impedem a importação.
4. Escolha outro ID. Confira mundo, mods, configurações, Java e memória no painel 2. A cópia mantém a porta do jogo e começa em localhost com RCON e Query desligados. Revise senhas herdadas e os endereços dos mods antes de compartilhar.

## Quem pode conectar

**Local** usa 127.0.0.1. **LAN** lista IPv4 privados de interfaces ativas. Confira o nome da interface, que também pode pertencer a uma ponte virtual. **Tailscale** aparece com um endereço 100.64.0.0/10 ativo em `tailscale0`. Conecte o host à rede desejada antes da seleção. O Hub grava o endereço escolhido em `server.properties`. Se o IP mudar, pare o jogo e selecione o endereço novamente.

Compartilhe o IP e a porta exibidos. A seleção controla o socket TCP do Minecraft. Firewall, roteador, permissões do Tailscale, lista de jogadores e UDP do Voice Chat têm configuração própria. A resposta do protocolo de status requer `enable-status=true` ou o padrão do jogo.

## Onde estão os dados

O painel 2 opera sobre o catálogo local. A publicação cria uma conta `mc-ID` e transfere uma cópia verificada para `/srv/crias/minecraft/ID`. Depois disso, **o serviço usa a cópia em /srv**. A partida local do mesmo ID fica bloqueada. Atualizar ou restaurar o catálogo antigo não atualiza o serviço. Use a cópia de volta com outro ID antes de trabalhar sobre os dados atuais. Evite iniciar as duas cópias na mesma porta.

Se a preparação parar no meio, escolha **Retomar instalação interrompida** com o perfil original. Se a unidade já estiver pronta e o destino vazio, use **Concluir cópia**. Um destino ocupado é preservado.

## Boot, falhas e diagnóstico

A publicação deixa o serviço parado. Boot e recuperação são opções independentes. Ao habilitar o boot, o Hub verifica os limites e as portas dos serviços Minecraft habilitados com perfil conhecido. Uma unidade anterior sem registro pode impedir a validação conjunta.

A recuperação usa `Restart=on-failure`, espera 15 segundos e limita a três partidas em cinco minutos. Uma parada solicitada mantém o serviço parado. Se esgotar o limite, leia **Logs recentes**, corrija a causa, escolha **Limpar falha** e inicie de novo. Uma JVM travada que continua em execução exige diagnóstico manual. Se a rede demorar a subir no boot, verifique se o endereço já está disponível.

### Serviço criado com a RC5

Para uma unidade gerada pela RC5, escolha **Gerenciar serviço instalado → Compatibilidade RC5**. O Hub verifica a definição antiga antes de adicionar um complemento do systemd. A unidade original fica intacta. A JVM pode sair com código 130 ao receber o SIGINT de uma parada normal. O systemd passa a aceitar esse código. Uma queda por SIGKILL continua sendo uma falha.

## Homologação da P0 em 28 de dezembro de 2026

A [execução #408](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52389353142) aprovou o [código 0a717e4](https://github.com/ViniciusLopes7/Crias-Server/commit/0a717e4e03e914e7e9b8a63e8a70a1ec1dd543a0) em uma VM Arch Linux no QEMU. A instalação guiada, a atualização do controlador, a migração de dados sintéticos e as verificações do catálogo passaram. O teste de serviço confirmou os seguintes comportamentos.

| Operação | Evidência na VM |
| --- | --- |
| Parar o Java pelo Hub | O systemd registrou sucesso. |
| Selecionar a LAN | O cliente de teste na VM recebeu a resposta de status em `10.0.2.15:25565`. A porta em localhost ficou sem resposta enquanto a LAN estava selecionada. |
| Recuperar após queda | Após SIGKILL, o processo mudou de PID 5769 para 5790 e voltou a aceitar conexões automaticamente. |
| Reiniciar o Arch | O serviço habilitado pelo Hub voltou a responder ao protocolo de status em localhost. O timer de backup do Terraria e a restauração do mundo de teste também passaram. |

A [#406](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52386074843) revelou a saída 130 na parada do Java. A [#407](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52388391264) confirmou a correção e revelou que a consulta filtrada do systemd falhava na primeira ativação. O Hub passou a consultar os serviços e filtrar as unidades Minecraft em Go. Erros de inventário ainda impedem a ativação.

O teste usou uma aplicação Java que responde ao protocolo de status do Minecraft. A conexão de um jogador em outro dispositivo, o acesso pela rede Tailscale, a carga de um modpack real e a migração do notebook físico continuam sem validação nesta rodada.
