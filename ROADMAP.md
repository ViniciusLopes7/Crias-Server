# Próximas etapas do Crias Hub

## Ponto de partida

A [RC5](docs/hub-rc5.md) foi [publicada como pré-release](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc5) após a [homologação no Arch em QEMU](docs/hub-rc5-audit.md). A [versão estável em Bash](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/v2026.11.23-a2a3cfd) permanece disponível.

## Antes de promover a versão Go

- Testar a atualização a partir do pacote público da RC4 e a migração de uma cópia da instalação Bash.
- Validar a primeira implantação persistente, a ativação de timers e a partida de Terraria. Hoje esses fluxos exigem etapas externas ao painel.
- Verificar o acesso de jogadores de outra máquina. A sessão local de Minecraft exige loopback.

## Validação que depende do servidor real

| Pergunta | Evidência necessária |
| --- | --- |
| O fluxo funciona em um Arch Minimal recém-instalado? | Instalação, dependências, acesso local e por SSH em equipamento de teste. |
| Qual a capacidade com um modpack pesado? | Medidas de CPU, RAM, disco e estabilidade com jogadores e exploração. |
| O mundo continua utilizável após atualização? | Teste de uma cópia real, com mods, inventário, dimensões e restauração. |
| A operação sobrevive ao reboot? | Conferência das unidades habilitadas, acesso remoto e recuperação de um backup do host. |

Use o [roteiro físico](docs/hub-c03-host-validation.md). Registre resultados e bloqueios por revisão. Consulte o [histórico de mudanças](CHANGELOG.md) e o [planejamento anterior](https://github.com/ViniciusLopes7/Crias-Server/blob/94653ae16082e070161de9ac43c45731122c5b8f/ROADMAP.md) para propostas antigas.
