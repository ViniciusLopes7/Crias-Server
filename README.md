# Crias-Server

O Hub Go C03 RC2 administra servidores Minecraft e Terraria no Arch Linux x86-64. O painel e o controlador são os dois executáveis do produto. Java é necessário para Minecraft. O tModLoader requer .NET compatível.

## Começar

Use o [guia da RC2](docs/hub-rc.md) para instalar em uma pasta privada ou [compile a partir de um checkout limpo](docs/hub-arch.md#pelo-repositório). Confira o commit dos dois binários antes de operar um servidor. Dentro da pasta extraída, como usuário comum, execute

```sh
./bin/crias-hubctl --version
./bin/crias-tui-next --version
./bin/crias-hubctl arch-validate
./bin/crias-tui-next --telemetry
```

## Instalar um servidor

Na branch de desenvolvimento após a RC2, o [instalador unificado em Go](docs/hub-arch.md#instalador-unificado) reúne a prévia, as dependências opcionais do Arch, a instalação e a verificação de partida. Compile a branch para usar o novo comando. O ZIP da RC2 continua com os comandos separados.

```sh
./bin/crias-hubctl setup -game minecraft -version 1.21.1 -official -output "$HOME/lab-minecraft"
```

Para gerenciar várias instâncias pelo painel, use o fluxo abaixo. Os servidores independentes criados por `crias-hubctl setup` ficam fora do cadastro da TUI.

## Configurar Minecraft

Confira as dependências com `./bin/crias-hubctl host-plan -game minecraft -version 1.20.1`. Ajuste a versão para o seu pacote. A instalação de pacotes e o provisionamento no host exigem privilégios administrativos. Use a conta comum para o painel e os jogos. Confira a lista antes de autorizar o pacman.

Para uma sessão local de exemplo, reserve um diretório privado e defina o orçamento de memória em MiB conforme o host.

```sh
./bin/crias-tui-next --instances "$HOME/crias-lab" setup 4096
```

O [assistente de instâncias](docs/hub-arch.md#assistente-de-instâncias) da branch cria a pasta se necessário. Escolha um servidor limpo com as setas ou informe um MRPack local ou projeto como `modrinth:adrenaline`. Para abrir o painel sem entrar no assistente, substitua `setup` por `live`. Na RC2 original, use `live` e pressione `i` para instalar um pacote. Revise versão, loader, Java e hashes antes de aceitar a EULA. Em atualizações use `d` para comparar arquivos. Teste em uma cópia antes de usar um mundo existente.

Para a primeira instalação no systemd do Arch, siga o [roteiro de provisionamento, cópia e partida supervisionada](docs/hub-arch.md#conta-e-serviço-no-arch). O serviço usa uma cópia independente do mundo.

## Operação

- [Modpacks, servidores limpos, Terraria e serviços](docs/hub-arch.md)
- [Perfis, backups, atualização e rollback](docs/hub-offline.md)
- [Cobertura administrativa e limitações](docs/hub-paridade.md)
- [Validação em Arch com QEMU](docs/testing-qemu.md)
- [Agente Discord](discord-agent/README.md) e [bot Discord](discord-bot/README.md)

A RC2 retira o bootstrap e os gerenciadores Bash. A instalação do Hub, a preparação do host e a configuração de serviços são etapas separadas. O ZIP nativo não cria contas nem ativa serviços. As ferramentas de teste da VM ficam em `tests/qemu` e não são instaladas no servidor.

Para desenvolvimento use `make test-hub`. O histórico anterior à migração permanece no [changelog](CHANGELOG.md).
