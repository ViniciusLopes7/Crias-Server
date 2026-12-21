# Paridade administrativa do Hub C03

A tabela cobre as 18 entradas de manager_dispatch em shared/lib/manager-common.sh. A coluna Go considera tanto o controlador como o painel. A presença de um comando não garante integração no menu principal. Os comandos de instâncias atendem perfis Minecraft do Hub e não assumem propriedade das unidades antigas.

| Comando legado | Disponível em Go | Limite ou pendência |
|---|---|---|
| start | game-service start e service start | Unidades tradicionais padrão e perfis Minecraft verificados |
| stop | game-service stop e service stop | Identidade e confirmação exata |
| restart | game-service restart e service restart | Exige perfil e confirmação |
| status | service-status, services e telemetria | Estado por D-Bus, sem o relatório textual completo de systemctl |
| logs | logs e painel | Requer journalctl e acesso ao journal |
| console | console Minecraft e logs terraria follow | RCON local, sem editor em tela cheia |
| chunky | chunky e opção -watch | Requer RCON local e o comando do mod no servidor |
| memory | Perfis de heap e limite, editor e sincronização | Não reescreve os arquivos de inicialização antigos |
| files | files, files-open, config-set e config-undo | Editor externo opcional sob a conta do jogo |
| setup-files | setup-files -apply | Arch, pacman e autorização administrativa |
| voicechat | voice-status, voice-network, voice-edit e config-set | Edição livre requer nano, rede somente leitura |
| setup-console | setup-console | Exige endereço local, não reinicia a JVM |
| monitor | Telemetria Go e monitor cpu, net ou disk | Ferramentas externas opcionais |
| health | health para Minecraft e Terraria | A porta não identifica o dono. RCON é opcional e explícito |
| backup | backup e terraria-backup | Terraria e tML sem pausa de gravação via RCON |
| setup-cron | backup-timers, terraria-timer e -every | Prévia de timers, ativação e troca do cron manuais |
| reconfigure-hardware | tune, game-tune e hardware-report | Ajuste de perfil e parâmetros do jogo, sem alterar serviço ativo |
| hardware-report | hardware-report com orçamento e parâmetros recomendados | Não lê o estado histórico do legado |

## Fora do gerenciador compartilhado

A instalação e a atualização nativas tratam o par de executáveis. O instalador completo de host, os scripts de inicialização tradicionais, o início real dos jogos e o provisionamento de componentes opcionais ainda precisam de avaliação separada. Não remova Bash ou desligue o cron por causa desta tabela.

A validação em VM deve incluir a correspondência dos perfis com o systemd carregado, o ciclo de vida dos timers após reinício e as permissões dos usuários de serviço. Antes de retirar os gerenciadores antigos, teste migração e retorno com mundos de cópia, incluindo Terraria e tModLoader.
