# Crias-Server

O Hub Go C03 RC3 administra servidores Minecraft e Terraria no Arch Linux x86-64. O painel e o controlador são os dois executáveis do produto. Java é necessário para Minecraft. O tModLoader requer .NET compatível.

## Instalação rápida

Linux x86-64, conta comum. Na primeira release estável que incluir `crias-install` e `crias-install.sha256`, use o comando abaixo. O ZIP antigo da RC2 não inclui esse instalador. Se a [release estável](https://github.com/ViniciusLopes7/Crias-Server/releases/latest) ainda não tiver os dois arquivos, use o instalador de teste fornecido separadamente ou [compile a branch](docs/hub-arch.md#pelo-repositório).

```sh
(cd "$(mktemp -d "$HOME/crias-XXXXXXXX")" && curl --fail-early -fsSLO 'https://github.com/ViniciusLopes7/Crias-Server/releases/latest/download/crias-install{,.sha256}' && sha256sum -c crias-install.sha256 && chmod 700 crias-install && ./crias-install)
```

O comando baixa os arquivos em uma pasta nova na sua conta, confere o checksum e abre o menu. Guarde o nome `crias-install`. Se já tiver os dois arquivos, execute `sha256sum -c crias-install.sha256 && chmod 700 crias-install && ./crias-install` na pasta deles. Um checksum da mesma origem detecta corrupção. Use uma versão de confiança.

O instalador contém os dois executáveis e funciona sem Go, Git ou unzip. Usa `~/.local/share/crias-hub` e mantém o catálogo em `instances`. A instalação do Hub não instala Java, não cria contas e não inicia jogos. Para atualizar com outro instalador conferido, use `./crias-install -update`. A opção `-no-open` encerra após a instalação. Reabra o menu com

```sh
"$HOME/.local/share/crias-hub/native/bin/crias-hubctl" welcome
```

Na versão de desenvolvimento, escolha **0 · Primeira instalação guiada** ou execute `./crias-install -guided`. Se já instalou o Hub, use `"$HOME/.local/share/crias-hub/native/bin/crias-hubctl" welcome -guided`. O [assistente](docs/hub-arch.md#primeira-instalação-guiada) revisa o host e encaminha para Minecraft ou Terraria. No Arch, digite `preparar` para instalar a cópia administrativa com sudo ou pressione Enter para pular. A limpeza e os ajustes pedem confirmações separadas.

A [auditoria da próxima candidata](docs/hub-rc4-audit.md) registra as verificações locais e o que falta validar no Arch. Para atualizar pelo assistente, use `./crias-install -update -guided` e confira os hashes antes de confirmar a troca do controlador do sistema.

## Começar

Use o [guia da RC3](docs/hub-rc.md) para instalar em uma pasta privada ou [compile a partir de um checkout limpo](docs/hub-arch.md#pelo-repositório). Confira o commit dos dois binários antes de operar um servidor. Dentro da pasta extraída, como usuário comum, execute

```sh
./bin/crias-hubctl --version
./bin/crias-tui-next --version
./bin/crias-hubctl arch-validate
./bin/crias-tui-next --telemetry
```

## Instalar um servidor

Na RC3, o [instalador unificado em Go](docs/hub-arch.md#instalador-unificado) reúne a prévia, as dependências opcionais do Arch, a instalação e a verificação de partida. Compile a branch para usar o novo comando. O ZIP da RC2 continua com os comandos separados.

```sh
./bin/crias-hubctl setup -game minecraft -version 1.21.1 -official -output "$HOME/lab-minecraft"
```

Para gerenciar várias instâncias pelo painel, use o fluxo abaixo. Os servidores independentes criados por `crias-hubctl setup` ficam fora do cadastro da TUI.

## Configurar Minecraft

Confira as dependências com `./bin/crias-hubctl host-plan -game minecraft -version 1.20.1`. Ajuste a versão para o seu pacote. A instalação de pacotes e o provisionamento no host exigem privilégios administrativos. Use a conta comum para o painel e os jogos. Confira a lista antes de autorizar o pacman.

Para uma sessão local de exemplo, reserve um diretório privado e use o orçamento automático ou especifique o limite em MiB.

```sh
./bin/crias-tui-next --instances "$HOME/crias-lab" setup auto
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
