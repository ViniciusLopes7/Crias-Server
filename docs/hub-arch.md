# Validação do Hub Go C03 no Arch Linux x86-64

Use uma conta comum. O primeiro teste não instala pacotes, não reinicia serviços e não usa seus mundos. O painel e o controlador precisam estar juntos na pasta bin. Guarde o relatório JSON e o código de saída.

## Com o ZIP nativo

Extraia o ZIP nativo em uma pasta nova. Dentro dela, execute os comandos abaixo. Se o extrator descartou as permissões, use antes `chmod 700 bin/crias-hubctl bin/crias-tui-next`.

```sh
./bin/crias-hubctl arch-validate > arch-report.json
echo $?
cat arch-report.json
./bin/crias-tui-next --telemetry
```

O resultado 0 indica que passaram as verificações listadas. Se falhar, procure entradas com OK falso em Checks. O teste procura Arch, pacman e ferramentas de journal e systemd, lê limites do host, confere identidade e revisão do par de executáveis, chama a versão da TUI, consulta duas unidades por D-Bus e cria e restaura uma cópia sintética em pasta temporária. A ausência de um serviço de jogo não invalida a comunicação com o systemd. Esse roteiro não inicia ou autentica jogadores e não comprova que timers executam após reinicialização.

## Pelo repositório

Requer Git, Go compatível com go.mod e acesso às dependências. Compile em checkout limpo. A saída fica fora da árvore Git, sem substituir a instalação existente.

```sh
git clone --branch feat/instances-lab --single-branch https://github.com/ViniciusLopes7/Crias-Server.git
cd Crias-Server/crias-hub
destino=$(mktemp -d "$HOME/hub-arch-XXXXXXXX")
CGO_ENABLED=0 go build -trimpath -mod=readonly -buildvcs=true -o "$destino/bin/crias-tui-next" ./cmd/crias-tui-next
CGO_ENABLED=0 go build -trimpath -mod=readonly -tags hub_native -buildvcs=true -o "$destino/bin/crias-hubctl" ./cmd/crias-hubctl
cd "$destino"
./bin/crias-hubctl arch-validate > arch-report.json
echo $?
cat arch-report.json
```

## Administração de uma cópia isolada

Substitua a pasta pelo caminho absoluto da cópia do jogo. Use o usuário proprietário. Comece com os itens de consulta. Para mudanças, confira a prévia e use a cópia com o servidor parado.

```sh
./bin/crias-hubctl panel -game terraria -dir "$HOME/lab-terraria"
./bin/crias-hubctl panel -game minecraft -dir "$HOME/lab-minecraft"
```

O painel centraliza saúde, listagem, hardware, edição por chave, reversão e backup. Para Minecraft inclui voz e Chunky. A TUI de instâncias Minecraft continua disponível com `--instances PASTA live MiB`. Consulte [operações e limites](hub-offline.md) e a [matriz de cobertura](hub-paridade.md).

Em VM descartável, valide adicionalmente o controle de cada serviço, o retorno de save-on após falha e os timers após reboot. Use somente cópias dos mundos para testar a partida dos jogos depois da restauração. Nunca ative cron e timer para o mesmo destino ao mesmo tempo.

## CI manual em QEMU

Na raiz do repositório, com GitHub CLI autenticada, o comando abaixo consome minutos do Actions. Use uma branch confiável. O modo dedicado executa apenas a seleção de escopo e uma VM Arch descartável, sem publicar release.

```sh
gh workflow run ci.yml --ref feat/instances-lab -f validate_hub_install=true -f create_release=false
```

O job usa KVM quando disponível e aceita emulação por software. Baixa a imagem Arch cloud e confere o SHA-256 fornecido pelo espelho. Compila o par nativo e o teste de métricas, confere os hashes transferidos e executa arch-validate como ci. Testa leitura de estados ativo e inativo, bloqueio da instalação com instância ativa, pacman, journal e divergência do perfil. Em seguida habilita o timer de um minuto, reinicia a VM, exige mudança de boot_id e compara o mundo sintético restaurado com o original. Verifica também se parar a unidade interrompe o timer.

Baixe qemu-arch-logs e confira arch-report.json, hub-install.log, reboot.log e serial.log. Uma falha inicial pode impedir a criação dos logs seguintes. Os serviços usam processos substitutos. A suíte dedicada não inicializa jogos, não verifica modpacks, não executa o restante do CI e não substitui a validação da interface no terminal. Não execute os scripts internos da VM em um host instalado.

## Inicializador Go do Terraria em laboratório

A execução [403](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/50864049931) validou o commit d8edf37 com processos substitutos, incluindo o backup após reiniciar a VM. O inicializador abaixo foi acrescentado depois dessa execução.

Use o usuário do jogo em uma cópia isolada e parada. Confira os caminhos absolutos de worldpath e world em config/serverconfig.txt. O primeiro deve ser a pasta worlds da cópia ou Worlds em tModLoader. O segundo, se definido, deve ser um arquivo .wld nessa pasta. A prévia verifica a porta TCP, maxplayers, os diretórios e as permissões do executável. O modo explícito TERRARIA_USE_TMODLOADER no runtime.env prevalece sobre a detecção de ScriptCaller.sh.

```sh
./bin/crias-hubctl terraria-launch -dir "$HOME/lab-terraria"
```

Acrescente `-exec` para iniciar o jogo em primeiro plano. O processo assume o PID do controlador. Vanilla inicia diretamente o binário. O tModLoader ainda utiliza o ScriptCaller.sh distribuído com o jogo. A interface exige os nomes padrão, sem substituições SERVER_BIN e CONFIG_FILE.

Para testar a unidade padrão em VM, confira antes que /usr/local/bin/crias-hubctl seja o novo controlador executável pela conta terraria. Com o serviço parado, instale [o exemplo](../terraria/launcher-go.conf.example) em /etc/systemd/system/terraria.service.d/50-launcher-go.conf e execute `systemctl daemon-reload`. Valide com `crias-hubctl game-service -game terraria -native -action check -memory 2048`, substituindo 2048 pelo limite real em MiB. Use -native também nas demais operações dessa unidade. Para voltar, pare o serviço, remova somente esse arquivo, recarregue o systemd e confira a unidade sem -native.
