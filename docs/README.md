# Guias do Crias-Server

Comece pelo [tutorial](tutorial.md). Para a RC6, consulte [navegação](hub-rc6-p2.md), [serviços e migração](hub-rc6.md) e [Terraria, backups e integrações](hub-rc6-p1.md). Os exemplos com `hub` usam a **RC6 instalada**. Se você baixou a [RC4](hub-rc.md), use o menu pelo caminho completo do controlador. Os guias anteriores continuam disponíveis para quem usa a RC5.

## Instalar e operar

| Situação | Leia primeiro | Para aprofundar |
| --- | --- | --- |
| Arch recém-instalado | [Primeira instalação](tutorial.md) | [Dependências, assistente e provisionamento](hub-arch.md) |
| Já tenho um pacote da RC5 | [Conferir e instalar](hub-rc5.md) | [Comandos e Tab](hub-cli.md) |
| Quero operar pelo terminal | [Navegação](hub-rc6-p2.md) | [Referência dos dois executáveis](hub-offline.md) |
| Quero mais de um servidor | [Instâncias e serviços](hub-minecraft-instances.md) | [Recursos do host](hardware-tuning.md) |
| Quero jogar Minecraft | [Criar ou importar](minecraft/README.md) | [Modpacks](minecraft/modpacks.md) · [Mods e voz](minecraft/mods.md) |
| Quero jogar Terraria | [Vanilla](terraria/README.md) | [tModLoader](tmodloader.md) |
| Vou trocar de versão ou de disco | [Backup e recuperação](restore.md) | [Atualização e reversão](updates.md) |
| Quero acesso remoto | [Rede privada](Tailscale.md) | [Permissões e dados privados](security.md) · [Agente](../discord-agent/README.md) · [Bot](../discord-bot/README.md) |

## Entender o projeto

- [Arquitetura e limites entre componentes](architecture.md) e [correspondência com o gerenciador antigo](hub-paridade.md).
- [Auditoria RC5](hub-rc5-audit.md), [teste em QEMU](testing-qemu.md) e [roteiro para hardware real](hub-c03-host-validation.md).
- [Contribuição](../CONTRIBUTING.md), [qualidade](engineering-quality.md), [escopo do CI](ci-scope.md), [pacote experimental](hub-test-package.md) e [roadmap](../ROADMAP.md).

## Histórico

Os documentos abaixo registram decisões e experimentos de suas respectivas épocas. Consulte o tutorial para instalar o Hub de hoje.

- [Decisão pelo Go](decisions/hub-go.md), [linha de base](hub-c00-baseline.md), [protótipo](hub-c01-prototype.md), [interface C02](hub-c02-forest.md) e [telemetria C03](hub-c03-metrics.md).
- [Validação RC3](hub-rc3-validation.md), [auditoria RC4](hub-rc4-audit.md) e [histórico de versões](../CHANGELOG.md).
- [Documentação anterior a esta revisão](https://github.com/ViniciusLopes7/Crias-Server/tree/94653ae16082e070161de9ac43c45731122c5b8f/docs), incluindo os procedimentos antigos em Bash.
