# Homologação da C03 RC3

## Revisão e escopo

A [execução no Arch Linux com QEMU](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52051921701) usou a revisão `6fd49d1a1c4b281aca4914868b62e3b93df550f3`. A única diferença para `e39f8c2` foi o workflow isolado. O ZIP nativo recompilado no sandbox teve o mesmo SHA-256 registrado pelo runner, `17b29237d86202bb7dad8d5aa4d863499e00314a7075c148cd2616804147f8f8`. A VM validou instalação, quotas, provisionamento e recuperação sintética. O ciclo a seguir foi executado separadamente em Linux amd64, com OpenJDK 21 e dois servidores Fabric reais.

## Entradas

| Instância | Adrenaline para Minecraft 1.21.1 | Porta | SHA-256 do MRPack |
|---|---|---|---|
| alpha | [26.6.0](https://modrinth.com/modpack/adrenaline/version/MXo2uAuA) | 25565 | `0728fa3cb798df4cd5ac47185f0da267b9f5d617ba57e3f241cb55fff1679aa2` |
| beta | [26.7.0](https://modrinth.com/modpack/adrenaline/version/Qh5xnWtF) | 25566 | `050d160adcf599f3bbd66e263fd83a7ddf4e48597332e2af4404157a887ee1f7` |

Os dois arquivos foram conferidos pelo SHA-512 informado pelo Modrinth. Cada índice listou 30 arquivos. Foram instalados os 19 mods de servidor e excluídos os 11 incompatíveis. Fabric Loader 0.20.1, instalador 1.0.3, heap máximo de 2048 MiB e orçamento de 3072 MiB por perfil. A troca de versão altera Structure Layout Optimizer de 1.0.13 para 1.0.14 e VMP de beta.7.172 para beta.7.173.

## Procedimento de repetição

Use uma conta comum e um catálogo descartável. Veja o [assistente](hub-arch.md#assistente-de-instâncias) e os [comandos de operação](hub-offline.md). Confira os hashes acima e a EULA antes de instalar. Não use um mundo de produção.

1. Abra o assistente em um catálogo vazio. Revise o pacote e pressione Enter sem aceitar a EULA. Confirme o bloqueio. Alterne o aceite e cancele com Esc. Verifique que não foi publicada instância nem criado rascunho.
2. Instale as duas versões em perfis distintos. Inicie beta e depois alpha em modo exclusivo. Confira que beta terminou de salvar antes da próxima partida. Consulte `seed` em cada console, execute `save-all flush` e pare as JVMs.
3. Crie arquivos de controle diferentes em `config` e `world`, personalize o MOTD de alpha e registre os hashes de todos os arquivos das duas gerações. Interrompa o download de atualização com SIGINT. Reabra o catálogo e compare a geração ativa e os hashes.
4. Repita a atualização de alpha para 26.7.0. Confira os arquivos de controle, o MOTD e a pasta de beta. Inicie alpha e depois `parallel beta`. Confira os dois retornos de `seed`, consulte `metrics` a cada três segundos e pare ambos.
5. Registre novamente os hashes de beta. Reverta alpha com a geração publicada, compare todos os arquivos com a cópia anterior à atualização e confira o identificador do pacote. Reinicie alpha e confira a semente do mundo.

## Resultados observados

- O assistente em terminal exigiu aceite explícito e o cancelamento não deixou instância ou rascunho. A instalação efetiva usou `install-native` com os hashes do pacote e da distribuição revisados.
- A troca exclusiva encerrou beta antes de iniciar alpha. SIGINT durante o download do Fabric cancelou a primeira atualização. A reabertura confirmou a mesma geração e os mesmos conteúdos em ambas as árvores de dados.
- A atualização seguinte publicou a versão 26.7.0 depois da prova de partida. O mundo, o MOTD e o arquivo de configuração local foram preservados. Os arquivos de beta permaneceram idênticos.
- Em paralelo, os dois processos responderam ao console. Parar alpha manteve beta ativa. As sementes dos dois mundos eram diferentes e não mudaram entre partidas.
- A reversão recuperou a identificação 26.6.0 e o conteúdo integral da árvore de alpha anterior à atualização. A comparação usou nomes relativos ordenados e SHA-256 dos arquivos, antes de reiniciar o jogo. Não houve alteração em beta.
- O ZIP externo de 165.419.913 bytes passou na verificação. A recuperação recusou um SHA-256 incorreto. Com o hash correto, os arquivos recuperados em outro catálogo foram idênticos aos de origem. Os sete diagnósticos passaram. O servidor recuperado iniciou, respondeu com a mesma semente de alpha, salvou e encerrou.
- O painel de diagnóstico da RC3 exibe `Java 0` para seleção automática pelo PATH. Neste ensaio o executável encontrado era o OpenJDK 21. Confira a versão com `java -version` na mesma conta.

## Consumo e limites do ensaio

As JVMs foram iniciadas com três processadores visíveis por processo, sem cotas rígidas locais. Quatro amostras de RSS, espaçadas por três segundos depois de iniciar a segunda JVM, somaram aproximadamente 1,56 a 1,57 GiB. Nos dois últimos intervalos a soma do uso de CPU ficou entre 10% e 12% de um núcleo. São amostras curtas sem jogadores, com mundos novos. Não servem para dimensionar um servidor em produção.

O diretório de alpha mediu aproximadamente 180 MiB após criar o mundo, 538 MiB após a atualização e 717 MiB após a reversão, conforme `du`. A reversão mantém as gerações anteriores e a cópia de retorno. Consulte o inventário com `d` e revise a retenção antes de remover cópias.

O Fabric precisou do proxy HTTPS do sandbox na JVM para buscar o servidor e as bibliotecas. O acesso direto a api.minecraftservices.com para as chaves do Yggdrasil falhou. O modo online permaneceu ativo. Não houve login de cliente, teste de carga prolongada ou medição de TPS sob exploração. Os logs também apontaram um conflito de mixins entre ModernFix e Lithium, sem impedir o início dos servidores.
