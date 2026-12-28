# Próximas etapas do Crias Hub

## Ponto de partida

A [RC4](docs/hub-rc.md) é a pré-release de referência para download. A [RC5](docs/hub-rc5-audit.md) passou na homologação do Arch em QEMU. A CLI unificada, o assistente, as instâncias Minecraft e a integração com systemd já existem nesta branch.

## Próxima decisão de distribuição

- Gerar o instalador, o ZIP nativo, as somas e a identificação da revisão de origem.
- Conferir se os binários correspondem ao código homologado e testar a atualização a partir do pacote público da RC4.
- Publicar a candidata separadamente do canal estável quando houver decisão de publicação. Atualizar o [início rápido](README.md) junto com os links.

## Validação que depende do servidor real

| Pergunta | Evidência necessária |
| --- | --- |
| O fluxo funciona em um Arch Minimal recém-instalado? | Instalação, dependências, acesso local e por SSH em equipamento de teste. |
| Qual a capacidade com um modpack pesado? | Medidas de CPU, RAM, disco e estabilidade com jogadores e exploração. |
| O mundo continua utilizável após atualização? | Teste de uma cópia real, com mods, inventário, dimensões e restauração. |
| A operação sobrevive ao reboot? | Conferência das unidades habilitadas, acesso remoto e recuperação de um backup do host. |

Use o [roteiro físico](docs/hub-c03-host-validation.md). Registre resultados e bloqueios por revisão. Consulte o [histórico de mudanças](CHANGELOG.md) e o [planejamento anterior](https://github.com/ViniciusLopes7/Crias-Server/blob/94653ae16082e070161de9ac43c45731122c5b8f/ROADMAP.md) para propostas antigas.
