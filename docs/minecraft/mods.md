# Mods, voz e pré-geração

## O que chega ao servidor

O Hub lê o índice do MRPack. Arquivos marcados como incompatíveis com o servidor ficam de fora. Revise os opcionais com **F4**. O conteúdo de `server-overrides` tem prioridade sobre `overrides`. Um JAR colocado diretamente nessas pastas pode ser exclusivo do cliente.

Antes de trocar um mod, registre a versão do jogo, do loader e do próprio mod. Teste em uma cópia. Mantenha os mods necessários no pacote que você distribui. Uma [atualização](../updates.md) pode retirar JARs e scripts adicionados manualmente à geração antiga.

## Simple Voice Chat

O Hub reconhece o mod pelo nome do JAR e ajusta `port` em `config/voicechat/voicechat-server.properties` ao instalar ou atualizar um pacote reconhecido. Compare a porta UDP com `Voice` no perfil. Cada instância simultânea precisa de sua própria porta de voz.

Se o jogo conecta e a voz falha, confira a configuração do mod nos dois lados, a disponibilidade da porta UDP e a [rede dos jogadores](../Tailscale.md). O teste da porta TCP do jogo não cobre a voz.

## Chunky e console

Use `hub manage aventura` com o catálogo livre para revisar as ferramentas da pasta local. Os comandos administrativos de Chunky dependem do mod e de RCON configurado. Dentro de `hub play`, use **c** para enviar um comando diretamente à JVM local ativa. Confira o ID antes de confirmar.

Faça um backup antes da pré-geração. Acompanhe disco e memória durante o trabalho. Veja [recursos](../hardware-tuning.md) e [comandos administrativos](../hub-paridade.md).
