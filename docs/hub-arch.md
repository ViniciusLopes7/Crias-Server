# Instalação e administração no Arch Linux x86-64

Na RC6, confira o [assistente de rede, migração e systemd](hub-rc6.md) antes de usar os comandos administrativos.

Para usar o instalador publicado, consulte o [guia da RC6](../README.md#instalar-a-rc6-por-download). Esta referência acompanha a RC6. Os exemplos com `./bin/` partem da pasta extraída ou compilada. Se você já instalou o Hub, a pasta equivalente é `~/.local/share/crias-hub/native` na raiz padrão.

| Objetivo | Seção |
| --- | --- |
| Gerar o instalador da RC6 homologada | [Pelo repositório](#pelo-repositório) |
| Preparar dependências e permissões | [Assistente](#primeira-instalação-guiada) |
| Criar um Minecraft no catálogo | [Instâncias](#assistente-de-instâncias) |
| Transferir para o systemd | [Conta e serviço](#conta-e-serviço-no-arch) |
| Criar uma pasta de jogo independente | [Instalador unificado](#instalador-unificado) |
| Trabalhar com comandos de MRPack | [Gerenciador local](#mrpack-no-gerenciador-local-em-go) |

Os exemplos com `sudo /usr/local/bin/crias-hubctl` pressupõem que você já concluiu a [preparação administrativa](#preparação-administrativa-opcional). As ações afetam todo o host.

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

Para reproduzir a pré-release RC6, use Git, Go 1.27.5 e acesso às dependências. Inicie em uma pasta sem outro checkout chamado `Crias-Server`. O bloco cria um instalador fora do repositório e imprime a pasta de saída. Ainda não altera sua instalação.

```sh
(
  set -eu
  git clone --branch hub-c03-rc6 --single-branch https://github.com/ViniciusLopes7/Crias-Server.git
  cd Crias-Server
  test "$(git rev-parse HEAD)" = "$(git rev-parse refs/tags/hub-c03-rc6^{commit})"
  test -z "$(git status --porcelain)"
  destino=$(mktemp -d "$HOME/hub-arch-XXXXXXXX")
  mkdir "$destino/bin"
  git rev-parse HEAD > "$destino/SOURCE_COMMIT"
  cd crias-hub
  export CGO_ENABLED=0
  go build -trimpath -mod=readonly -buildvcs=true -o "$destino/bin/crias-tui-next" ./cmd/crias-tui-next
  go build -trimpath -mod=readonly -tags hub_native -buildvcs=true -o "$destino/bin/crias-hubctl" ./cmd/crias-hubctl
  cd "$destino"
  ./bin/crias-hubctl native-pack -dir "$PWD/bin" -output "$PWD/hub-native.zip"
  ./bin/crias-hubctl quick-pack -file "$PWD/hub-native.zip" -output "$PWD/crias-install"
  sha256sum crias-install > crias-install.sha256
  sha256sum hub-native.zip crias-install > SHA256SUMS
  printf 'Pacote pronto em %s\n' "$destino"
)
```

Entre na pasta exibida. Confira `cat SOURCE_COMMIT` e `sha256sum -c SHA256SUMS`. Para instalar na conta atual, use `./crias-install -guided`. Para atualizar, siga o [roteiro de troca](updates.md).

Para um teste separado, use o bloco abaixo **em vez** da instalação padrão. A opção `-no-shell` preserva o atalho existente. A raiz isolada separa os dados pessoais, mas não isola mudanças administrativas no host. Pule essas mudanças se quiser apenas avaliar o painel.

```sh
./crias-install -root "$PWD/lab" -no-open -no-shell &&
  ./lab/native/bin/crias-hubctl welcome -root "$PWD/lab"
```

## Primeira instalação guiada

Escolha **0** no menu ou abra diretamente com `./crias-install -guided`. Para voltar ao assistente sem reinstalar, use `./lab/native/bin/crias-hubctl welcome -root "$PWD/lab" -guided` no exemplo acima. Sem terminal interativo ou com `-no-open`, o instalador encerra após instalar o Hub.

1. Escolha **1** para Minecraft ou **3** para Terraria. Em Minecraft, informe uma versão Vanilla ou o caminho de um arquivo `.mrpack` para prever o Java recomendado. Enter deixa a origem para o painel, inclusive para Modrinth e retomada. Nesse caso a etapa de pacotes não escolhe um JDK.
2. Confira a reserva do sistema e o teto de partida. No Arch, digite `detalhes` para consultar a auditoria.
3. Revise os grupos de limpeza disponíveis. Enter preserva os componentes.
4. Confira os pacotes ausentes. Digitar `instalar` permite ao Hub pedir sudo para o pacman interativo. Se houver suporte, revise também CPU, disco e ZRAM. A configuração de ZRAM só vale no próximo boot. Os ajustes de CPU e disco são temporários.
5. Digite `continuar` para abrir o fluxo do jogo. Em Minecraft, informe o ID. O rascunho desse ID tem prioridade sobre a sugestão inicial. Se as cotas diminuíram, o painel reduz a proposta de CPU, limite de RAM e heap para caber na sessão. Confira os novos valores antes de confirmar. Confira a origem, o Java e o perfil antes de aceitar a EULA. Em Terraria, uma instalação existente abre o painel.

### Preparação administrativa opcional

No Arch, após a auditoria, confira o destino e o SHA-256 da compilação em execução. Use um instalador de confiança. Digite `preparar` para permitir que o assistente use sudo para copiar o controlador para `/usr/local/bin/crias-hubctl`. Enter pula a cópia. Fora do Arch, o assistente pula a administração do host.

A cópia fica sob controle do root, com modo 0755. A preparação inicial verifica o arquivo temporário e publica sem substituir arquivos existentes. Reabrir com a mesma compilação reutiliza a cópia.

Para atualizar com o novo instalador conferido, execute `./crias-install -update -guided` na conta comum. Depois do diagnóstico, confira os dois hashes e digite `atualizar` para trocar a cópia do sistema. Enter mantém a versão administrativa anterior. Essa decisão é independente da atualização da conta pessoal. Para retomar, abra `welcome -guided` pelo controlador ativo.

A troca só é oferecida se o controlador do sistema corresponder à imagem anterior verificada do mesmo Hub. A operação administrativa confere novamente a cópia de destino sob bloqueio antes da troca atômica. Diretórios ausentes, links, permissões inseguras, versões desconhecidas ou uma imagem anterior danificada exigem revisão manual. Até que as cópias coincidam, a limpeza e os ajustes ficam em prévia. O comando `native-rollback` reverte a instalação da conta pessoal. Confira separadamente o controlador do sistema após reverter.

Preparar o controlador não instala dependências nem altera serviços. Cada remoção pede `remover` e cada ajuste pede `aplicar`. O controlador recalcula o plano antes de alterar o host. O pacman continua com confirmação própria. Sair com `q` preserva ações já confirmadas.

## Java local e downloads

O instalador prefere o OpenJDK compatível dos diretórios conhecidos. Na conta comum, também reconhece o Java do PATH quando o caminho é absoluto e o arquivo `release` do JDK confirma a versão recomendada. Confira `JavaPath` na prévia de `setup`. Um perfil com seleção automática depende do PATH da sessão a cada partida. O diagnóstico mostra a versão detectada. As unidades systemd continuam com caminhos fixos.

Se o servidor de downloads de um mod responder HTTP 502, 503 ou 504, o instalador repete a solicitação até duas vezes dentro do prazo original. O tamanho e o SHA-512 continuam obrigatórios. Se a instalação falhar, confira a mensagem e a origem do arquivo antes de repetir.

### Recursos do host e de cada instância

Execute `./bin/crias-hubctl host-tuning` como usuário comum. O relatório mostra a RAM disponível, o orçamento dos jogos, os limites visíveis de CPU e memória, a capacidade de swap ativa (incluindo ZRAM), swappiness, pressão do cache VFS, políticas de CPU e escalonadores de disco. Valores nulos ou mapas vazios indicam dados indisponíveis ou nenhum dispositivo visível. Swap não entra no orçamento de RAM.

A instalação de `cpupower` e `zram-generator` não ativa uma política de CPU nem configura ZRAM. Por padrão, o Hub mantém os parâmetros globais do kernel e do disco. As novas unidades de Minecraft definem `LimitNOFILE=65536`, além de `MemoryMax` e `CPUQuota`. Compare a prévia com a unidade existente antes de iniciar um serviço antigo. O Hub pode recusar uma unidade divergente. A sessão local herda o limite do processo e aplica o heap da JVM, sem impor essas cotas de serviço.

Na revisão de uma nova instalação guiada com pelo menos 100 arquivos para baixar, F5 sugere um perfil para pacotes grandes. A contagem é uma heurística. Confira a proposta antes de aceitar a EULA. O limite sugerido varia de 4096 a 6400 MiB, preserva pelo menos 1024 MiB fora do heap e respeita a RAM disponível e o orçamento da sessão. A CPU sugerida chega a 400%. No modo simultâneo, os demais perfis também entram no cálculo.

Na atualização, o Hub pode copiar JARs de `mods/` da geração atual após verificar tamanho e SHA-512 contra o índice novo. Se a verificação falhar, tenta o download com as mesmas verificações. O relatório `.crias-pack.json` registra `Reused` e `ReusedBytes`.

Com Simple Voice Chat reconhecido pelo nome do JAR do loader, a instalação e a atualização ajustam `port` em `config/voicechat/voicechat-server.properties`. Confira a porta UDP do perfil antes de migrar configurações personalizadas. O início pelo painel local ou por `host-start` verifica a configuração e a disponibilidade da porta. A verificação não abre o firewall.

Durante o backup com a JVM ativa, o Hub espera as confirmações de salvamento e deixa de fora apenas os arquivos regulares `logs/latest.log` e `logs/debug.log` que continuam recebendo gravações. Se o mundo se chama `logs`, essa exclusão é desativada. Para incluir os logs ativos, pare a instância antes do backup.

### Arch minimal e reserva de memória

O plano padrão de Minecraft pede quatro pacotes diretos, além das dependências que o pacman resolver. Para 1.20.1 são `ca-certificates`, `curl`, `jdk17-openjdk` e `logrotate`. O instalador evita pacotes extras em uma máquina limpa. Ele preserva programas e serviços existentes. Use `-tools` para o editor nano e utilitários, `-monitor` para ferramentas externas de diagnóstico e `-zram` para instalar o gerador. OpenSSH e Tailscale continuam opcionais, com `-ssh` e `-tailscale`.

A reserva mínima de 512 MiB é compartilhada pelo kernel, Hub, rede, SSH, Tailscale e demais serviços. É uma margem de planejamento. Em 2 GiB sobram no máximo 1536 MiB para os jogos. Na instalação convencional do Minecraft nesse exemplo, o heap inicial máximo é 1024 MiB e a margem nativa da JVM é 512 MiB, ambas dentro dos 1536 MiB. Um modpack pesado pode exigir muito mais. Em um host com 2 GiB e apenas 1200 MiB disponíveis, a partida de uma instância fica limitada a 944 MiB antes das demais verificações.

Abra a opção 4 do menu inicial ou pressione F6 no painel de instâncias. Confira a RAM do processo atual, o sensor mais quente disponível e a pressão de memória nos últimos dez segundos. Pressão indica o tempo em que alguma tarefa ficou bloqueada por falta de memória. `n/d` significa que a leitura está indisponível.

O relatório `host-tuning` inclui `ServiceMemoryMiB` com a memória cobrada de serviços diretamente visíveis em `system.slice` no cgroup v2. Ela pode incluir cache. Serviços em outras fatias e processos de usuário podem ficar fora da lista. O Hub já considera o uso do sistema na memória disponível e evita descontar esses números duas vezes.

### Auditoria antes de instalar os jogos

Use a opção 6 do menu inicial ou execute um dos comandos abaixo como usuário comum. A auditoria é somente leitura. A segunda forma produz JSON para comparar o host antes e depois de uma alteração.

```sh
./bin/crias-hubctl host-audit
./bin/crias-hubctl host-audit -json
```

1. Veja em `Groups` os pacotes, processos conhecidos e unidades do sistema. O estado de inicialização e o estado atual aparecem separados. Para impressão, confira também `cups.socket` e `cups.path`. Antes de alterar ModemManager, Avahi ou a interface gráfica, verifique a conexão de contingência, o acesso por nomes locais e o console. Esses grupos recebem apenas orientações.
2. Confira em `TopServices` até cinco serviços com maior consumo visível em `system.slice`. Em `Timers`, preserve backups e manutenção. Um timer habilitado pode estar aguardando a próxima execução.
3. Em `Storage`, confira blocos alocados pelos arquivos do journal persistente e volátil e pelos pacotes do cache padrão. A medição ignora links simbólicos, evita contar o mesmo inode duas vezes por pasta e limita cada leitura a 50 mil entradas. O total inclui arquivos em uso. Diretórios personalizados podem ficar fora da medição.
4. Leia `Notes` e confira `PackagesRead`, `StartupRead`, `RuntimeRead` e `ProcessesRead` antes de interpretar uma lista vazia. Permissões e sessões de usuário podem limitar a visibilidade. Se o pacman aceitar a simulação e nenhum processo conhecido do grupo estiver ativo, `Preview` indica como revisar Bluetooth, áudio ou impressão. A auditoria nunca aplica a remoção.

### Assistente de limpeza para servidor dedicado

Na opção 5 do menu inicial, o assistente consulta o inventário sem sudo e mostra o estado dos grupos de Bluetooth (1), áudio (2) e impressão (3). Digite um número ou combine os grupos disponíveis, por exemplo `1 3` para revisar Bluetooth e impressão. Enter em branco sai sem alterações. Nenhum grupo vem selecionado.

Escolha apenas componentes dispensáveis para essa máquina. Verifique o uso de periféricos e rede por Bluetooth, áudio local, captura de vídeo via PipeWire e filas de impressão. Antes de remover, confira a conexão remota e o teclado. O Hub não encerra sessões, não desliga dispositivos e não modifica o mod de voz ou o cliente dos jogadores.

Para revisar pelo terminal, use uma ou mais opções.

```sh
./bin/crias-hubctl host-clean -bluetooth
./bin/crias-hubctl host-clean -audio
./bin/crias-hubctl host-clean -printing
./bin/crias-hubctl host-clean -bluetooth -audio
```

O Hub seleciona apenas pacotes instalados de uma lista fixa de componentes BlueZ, Blueman, PulseAudio, PipeWire, WirePlumber e impressão CUPS. Bibliotecas compartilhadas como `alsa-lib`, `bluez-libs` e `libpipewire` ficam de fora. O pacman precisa aceitar a remoção sem dependências adicionais. Uma dependência obrigatória bloqueia o grupo. Revise o outro separadamente. Se `Packages` estiver vazio, não há nada a fazer.

Para impressão, a prévia exige acesso aos estados atuais e de inicialização do systemd. Unidades CUPS ativas ou habilitadas bloqueiam a remoção, inclusive sockets e caminhos. Na confirmação, o Hub também verifica a pasta padrão `/var/spool/cups`. Histórico, dados temporários, documentos pendentes ou uma pasta inacessível bloqueiam a operação. Confira filas personalizadas separadamente. O assistente não apaga documentos, logs nem caches.

Se aparecerem processos ou unidades em `Active`, confira a sessão responsável e encerre o uso local antes de repetir. Confira `Packages` e guarde `Reinstall`. Pare os jogos e repita as mesmas opções com o token da prévia, em um terminal interativo.

```sh
sudo /usr/local/bin/crias-hubctl host-clean -bluetooth -audio -confirm TOKEN_DA_PREVIA
```

O Hub rejeita um inventário alterado ou serviços de jogos ativos no systemd. A confirmação final é do pacman. A remoção usa apenas `-R`, sem remover órfãos nem ignorar dependências. O Hub confere se todos os pacotes escolhidos saíram e se o restante do inventário manteve as mesmas versões.

Após uma remoção verificada, `Comparison` mostra a memória disponível e o espaço livre no sistema de arquivos de `/usr`, em MiB. `Delta` é a diferença entre `After` e `Before`. Um valor positivo indica mais recursos disponíveis naquele instante. Outros processos também afetam as medições. Valores nulos indicam leituras indisponíveis.

Para reinstalar, execute como administrador o comando em `Reinstall`. Ele não restaura automaticamente versões, arquivos locais ou estados de serviços. Pacotes inativos podem liberar espaço em disco sem reduzir o consumo de RAM.

### ZRAM opcional para a próxima inicialização

Em Arch sem swap ativa e sem configuração prévia do gerador, confira o plano de pacotes e o arquivo antes de confirmar.

```sh
./bin/crias-hubctl host-plan -game minecraft -version 1.20.1 -zram
sudo /usr/local/bin/crias-hubctl host-install -apply -game minecraft -version 1.20.1 -zram
./bin/crias-hubctl host-zram
sudo /usr/local/bin/crias-hubctl host-zram -confirm TOKEN_DA_PREVIA
```

O arquivo `/etc/systemd/zram-generator.conf.d/80-crias-hub.conf` define metade da RAM até 2048 MiB. O Hub não reinicia, não desliga swap em uso e não sobrescreve configurações locais. Após reiniciar, confira `ZramSwapMiB` em `host-tuning`. Para desfazer, use `host-zram -remove` e repita com sudo e `-confirm` usando o token da remoção. A remoção exige o conteúdo original e entra em vigor no próximo boot.

### Ajuste temporário do host

O Hub calcula uma reserva base de 10% da RAM visível, com piso de 512 MiB e teto de 1024 MiB. A folga na partida (`StartMarginMiB`) é 1/32 da RAM visível, entre 256 e 512 MiB. O teto de partida (`StartBudgetMiB`) é o menor valor entre o orçamento dos jogos e a RAM disponível menos essa folga, nunca abaixo de zero. Em 16 GiB, o orçamento é 15 GiB. Com 5600 MiB disponíveis no momento da partida, sobram até 5088 MiB para a nova instância. O perfil salvo não aumenta sozinho. Para os serviços Minecraft, o Hub consulta o systemd antes de iniciar ou reiniciar e soma as cotas das outras unidades identificadas pela conta e pelo diretório do Hub. O reinício desconta a própria unidade do cálculo das cotas. A consulta é uma fotografia do momento. Evite iniciar serviços ao mesmo tempo em terminais diferentes.

Comece com o diagnóstico. As outras linhas abaixo são prévias independentes. Use apenas a opção correspondente ao seu hardware.

```sh
./bin/crias-hubctl host-tuning
./bin/crias-hubctl host-tuning -cpu schedutil
./bin/crias-hubctl host-tuning -disk sda
./bin/crias-hubctl host-tuning -zram
```

- CPU — selecione um governador disponível em todas as políticas. Os perfis `-profile eco`, `-profile balanced` e `-profile performance` pedem powersave, schedutil e performance, respectivamente. Se faltar suporte, o Hub recusa a troca. O Hub aceita `schedutil`, `ondemand`, `powersave` ou `performance`. Prefira medir temperatura, consumo e tempo por tick antes de manter uma mudança.
- Disco — confirme o dispositivo físico que contém os mundos. O Hub propõe `bfq` para HDD, `mq-deadline` para SSD e `none` para NVMe, conforme as opções do kernel. Essas sugestões são experimentais. O ajuste afeta todo o disco escolhido. Partições, dispositivos marcados como removíveis e discos sem identificação suficiente ficam de fora.
- ZRAM — em hosts com 1 a 8 GiB sem swap, `SuggestedZramMiB` sugere metade da RAM até 2048 MiB. O comando temporário não cria dispositivos nem desliga swap. A opção `host-tuning -zram` eleva `vm.swappiness` para 100 somente se estiver abaixo disso e toda a swap ativa estiver em ZRAM.

Para aplicar, revise `Before`, `After` e `Device`. Repita exatamente as opções da prévia com privilégios administrativos e o valor de `Confirm`. Use um binário confiável. Pode combinar opções na mesma prévia. Há um único ajuste ativo por vez.

```sh
sudo /usr/local/bin/crias-hubctl host-tuning -cpu schedutil -confirm TOKEN_DA_PREVIA
sudo /usr/local/bin/crias-hubctl host-tuning -rollback
sudo /usr/local/bin/crias-hubctl host-tuning -rollback -confirm TOKEN_DA_REVERSAO
```

Com `Rollback` verdadeiro, o objetivo é voltar a `Before`. O registro em `/run/crias-hub-tuning.json` permite retomar a reversão após interrupção. Em caso de erro durante a aplicação, o Hub tenta desfazer as mudanças. Se encontrar um dispositivo substituído ou valor externo, confira o estado antes de tentar novamente. O Hub não grava esses ajustes em arquivos de inicialização. Após reiniciar a máquina, valem as políticas configuradas no sistema.

## Assistente de instâncias

Na RC6 instalada, use `hub install`. Para usar os executáveis diretamente, o exemplo abaixo cria um catálogo de laboratório separado. A conta comum deve ter acesso exclusivo à pasta do catálogo (modo 0700). Use `auto` para descontar a reserva do host ou informe um orçamento menor em MiB. Na tela de instâncias, use `o` para revisar e confirmar o ajuste de CPU e RAM e `t` para observar a telemetria.

```sh
./bin/crias-tui-next --instances "$HOME/crias-lab" setup auto
```

1. Dê um ID único ao servidor, como `aventura`. Use de 1 a 24 letras minúsculas, dígitos ou hífens, começando por uma letra.
2. Use as setas laterais para escolher entre MRPack/Modrinth, Vanilla, Fabric, Quilt, Forge e NeoForge. Informe o caminho do arquivo, um projeto como `modrinth:adrenaline` ou a versão do Minecraft para um servidor limpo. A resolução automática procura um loader estável. Para MRPack, F4 inclui ou exclui os mods opcionais de servidor.
3. Mantenha as sugestões ou pressione F3 para ajustar porta e heap. As setas verticais selecionam o campo e as horizontais alteram o valor. Enter volta à origem.
4. Pressione Enter para revisar. Confira versão, Java, memória, porta e hashes. Ajuste o JDK com `j` se disponível. Instale o Java necessário no host antes de executar o jogo. Leia a [EULA](https://aka.ms/MinecraftEULA). Se concordar, pressione `e` e Enter. Esc cancela.
5. O painel seleciona a instância publicada e exibe o endereço local e o estado parado. Pressione Enter e confirme para iniciar. Use `i` para instalar outra instância após parar as JVMs. Para reabrir apenas o painel use `live` no lugar de `setup`.

Após a confirmação, um rascunho privado em `.setup-ID.json` guarda os parâmetros editáveis até a publicação. Se a instalação for interrompida, abra o mesmo catálogo e informe novamente o ID. A origem será consultada de novo. Confira os hashes, a seleção de Java e o aceite da EULA. A retomada não aproveita downloads parciais. Se o ID já foi publicado, consulte o painel antes de tentar instalar outra cópia.

### Conta e serviço no Arch

Etapa opcional para um host novo. As instruções desta seção usam o laboratório `$HOME/crias-lab`. Se criou a instância com `hub install`, substitua `./bin/crias-tui-next --instances "$HOME/crias-lab"` por `hub mc` nas chamadas ao catálogo. Para chamar o controlador pessoal, substitua `./bin/crias-hubctl` por `hub ctl`. Mantenha o caminho absoluto da cópia administrativa nas chamadas com sudo. Pare o servidor e saia do painel antes de exportar o perfil. Substitua `aventura` pelo ID instalado e use um arquivo de perfil novo.

```sh
./bin/crias-tui-next --instances "$HOME/crias-lab" unit-profile aventura > aventura.json
./bin/crias-hubctl host-unit < aventura.json
```

Revise o usuário, o Java, os limites, os caminhos e as três definições geradas. Para aplicar, use a mesma versão verificada do controlador instalada sob controle do administrador e substitua CODIGO pelo campo `Confirm`.

```sh
sudo /usr/local/bin/crias-hubctl host-unit -confirm CODIGO < aventura.json
```

O controlador gera as definições a partir do perfil. Ele recusa destinos, contas e unidades existentes, usa sysusers e tmpfiles, instala a unidade e recarrega o systemd. A instalação deixa o serviço parado e sem inicialização automática.

Se houver uma interrupção após o registro do plano pendente, corrija a causa e repita `host-unit` com `-resume -confirm CODIGO` e o mesmo perfil. A retomada exige o marcador do administrador, o plano original, definições sem alterações e diretórios vazios. Se houver divergências, inspecione o host. Não apague mundos, contas ou definições para forçar a retomada.

### Transferir a primeira cópia

Com a instância local parada, execute como usuário comum. Escolha uma pasta privada fora do catálogo para o ZIP. O exemplo usa um cofre novo.

```sh
mkdir -m 700 "$HOME/crias-cofre"
./bin/crias-tui-next --instances "$HOME/crias-lab" archive aventura "$HOME/crias-cofre"
```

Use o nome exato do campo `name` no lugar de ARQUIVO.zip e substitua HASH pelo campo `sha256`. CODIGO continua sendo o campo `Confirm` da prévia de `host-unit`. Use somente um ZIP de origem confiável, pois ele contém código que o serviço executará. Confira o manifesto antes de importar.

```sh
./bin/crias-tui-next --instances "$HOME/crias-cofre/ARQUIVO.zip" verify-zip HASH
sudo /usr/local/bin/crias-hubctl host-deploy -sha256 HASH -confirm CODIGO < "$HOME/crias-cofre/ARQUIVO.zip"
```

O controlador lê o ZIP pela entrada padrão e confere seu hash, a integridade da árvore, o perfil, a EULA, os arquivos de partida e a configuração local com RCON e Query desligados. Reserve espaço no volume de destino para o ZIP, seu conteúdo extraído e 1 GiB de margem. A publicação troca o diretório vazio por uma cópia preparada com o proprietário do serviço. Um destino ocupado bloqueia o processo. A origem permanece intacta.

Se houver falha antes da publicação, confira se a unidade está inativa e a pasta continua vazia antes de repetir. Se os dados já estiverem presentes, inspecione a cópia. A importação é para a primeira instalação. O catálogo e o serviço têm mundos independentes e não se sincronizam. Quando o systemd informa a unidade carregada, a partida local desse ID fica bloqueada mesmo com a unidade parada. Use o painel de serviços para operar a cópia do host.

### Primeira partida supervisionada

Não execute a cópia local e a do serviço na mesma porta. Com o serviço inativo e a porta livre, use o mesmo perfil e código.

```sh
sudo /usr/local/bin/crias-hubctl host-start -confirm CODIGO < aventura.json
```

O Hub confere as definições e os parâmetros efetivos do systemd antes de solicitar a partida. Após o pedido, aguarda até cinco minutos pelo estado ativo e uma resposta ao protocolo de status do Minecraft em loopback. Mantenha `enable-status=true` para essa verificação. A resposta não comprova que um jogador consegue entrar. Em caso de demora, falha ou interrupção, o processo pode continuar ativo. Consulte o estado e os logs antes de repetir.

```sh
./bin/crias-tui-next --instances "$HOME/crias-lab" services
./bin/crias-hubctl logs minecraft@aventura recent
```

## Instalador unificado

Este fluxo cria uma pasta independente do catálogo. Execute como usuário do jogo em uma pasta privada. Escolha uma origem confiável e um destino absoluto novo. O diretório pai precisa existir, pertencer ao usuário e impedir escrita por terceiros. Para cada servidor adicional, escolha outra pasta e outra porta com `-port`.

### 1. Conferir o plano

Escolha um exemplo. A prévia consulta o host, verifica a porta e baixa a distribuição para conferir o conteúdo quando necessário. Ela não publica arquivos, executa instaladores de jogos nem instala pacotes.

```sh
./bin/crias-hubctl setup -game minecraft -version 1.21.1 -official -output "$HOME/lab-minecraft"
./bin/crias-hubctl setup -game minecraft -mrpack "$HOME/servidor.mrpack" -output "$HOME/lab-pack" -port 25566
./bin/crias-hubctl setup -game terraria -official -build 1449 -output "$HOME/lab-terraria"
```

- Confira `Server`, hashes, memória, rede e `Host.Missing`. Inventário indisponível significa que os pacotes não foram verificados. `JavaAvailable` indica se o Hub encontrou a versão exigida pelo Minecraft.
- Para um JAR vanilla ou ZIP local, substitua `-official` e eventual `-build` por `-file ARQUIVO -sha256 HASH`. Mantenha a versão do Minecraft. Para Minecraft oficial com loader, acrescente `-loader fabric`, `quilt`, `forge` ou `neoforge` para resolver a versão. O MRPack define versão e loader pelo índice. Revise os opcionais antes de usar `-include-optional`.
- No Arch, acrescente `-install-deps` já na prévia para incluir os pacotes do plano do host. A aplicação requer sudo para a transação interativa do pacman quando faltam pacotes. O Hub verifica os serviços de jogos ativos antes dessa transação. Pacotes instalados permanecem se uma etapa posterior falhar.
- Para iniciar em primeiro plano no fim, inclua `-start` desde a prévia. Minecraft começa em loopback. Terraria pode escutar em todas as interfaces. Restrinja a rede antes da partida. A senha fica em `config/serverconfig.txt`.

### 2. Confirmar e verificar

Repita o mesmo comando com os argumentos de `Next`. Para Minecraft, leia a [EULA](https://aka.ms/MinecraftEULA) e use `-accept-eula` apenas se concordar. Exemplo para a primeira prévia, substituindo CODIGO pelo campo `Confirm`.

```sh
./bin/crias-hubctl setup -game minecraft -version 1.21.1 -official -output "$HOME/lab-minecraft" -confirm CODIGO -accept-eula
```

A aplicação recalcula o plano e exige nova revisão se ele mudar. A distribuição oficial é baixada novamente nessa execução e reutilizada em memória até a instalação. O Hub publica a pasta sem substituir um destino existente. `Server.Applied` indica publicação. `Ready` indica que o inicializador validou a configuração e o comando de partida. A disponibilidade para jogadores depende do processo real.

Depois da publicação, `Next` contém os argumentos de partida para o controlador. Se a verificação falhar, preserve a pasta, corrija a causa e tente primeiro `minecraft-launch` ou `terraria-launch` sem `-exec`. Para outro erro antes da publicação, refaça a prévia. O comando cria um servidor independente. Instalação do Hub, catálogo da TUI e serviços systemd têm fluxos próprios.

## Administração de uma cópia isolada

Substitua a pasta pelo caminho absoluto da cópia do jogo. Use o usuário proprietário. Comece com os itens de consulta. Para mudanças, confira a prévia e use a cópia com o servidor parado.

```sh
./bin/crias-hubctl panel -game terraria -dir "$HOME/lab-terraria"
./bin/crias-hubctl panel -game minecraft -dir "$HOME/lab-minecraft"
```

O painel centraliza saúde, listagem, hardware, edição por chave, reversão e backup. Para Minecraft inclui voz e Chunky. A TUI de instâncias Minecraft continua disponível com `--instances PASTA live MiB`. Consulte [operações e limites](hub-offline.md) e a [matriz de cobertura](hub-paridade.md).

Em VM descartável, valide adicionalmente o controle de cada serviço, o retorno de save-on após falha e os timers após reboot. Use somente cópias dos mundos para testar a partida dos jogos depois da restauração. Nunca ative cron e timer para o mesmo destino ao mesmo tempo.

## CI manual em QEMU

Consulte [o roteiro e os logs da homologação](testing-qemu.md). Os scripts de teste só devem ser executados na infraestrutura descartável.

## Inicializador Go do Terraria em laboratório

A execução [403](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/50864049931) validou o commit d8edf37 com processos substitutos, incluindo o backup após reiniciar a VM. O inicializador abaixo foi acrescentado depois dessa execução.

Use o usuário do jogo em uma cópia isolada e parada. Confira os caminhos absolutos de worldpath e world em config/serverconfig.txt. O primeiro deve ser a pasta worlds da cópia ou Worlds em tModLoader. O segundo, se definido, deve ser um arquivo .wld nessa pasta. A prévia verifica a porta TCP, maxplayers, os diretórios e as permissões do executável. O modo explícito TERRARIA_USE_TMODLOADER no runtime.env prevalece sobre a detecção de server/tModLoader.dll.

```sh
./bin/crias-hubctl terraria-launch -dir "$HOME/lab-terraria"
```

Acrescente `-exec` para iniciar o jogo em primeiro plano. O processo assume o PID do controlador. Vanilla inicia diretamente o binário. O Hub executa server/tModLoader.dll com server/dotnet/dotnet ou /usr/share/dotnet/dotnet. Instale antes um runtime compatível com o jogo. A execução não baixa o runtime. A interface exige os nomes padrão, sem substituições SERVER_BIN e CONFIG_FILE.

O modelo [terraria.service](../terraria/terraria.service) usa diretamente /usr/local/bin/crias-hubctl. Instale o binário como root com modo 0755 nesse caminho antes de usar a unidade. Confira o usuário terraria, a pasta /opt/terraria-server e o limite de memória. Após instalar a unidade e recarregar o systemd, valide com `crias-hubctl game-service -game terraria -action check -memory 4096`. Ajuste o valor se mudar MemoryMax.

## Inicializador Go do Minecraft tradicional

O comando abaixo gera uma prévia JSON como usuário do servidor. Acrescente `-exec` para substituir o processo pelo Java. Use uma cópia parada e confira os caminhos, a porta e o heap antes de iniciar.

```sh
./bin/crias-hubctl minecraft-launch -dir "$HOME/lab-minecraft"
```

O diretório deve pertencer à conta atual e conter server.properties e os arquivos do servidor. O controlador lê as chaves conhecidas de runtime.env sem executar o arquivo. Sem configuração, assume Fabric, Minecraft 1.21, server.jar, 1024M iniciais e 2048M máximos. Configure MINECRAFT_VERSION e MINECRAFT_LOADER para o pack instalado. O OpenJDK deve ter a versão principal recomendada pelo Hub em um dos layouts reconhecidos por java-plan. JAVA_BIN personalizado não é usado. Remova JAVA_TOOL_OPTIONS, JDK_JAVA_OPTIONS e _JAVA_OPTIONS da conta do serviço. O limite efetivo de memória é reavaliado dentro do cgroup no início.

Vanilla, Fabric e Quilt usam SERVER_JAR na raiz. Forge e NeoForge priorizam o único unix_args.txt correspondente em libraries/net e aceitam user_jvm_args.txt com Java 9 ou posterior. Na ausência de unix_args.txt usam o JAR local. Arquivos com parâmetros conflitantes de memória ou continuações ambíguas são recusados. Use somente packs confiáveis. A prévia não executa o JAR e não verifica a compatibilidade de mods ou a aceitação da EULA.

O modelo [minecraft.service](../minecraft/minecraft.service) usa diretamente /usr/local/bin/crias-hubctl. Instale o binário como root com modo 0755 nesse caminho antes de usar a unidade. Confira o usuário minecraft, a pasta /opt/minecraft-server e o limite de memória. Após instalar a unidade e recarregar o systemd, valide com `crias-hubctl game-service -game minecraft -action check -memory 4096`. Ajuste o valor se mudar MemoryMax.

## Instalação local de servidores vanilla

O comando `game-install` prepara uma pasta nova com o pacote local e a configuração inicial. Execute com a conta do jogo, sem sudo. O diretório pai deve existir, pertencer a essa conta e não permitir escrita pelo grupo ou por outros. Use uma cópia confiável e confira a procedência e o SHA-256 antes de aplicar. O hash confirma a correspondência dos bytes com o valor informado. A versão Minecraft é declarada pelo operador e determina o Java recomendado.

Exemplos de prévia para o JAR de servidor Minecraft e o ZIP de servidor dedicado Terraria. Defina as variáveis com os hashes esperados em hexadecimal minúsculo. Acrescente `-apply` ao comando escolhido para instalar.

```sh
./bin/crias-hubctl game-install -game minecraft -version 1.21 -file "$HOME/server.jar" -sha256 "$MC_SHA256" -output "$HOME/lab-minecraft"
./bin/crias-hubctl game-install -game terraria -file "$HOME/terraria-server.zip" -sha256 "$TT_SHA256" -output "$HOME/lab-terraria"
```

- A prévia valida o pacote e imprime os parâmetros sem criar a pasta. A aplicação prepara uma pasta privada temporária no mesmo volume e publica sem sobrescrever. Se houver erro de sincronização após a publicação, confira o campo Applied e a pasta antes de repetir.
- Os limites são 256 MiB de entrada, 20 mil entradas e 512 MiB descompactados para os arquivos processados. Terraria usa a subárvore do executável ELF x86-64. Minecraft exige um manifesto com Main-Class. Essas verificações não garantem autenticidade ou compatibilidade com o jogo.
- Minecraft começa em 127.0.0.1 com modo online, RCON e Query desligados e eula=false. Leia a EULA e decida se deseja aceitá-la antes da primeira partida. O heap máximo inicial é metade da memória efetiva, limitado a 2048 MiB. Revise o orçamento antes de rodar servidores simultâneos.
- Terraria usa uma senha aleatória em config/serverconfig.txt, com UPnP desligado. Restrinja a rede no host antes de iniciar. Os caminhos do mundo são absolutos e precisam de ajuste ao mover a instalação.
- A opção `-port` seleciona a porta entre 1024 e 65535. Use a prévia de minecraft-launch ou terraria-launch para conferir o ambiente e a porta antes de iniciar. O instalador não baixa dependências, não inicia jogos, não habilita serviços e não importa mundos existentes.

## Download oficial de servidores vanilla

A opção `-official` substitui `-file`. Informe a versão estável exata de Minecraft ou o número da distribuição do Terraria. Estes exemplos usam pacotes testados no sandbox, sem selecionar automaticamente uma versão mais recente.

```sh
./bin/crias-hubctl game-install -game minecraft -version 1.21 -official -output "$HOME/lab-minecraft"
./bin/crias-hubctl game-install -game terraria -build 1458 -official -output "$HOME/lab-terraria"
```

A prévia baixa o pacote em memória e informa URL, SHA256 e parâmetros de instalação em JSON. Confira a origem e o hash, de preferência com uma referência independente. Repita o comando escolhido acrescentando `-sha256 HASH_CONFIRMADO -apply`. A aplicação baixa o arquivo de novo e rejeita qualquer mudança de conteúdo. Para evitar o segundo download, use o fluxo local com um arquivo já verificado. O hash da prévia confirma continuidade entre as etapas e, sozinho, não comprova a autenticidade do primeiro download.

Para Minecraft, o Hub consulta o catálogo v2 da Mojang, confere a versão e os identificadores SHA-1 publicados para os metadados e o JAR, além do tamanho do servidor. Para Terraria, o número do build compõe o endereço do ZIP em terraria.org. O Hub não segue redirecionamentos nem aceita endereços personalizados. O prazo total de rede é de quatro minutos. O fluxo mantém os limites, permissões e configurações da instalação local, inclusive a EULA desativada.

## Instalação dos loaders Minecraft

Use a conta do jogo, uma pasta nova por servidor e o OpenJDK correspondente à versão do Minecraft. Os exemplos abaixo geram prévias. O Hub baixa e examina o JAR inicial, sem executá-lo. O comando imprime a URL, as versões e o SHA-256 em JSON.

```sh
./bin/crias-hubctl game-install -game minecraft -official -version 1.21 -loader fabric -loader-version 0.16.14 -installer-version 1.0.3 -output "$HOME/lab-fabric"
./bin/crias-hubctl game-install -game minecraft -official -version 1.21 -loader quilt -loader-version 0.27.1 -installer-version 0.9.2 -output "$HOME/lab-quilt"
./bin/crias-hubctl game-install -game minecraft -official -version 1.21.1 -loader forge -loader-version 52.1.2 -output "$HOME/lab-forge"
./bin/crias-hubctl game-install -game minecraft -official -version 1.21.1 -loader neoforge -loader-version 21.1.172 -output "$HOME/lab-neoforge"
```

Para instalar, confirme a procedência do pacote e repita a linha escolhida com `-sha256 HASH_CONFIRMADO -apply`. Mantenha os mesmos parâmetros. O hash cobre apenas o JAR inicial. No Quilt, o mesmo instalador atende várias versões do loader. A aplicação executa código de terceiros com as permissões da conta do jogo. Os instaladores Java resolvem dependências pela rede segundo suas próprias regras de origem, redirecionamento e verificação. Reserve espaço para os downloads e observe os logs em stderr. O prazo do instalador Java é de 15 minutos.

- Fabric usa o [launcher oficial](https://fabricmc.net/use/server/). A primeira partida precisa de rede para obter as bibliotecas e o servidor.
- Quilt usa o [instalador oficial](https://quiltmc.org/en/install/server/), conserva server.jar e inicia por quilt-server-launch.jar.
- Forge e NeoForge usam o modo de instalação de servidor dos fornecedores. O Hub verifica o perfil do instalador, o caminho do unix_args.txt e a presença do JAR universal antes de publicar. Versões antigas com outra estrutura podem ser recusadas.

Use `minecraft-launch -dir PASTA` para revisar o resultado. A instalação cria eula=false e não inicia o jogo. Cada exemplo usa a porta padrão. Para uso simultâneo, escolha portas distintas com -port e confira o orçamento de memória total. Esses comandos preparam servidores base, sem importar modpacks ou registrar unidades systemd.

Os quatro exemplos chegaram ao aviso da EULA com Java 21 no sandbox. O Forge 47.4.28 para 1.20.1 também passou pela prévia, sem teste de partida em Java 17.

## Pacote Modrinth local para um novo servidor

Use um MRPack de origem confiável. Mods e scripts do pacote poderão executar código com as permissões do usuário do servidor. A prévia lê o índice, escolhe a versão de Minecraft e o loader, baixa o componente oficial de base e informa o que será instalado. Os mods do índice são baixados somente ao aplicar. Para Fabric e Quilt informe a versão do instalador. Para Forge, NeoForge e vanilla omita -installer-version.

```sh
./bin/crias-hubctl game-install -game minecraft -mrpack "$HOME/pack.mrpack" -installer-version 1.0.3 -output "$HOME/lab-pack-v1" -port 25565
```

Confira a origem do pacote, as versões e os campos Pack.Selected, Pack.OverridePaths, Pack.SkippedClient e Pack.SkippedOptional. Para aplicar, repita o comando com os valores revisados de Pack.SHA256 em -pack-sha256 e de SHA256 em -sha256, mais -apply. Mantenha os mesmos parâmetros nas duas etapas. O segundo hash cobre o JAR oficial inicial, não os downloads posteriores do instalador Java. O arquivo .crias-pack.json registra a seleção na pasta publicada.

- O índice v1 deve declarar Minecraft e no máximo um loader suportado. O instalador usa os arquivos declarados pelo autor, sem buscar dependências extras fora do índice. Arquivos opcionais de servidor exigem -include-optional. Arquivos marcados como incompatíveis com servidor e a árvore client-overrides não são instalados.
- Downloads do índice exigem HTTPS em cdn.modrinth.com/data/ ou nos caminhos de arquivos de mediafilez.forgecdn.net e edge.forgecdn.net, tamanho declarado e SHA-512. O limite é de 256 MiB por arquivo e 8 GiB para a seleção. O MRPack local também tem limite de 256 MiB.
- A camada server-overrides tem prioridade sobre overrides. São aceitas pastas de conteúdo como mods, config, defaultconfigs, kubejs e scripts. Caminhos não suportados, arquivos de controle na raiz, mundos e colisões com downloads são recusados. Um arquivo incluído diretamente em overrides não possui classificação automática de compatibilidade com o servidor.
- Para testar uma atualização, use uma pasta nova e outra porta. O comando preserva a instalação anterior, sem migrar dados, trocar o servidor ativo ou cadastrar perfis. Faça backup antes de testar a migração de mundos.

### MRPack no gerenciador local em Go

Use `install-native` e `update-native` com Vanilla, Fabric, Quilt, Forge ou NeoForge. Vanilla e Fabric usam `server.jar`. Para Forge e NeoForge, o Hub usa o arquivo `unix_args.txt` da versão declarada no índice e verifica o JAR universal. Se houver arquivos de argumentos duplicados ou opções de memória conflitantes, o Hub interrompe a operação. O menu e a linha de comando usam o instalador Go. O instalador Arch também chama o Hub Go. Execute sem sudo e com o servidor parado. Use apenas pacotes confiáveis, pois a atualização executa os mods com as permissões do usuário do jogo.

No painel `live`, use **i** para instalar ou **u** para atualizar. A prévia baixa e valida o JAR inicial sem executar o instalador. Confira os dois hashes, a versão e o destino. O painel usa o instalador Fabric 1.0.3 ou Quilt 0.9.2 e deixa downloads opcionais de fora. Use **e** para aceitar a EULA se concordar, **Enter** para confirmar ou **Esc** para cancelar a revisão. Se a verificação falhar, o Hub interrompe a operação sem recorrer ao instalador externo.

Somente dentro de `crias-tui-next --instances`, `install` e `update` são aliases de `install-native` e `update-native`. A sintaxe posicional antiga foi desativada. Para outros instaladores compatíveis ou para incluir opcionais, use os parâmetros na linha de comando. Faça a prévia com `game-install` acima para cada versão. Os exemplos a seguir usam o catálogo da RC6 instalada e exigem o atalho `hub`. No exemplo Fabric, defina PACK com o caminho do arquivo, HASH_PACK com Pack.SHA256 e HASH_BASE com SHA256. Mantenha a mesma seleção de opcionais e versão do instalador. Para Vanilla, Forge e NeoForge, omita -installer-version tanto na prévia quanto na aplicação. Use -accept-eula apenas se concordar com a EULA do Minecraft.

```bash
hub profile alpha > alpha.json
hub mc install-native -mrpack "$PACK" -pack-sha256 "$HASH_PACK" -sha256 "$HASH_BASE" -installer-version 1.0.3 -accept-eula alpha.json
hub versions alpha
```

Para atualizar, confira o campo current em `versions` e defina ATUAL com esse valor. Revise o novo arquivo e atualize PACK e os dois hashes antes de executar.

```bash
hub mc update-native -mrpack "$PACK" -pack-sha256 "$HASH_PACK" -sha256 "$HASH_BASE" -installer-version 1.0.3 -accept-eula -confirm "$ATUAL" alpha
```

Na revisão de uma atualização na TUI, pressione `d` para comparar versões, Java recomendado, configurações e JARs. Use as setas ou PgUp/PgDown para navegar e Esc para voltar. A comparação usa caminho e SHA-512 dos JARs. Uma renomeação só é indicada quando o conteúdo é idêntico e existe um par único entre os JARs removidos e adicionados. Se nome e conteúdo mudarem juntos, confira a remoção e a adição separadamente. Para configurações externas cujo conteúdo depende de download, a confirmação de conflitos ocorre durante o preparo. A estimativa de pico inclui backup, nova geração, arquivos preservados e cópias temporárias. O Hub usa a base e as bibliotecas atuais como referência. Quando a pasta temporária está em outro volume, a tela separa as duas estimativas. Deixe margem para variações do instalador, crescimento do mundo e blocos do sistema de arquivos. Antes de copiar uma geração, o Hub compara o tamanho lógico dos arquivos com o espaço disponível no destino.

O Hub prepara o pacote, cria um backup e copia o mundo, server.properties, operadores, lista de acesso e banimentos para teste. A nova geração recebe os mods e scripts do pacote novo. JARs antigos e mods avulsos ficam no backup.

Para `config/`, `defaultconfigs/`, `serverconfig/` e `kubejs/config/`, a atualização nativa compara cada arquivo local com o original da instalação e com a versão nova antes de iniciar a JVM de teste.

- Se o arquivo local está intacto, o Hub aplica a mudança ou remoção do pacote.
- Se apenas você editou ou excluiu o arquivo, a alteração local permanece. Arquivos locais adicionais e arquivos personalizados retirados pelo pacote também permanecem.
- Se o pacote traz conteúdo novo que diverge da edição ou exclusão local, o Hub interrompe a atualização e mostra até cinco caminhos em conflito. Guarde a edição à parte, restaure o padrão anterior ou adote o arquivo novo na instância parada e repita a atualização. Reaplique depois os ajustes compatíveis. Para uma colisão entre dois arquivos recém-criados, mover o arquivo local para fora da instância também resolve.
- Na primeira atualização de uma instalação sem registro dos padrões originais, os arquivos locais existentes têm prioridade. Revise possíveis configurações antigas. O Hub registra os padrões do novo pacote para as atualizações seguintes.

Antes de publicar a nova geração, o Hub relê a geração ativa e o backup de retorno e compara os dois com o registro de integridade do backup. Isso acrescenta duas leituras completas. Mantenha o servidor parado e evite edições externas até o fim. Se a verificação falhar, investigue a alteração antes de tentar de novo. Um encerramento abrupto pode deixar cópias sem referência no disco. Ao reabrir, o Hub usa a geração indicada no registro e não promove essas cópias automaticamente.

A reversão restaura os arquivos e o registro dos padrões da geração anterior. A geração anterior permanece ativa se o teste falhar. Após sucesso, para voltar ao backup anterior, consulte novamente `hub versions alpha` e use `hub rollback alpha "$NOVA_GERACAO"`. A reversão recupera o estado anterior à atualização e descarta da geração ativa o progresso posterior.


#### Limpeza após interrupções

Com a instância parada e a sessão interativa fechada, use `hub clean-temp alpha` para listar pastas temporárias. Confira `Paths` e só então execute `hub clean-temp alpha "$CODIGO"` com o valor de `Confirmation`. A segunda chamada recalcula a lista e os hashes. Mudanças exigem uma nova prévia. Se houver interrupção durante a remoção, repita a consulta.

A limpeza se limita a diretórios privados `.copy-<número>` de `data` e `backups` da instância cadastrada. Reserve esse padrão de nome ao Hub. Gerações completas sem referência podem conter mundos recuperáveis e permanecem no disco. O comando não varre o diretório temporário global nem remove diretórios de JVMs de teste.

#### Quilt, Forge e NeoForge locais

Para Minecraft 1.20.1 com Forge 47.4.28, instale o OpenJDK 17 e confirme que o perfil seleciona essa versão. Com Java automático, confira também o Java no PATH. O instalador exige um JDK reconhecido no layout do sistema. Para Minecraft 1.21.1, use Java 21. Execute `hub doctor alpha` antes da primeira sessão local.

Para Quilt, use a mesma versão do instalador nas duas etapas, por exemplo `-installer-version 0.9.2` para o pacote de teste Minecraft 1.21 com Quilt Loader 0.27.1. O gerenciador confere a biblioteca da versão declarada no índice, o servidor e o launcher. A JVM inicia `quilt-server-launch.jar`. Se o launcher estiver ausente ou corrompido, a inicialização é interrompida para evitar abrir o mundo em Vanilla.

#### Unidades systemd por instância

Use `hub mc unit alpha` para revisar a unidade da geração selecionada. O painel também prepara lotes mistos em `provision/`. O catálogo de provisionamento registra o carregador em `unitLoader`, por exemplo `forge:1.20.1:47.4.28`. Os perfis antigos sem identificação nativa continuam usando o launcher original `server.jar`.

| Perfil | Inicialização pelo systemd |
| --- | --- |
| Vanilla e Fabric | `-jar server.jar nogui` |
| Quilt | `-jar quilt-server-launch.jar nogui` |
| Forge | `@libraries/net/minecraftforge/forge/<minecraft>-<forge>/unix_args.txt nogui` |
| NeoForge | `@libraries/net/neoforged/neoforge/<neoforge>/unix_args.txt nogui` |

A unidade usa a memória do perfil e ignora o arquivo opcional `user_jvm_args.txt`. Confira opções adicionais antes de migrar uma JVM local. O diagnóstico verifica os arquivos na área privada. As condições da unidade exigem os arquivos no diretório de serviço. O Hub verifica a versão do Java dos perfis com loader no host. O controle por D-Bus compara o comando esperado com o registrado no host antes de iniciar ou reiniciar.

Após atualizar ou reverter, revise a sincronização das unidades e confira a versão dos arquivos do jogo no host. Provisionar gera arquivos em uma área privada. Não instala serviços nem transfere mundos, mods ou bibliotecas para `/srv/crias/minecraft/<id>`. A validação do serviço em execução requer um host com systemd.
