# Hub de instâncias em Go · prévia local Linux AMD64

O executável inclui catálogo, importação, backup, restauração, planejamento e supervisão local. Use uma conta de teste comum sem sudo. Java continua necessário para jogar. O painel e os comandos de instâncias instalam MRPack em Go. A distribuição não inclui Python, jogos, Java ou o instalador externo. O repositório mantém scripts de validação e o instalador legado.

## Instalar e atualizar o próprio Hub em Go

Na pasta extraída e com uma conta comum, confira o SHA-256 do binário por uma fonte confiável. O manifesto local detecta corrupção, mas não autentica o pacote. Substitua HASH pelo valor confirmado.

```bash
chmod +x crias-hubctl
./crias-hubctl install -file ./crias-tui-next -sha256 HASH
./crias-hubctl status
~/.local/bin/crias-tui-next --version
```

Se já copiou manualmente um binário C03 para esse destino, use `./crias-hubctl adopt -sha256 HASH_ATUAL` com o hash da versão instalada. Links externos são recusados. Para isolar um teste, acrescente `-prefix "$HOME/hub-lab"` a cada comando do gerenciador.

Na pasta da nova versão, compare e depois ative. A comparação usa o conteúdo. Commits não indicam ordem cronológica, portanto confira a revisão antes de trocar.

```bash
./crias-hubctl check -file ./crias-tui-next -sha256 NOVO_HASH
./crias-hubctl update -file ./crias-tui-next -sha256 NOVO_HASH
```

Para desfazer, execute `./crias-hubctl rollback`. A troca vale na próxima abertura. O gerenciador mantém as imagens em ~/.local/bin/.crias-hub e alterna entre a atual e a anterior. Não há limpeza automática. O rollback recupera uma imagem ativa danificada se o link de controle e a imagem anterior estiverem íntegros.

Para uma prévia publicada hub-test, substitua `-file ./crias-tui-next -sha256 NOVO_HASH` por `-release COMMIT_COMPLETO -sha256 HASH_DO_TAR_GZ`. Para o mesmo pacote offline, acrescente `-file ./pacote.tar.gz`. O gerenciador verifica o manifesto interno, a origem e a revisão do executável. Aceita builds Go Linux AMD64 com metadados Git de árvore limpa. O gerenciador é portátil e separado do Hub. Guarde-o para recuperação.

Este fluxo não altera serviços, jogos, o menu legado nem pacotes do sistema. A preparação administrativa do host ainda usa os scripts legados. Para compilar o gerenciador na pasta crias-hub, use `CGO_ENABLED=0 go build -trimpath -mod=readonly ./cmd/crias-hubctl`.

## Preparar o host e conferir o pacote administrativo

Use uma conta comum. Os comandos abaixo não instalam pacotes nem iniciam serviços.

```bash
./crias-hubctl host-plan -game minecraft -version 1.20.1 -monitor
./crias-hubctl host-plan -game terraria -tmodloader
./crias-hubctl arch-check
```

O plano em JSON lista os nomes previstos pelo instalador Arch legado. Adicione -ssh ou -tailscale se desejar. O campo Missing compara nomes exatos com pacman -Qq. Um valor null significa inventário indisponível. A lista não confirma versões, pacotes equivalentes nem disponibilidade no repositório. External indica ferramentas externas que precisam de conferência separada. A seleção de Java segue a versão estável do Minecraft e não considera exceções de um modpack.

A consulta arch-check usa checkupdates ou, na ausência dele, o banco local do pacman. Uma falha de consulta não autoriza uma atualização. Nenhuma atualização do sistema é aplicada.

Para preparar o ZIP administrativo slim oficial, obtenha seu SHA-256 por uma fonte confiável e substitua HASH. Este ZIP é diferente da prévia Go.

```bash
./crias-hubctl admin-stage -file ./crias-server-slim.zip -sha256 HASH -output "$HOME/crias-preparo"
```

A preparação aceita um ZIP de raiz plana com até 4096 entradas e 128 MiB compactados ou expandidos. Valida os arquivos obrigatórios e usa /bin/bash -n para conferir a sintaxe dos scripts sem executá-los. O diretório final recebe o nome do hash apenas após a validação e nunca substitui outro. A cópia privada serve para inspeção. Não a execute como root. A ativação em /opt e /usr/local, a configuração dos serviços e o provisionamento completo continuam sob responsabilidade dos scripts administrativos.

## Dependências Arch em VM descartável

O comando experimental `host-install -apply` altera pacotes reais. Valide primeiro em uma VM Arch atualizada, em janela de manutenção, com um binário de origem conferida. Use as mesmas opções em host-plan e host-install. O segundo comando requer administrador e a confirmação do pacman.

```bash
./crias-hubctl host-plan -game minecraft -version 1.20.1 -monitor
sudo ./crias-hubctl host-install -apply -game minecraft -version 1.20.1 -monitor
```

O instalador consulta pacman -Qq, resolve os nomes ausentes com -Sp e consulta as unidades de sistema minecraft, terraria e suas instâncias @ antes de chamar -S --needed. Se a consulta falhar, o processo interrompe a instalação. O bloqueio verifica um instante, sem impedir partidas posteriores ou detectar processos Java avulsos. Mantenha os jogos parados até concluir. A ferramenta repete o inventário após instalar. Não sincroniza bases, não atualiza a distribuição, não instala mrpack-install e não habilita serviços. Pacotes alterados não são revertidos por admin-rollback.

No CI principal, a entrada manual validate_hub_install vem desligada. Selecione-a com create_release desligada. O modo dedicado executa apenas a seleção de escopo e a VM descartável. Consulte [o roteiro](hub-arch.md) e o artefato qemu-arch-logs. O cenário exige ao menos um pacote ausente, verifica o bloqueio com uma unidade temporária, instala as dependências e compara o inventário após uma segunda execução. A aprovação automática do pacman fica restrita ao roteiro da VM.

## Instalação administrativa em uma raiz privada

Para ensaiar a instalação ou atualização do conjunto administrativo, use o ZIP slim e uma pasta exclusiva. Substitua HASH pelo SHA-256 confirmado por uma fonte confiável.

```bash
chmod +x crias-hubctl
raiz="$HOME/crias-lab"
./crias-hubctl admin-apply -root "$raiz" -game minecraft -file ./crias-server-slim.zip -sha256 HASH
./crias-hubctl admin-status -root "$raiz"
```

A opção -game seleciona o setup-cron.sh de minecraft ou terraria. A imagem contém os dois gerenciadores, bibliotecas, menu, atualizador e fontes. Repita admin-apply com o próximo ZIP e seu hash. Se necessário, use `./crias-hubctl admin-rollback -root "$raiz"`. A reversão verifica a imagem anterior e funciona sem o ZIP original. Reaplicar a mesma imagem íntegra preserva a anterior.

O link current aponta para a árvore completa com opt/crias-server e usr/local. O comando admin-status confere nomes, permissões e conteúdo. Se uma atualização for interrompida, consulte o estado e repita a operação. Imagens antigas, diretórios .txn- interrompidos e cópias danificadas ficam em .crias-admin, sem limpeza automática. Reserve espaço para o histórico.

A raiz é um ensaio de implantação, sem isolamento de processos. Não execute os scripts da imagem contra o host. Eles ainda podem referenciar caminhos absolutos de produção. A troca não modifica /opt ou /usr/local do sistema, não importa configurações externas e não instala pacotes ou serviços. O processo recusa execução como root.

## Preparar várias instâncias Minecraft em Go

Na pasta da prévia, use uma conta comum e um destino novo cujo diretório pai pertença ao usuário. O exemplo reserva 4096 MiB para os limites combinados, 300% de CPU (três núcleos) e declara 4096 MiB livres em disco.

```bash
chmod +x crias-hubctl
./crias-hubctl provision -output "$HOME/crias-preview" -memory 4096 -cpu 300 -disk 4096 alpha.json beta.json
systemd-analyze verify "$HOME"/crias-preview/etc/systemd/system/*.service
systemd-sysusers --dry-run --root="$HOME/crias-preview"
```

O comando considera todas as instâncias simultâneas e verifica conflitos TCP e UDP entre os arquivos informados. Os orçamentos são declarados pelo operador. O limite de disco exige no mínimo 1024 MiB livres e não estima o tamanho do modpack. Não há consulta de portas ocupadas por outros processos.

A prévia inclui a unidade systemd, a conta sysusers, as regras tmpfiles e as configurações de jogo e voz por instância. Os backups ficam reservados a root. Jogo e voz usam loopback. RCON e Query ficam desligados. O arquivo de voz só se aplica ao mod compatível. O modelo usa o Java do perfil e o [launcher da instância](hub-arch.md#unidades-systemd-por-instância). Sem metadados de loader usa server.jar. Não instala mods nem aceita a EULA.

A saída é uma árvore privada para revisão. Nenhuma conta é criada e nenhuma unidade é ativada. Não copie a árvore inteira sobre o sistema. A instalação definitiva ainda exige definir proprietários dos arquivos de jogo e validar o servidor real. Use outro destino para uma nova prévia.

## Identificação do Java pelo MRPack

Na pasta extraída, use uma conta comum. As consultas leem o índice e os metadados locais sem baixar arquivos ou executar o Java.

```bash
chmod +x crias-hubctl
./crias-hubctl java-plan
./crias-hubctl java-plan -file mini.mrpack
./crias-hubctl java-plan -version 1.21.1
./crias-hubctl host-plan -game minecraft -mrpack mini.mrpack
```

Available lista as instalações reconhecidas nos caminhos OpenJDK do Arch e Debian amd64. DefaultPath e DefaultMajor descrevem o Java do PATH. Recommended segue a regra do instalador para a versão de Minecraft lida em dependencies.minecraft. O valor zero indica ausência de recomendação. Suggested é nulo se nenhum caminho fixo tiver a versão correspondente. A estimativa não inspeciona as exigências individuais de mods e carregadores. host-plan aceita -mrpack apenas para consulta. Para instalar pacotes do sistema, revise a versão e use -version separadamente.

No painel, pressione **i** para criar uma instância. A revisão pré-seleciona a versão recomendada quando instalada em um caminho reconhecido. Use **j** nessa tela para alternar entre ela e PATH. Se não houver correspondência, confira a indicação antes de aceitar. **Esc** cancela. **e** na tela de revisão continua reservado ao EULA.

Na atualização por **u**, a tela mostra a recomendação e preserva o Java do perfil existente. Para mudar, cancele, ajuste o perfil com **e** no painel principal e revise o pacote novamente. Instalações por JSON preservam a escolha explícita ou o padrão anterior. Não há instalação automática de Java.

## Dependências administrativas remanescentes

O painel local e o planejamento de Java são escritos em Go. O fluxo de instalação de modpacks usa Go e o servidor usa Java. A preparação administrativa do ZIP slim chama /bin/bash -n para validar os scripts legados de menu, atualização, gerenciamento de jogos e cron que ainda integram a distribuição. O provisionamento integral do host continua dependente desses scripts. Os comandos do Arch e as consultas a systemctl usam executáveis do sistema diretamente.

## Java por instância

Com as JVMs locais paradas, abra **e** no painel live, selecione Java com Tab e use Ctrl+U para limpar. Digite a seleção, pressione Enter para revisar e novamente para salvar. A alteração vale no próximo início. Para uma prévia já provisionada, use **y** para revisar e sincronizar a unidade. **f** verifica o perfil local e **w** verifica a área provisionada.

| Campo no painel | Campos opcionais no JSON | Executável |
|---|---|---|
| 0 | Omitidos | PATH na sessão local e /usr/bin/java na unidade |
| 17 | `"JavaMajor": 17` | /usr/lib/jvm/java-17-openjdk/bin/java |
| 21 | `"JavaMajor": 21` | /usr/lib/jvm/java-21-openjdk/bin/java |
| 21-deb | `"JavaMajor": 21, "JavaLayout": "debian-amd64"` | /usr/lib/jvm/java-21-openjdk-amd64/bin/java |

Versões aceitas pelo seletor incluem 8, 16, 17, 21 e 25. O sufixo -deb escolhe o layout Debian amd64. A disponibilidade depende das instalações do host. Escolha a versão compatível com o carregador e os mods. O Hub não baixa JDKs nem altera o padrão global. Caminhos arbitrários não são aceitos.

Ao fixar uma versão, o Hub verifica os metadados do Java antes de iniciar localmente ou chamar o instalador de modpacks. Se o executável estiver ausente ou a versão divergir, corrija o perfil ou instale o JDK. JAVA_HOME e PATH são ajustados somente nos processos filhos. A unidade gerada usa o caminho absoluto escolhido. A sincronização em laboratório não atualiza serviços já instalados no sistema.

## Aplicar e ampliar o conjunto em uma raiz privada

Use uma pasta nova ou vazia e uma conta comum. Estes comandos registram primeiro alpha e depois acrescentam beta.

```bash
area="$HOME/crias-frota"
./crias-hubctl provision-apply -output "$area" -memory 4096 -cpu 300 -disk 4096 alpha.json
./crias-hubctl provision-apply -output "$area" -memory 4096 -cpu 300 -disk 4096 alpha.json beta.json
```

A aplicação aceita apenas acréscimos. Inclua todos os JSON anteriores sem alterar seus valores. O bloqueio da pasta serializa as aplicações e o registro .fleet.json só é atualizado ao concluir. Em caso de interrupção, repita o mesmo plano para completar os arquivos pendentes. O comando recusa conteúdo divergente nas novas configurações. Não remova .fleet-pending.json para forçar uma mudança. Arquivos temporários .fleet-write- podem ficar após uma interrupção abrupta.

A repetição preserva mundos, configurações e backups existentes. O registro descreve o plano original. Ele não verifica se as portas foram modificadas manualmente depois. A pasta é exclusiva do operador, sem outros escritores. O comando não instala serviços no host nem cria usuários reais. Aplique somente em laboratório e não inicie servidores nessa árvore durante uma operação pendente.

## Provisionar pelo painel

Abra `./crias-tui-next --instances "$dados" live 4096` em uma área com servidores cadastrados. O valor 4096 define o orçamento de memória em MiB. Pare as JVMs da sessão e pressione **n**. O painel calcula a capacidade para todas as instâncias em paralelo, mesmo no modo exclusivo. Use ↑ e ↓ para conferir IDs, portas, limites totais e quais configurações serão mantidas ou acrescentadas.

**Enter** aplica o conjunto inteiro em `provision/` dentro da área. **Esc** cancela. A revisão não cria a pasta. Se o plano ou o registro mudar antes da confirmação, revise novamente. Após uma interrupção, reabra a mesma área e repita **n** com o mesmo cadastro. A tela indica quando há uma aplicação pendente.

A operação gera arquivos de configuração. Não transfere mundos, instala jogos ou ativa serviços. Um plano já registrado não comprova a integridade dos arquivos editados fora do Hub. Use **y** para conferir as configurações já provisionadas. Não apague o registro existente.

## Conferir, reparar e sincronizar perfis

Com as JVMs locais paradas, pressione **y** no painel. Confira as alterações de perfil e os arquivos com ↑ e ↓. **Enter** confirma o conjunto inteiro. **Esc** cancela. O Hub compara o conteúdo dos arquivos gerados com o último cadastro e o perfil desejado. Arquivos ausentes podem ser recriados. Uma edição manual diferente das duas versões bloqueia o conjunto. Guarde uma cópia da edição e revise o conflito antes de prosseguir.

No terminal, use a mesma raiz do provision-apply. Para o painel, a raiz é a subpasta provision/ da área local. Substitua TOKEN pelo valor retornado na revisão.

```bash
./crias-hubctl provision-check -output "$area"
./crias-hubctl provision-sync -output "$area" -memory 4096 -cpu 300 -disk 4096 alpha.json beta.json
./crias-hubctl provision-sync -output "$area" -memory 4096 -cpu 300 -disk 4096 -confirm TOKEN alpha.json beta.json
```

A consulta provision-check usa o registro já provisionado e imprime JSON. Missing lista ausências, Update lista arquivos a atualizar, Changes detalha o perfil e Conflicts identifica edições manuais. Conflitos retornam erro. A revisão provision-sync exige o mesmo conjunto de IDs e mundos. Resolva alterações de perfis antes de acrescentar instâncias com n. Se houver alterações e inclusões simultâneas, sincronize primeiro pelo terminal com os JSON dos IDs anteriores.

Cada arquivo é publicado por troca atômica. Uma interrupção pode deixar parte do plano aplicada. O registro .fleet-sync.json permite retomar com os mesmos perfis e nova confirmação. Mantenha a pasta privada, sem outros escritores, e não inicie serviços até concluir. O diagnóstico da sincronização cobre o conteúdo e as permissões dos arquivos gerados. Não verifica arquivos extras, integridade dos mundos ou estado do systemd.

## Diagnóstico da área provisionada

No painel live, pare as JVMs locais e pressione **w**. Navegue com ↑ e ↓ e volte com Esc. Para consultar a mesma área pelo terminal, use a raiz criada por provision-apply ou a subpasta provision/ criada pelo painel.

```bash
./crias-hubctl provision-doctor -output "$area"
./crias-hubctl provision-doctor -output "$area" -version 1.20.1
```

O comando imprime JSON. Errors indica pendências e produz saída diferente de zero. Warnings identifica avisos. Runtimes mostra o caminho, a versão esperada e a detectada por instância. JavaMajor no resumo vale zero se as versões detectadas diferirem. A opção -version define a referência para perfis sem Java fixado. Um perfil explícito tem prioridade. A comparação lê o arquivo release do Java sem executar o binário. O diagnóstico verifica os arquivos do launcher na pasta privada. Sua ausência é esperada em uma prévia sem jogo.

A consulta tenta abrir e fechar as portas de jogo TCP e voz UDP em 127.0.0.1. A porta TCP ocupada gera erro. A voz é opcional e gera aviso. RCON e Query constam como desativados no modelo gerado. A consulta não reserva portas, não testa conectividade externa e não inicia serviços. Os números vêm do cadastro, inclusive quando existem edições manuais divergentes.

A aplicação e a sincronização exigem diretórios privados 0700 e arquivos gerados 0600 pertencentes à conta atual. Links simbólicos e arquivos com múltiplos links físicos são recusados. A lista Unsafe indica caminhos a conferir. O Hub não altera permissões automaticamente. Verifique a propriedade e o caminho indicado antes de fazer ajustes pontuais. Não aplique mudanças recursivas nos mundos e backups.

## Escopo do CI

Em pushes e PRs comuns que só alteram README.md ou Markdown em docs/, o CI mantém os contratos shell e a conferência de links e dispensa os jobs do Hub, VM Arch, contêiner Arch, migração de releases e matriz Java. Se houver também mudanças apenas em crias-hub/, mantém o Hub e a VM. Outros caminhos mantêm a cobertura de integração. Execuções manuais, tags, publicações e histórico indisponível preservam a validação completa. Os filtros do Discord são independentes.

## Experimente sem iniciar um servidor

Na pasta extraída, execute os comandos no mesmo terminal.

```bash
sha256sum -c SHA256SUMS
chmod +x crias-tui-next
./crias-tui-next --instances-demo
```

A demonstração e --catalog REGISTRO simulam as operações. Para importar os exemplos de dados sem JVM, use uma pasta exclusiva.

```bash
dados=$(mktemp -d)
./crias-tui-next --instances "$dados" import alpha.json exemplos/alpha
./crias-tui-next --instances "$dados" import beta.json exemplos/beta
./crias-tui-next --catalog "$dados/registry.json"
```

## Servidores reais

Use outra pasta para o teste real. O mini.mrpack contém apenas o índice da versão 1.20.1 e uma configuração de prova. O download do servidor acontece durante a instalação. Use Java 21 como no ensaio. Os comandos abaixo pressupõem que você aceita o EULA do Minecraft. Faça a [prévia de cada pacote](hub-arch.md#mrpack-no-gerenciador-local-em-go) e defina HASH_PACK e HASH_BASE com os dois hashes conferidos.

```bash
area=$(mktemp -d)
./crias-tui-next --instances "$area" install -mrpack mini.mrpack -pack-sha256 "$HASH_PACK" -sha256 "$HASH_BASE" -accept-eula alpha.json
./crias-tui-next --instances "$area" install -mrpack mini.mrpack -pack-sha256 "$HASH_PACK" -sha256 "$HASH_BASE" -accept-eula beta.json
./crias-tui-next --instances "$area" live 4096
```

A área temporária é descartável. Para persistir, escolha uma pasta privada 0700 fora de /tmp e guarde o caminho. Não reutilize a instalação de produção. Registros schema 1 da versão anterior podem ser abertos após encerrar o painel antigo. Teste sempre em uma cópia completa.

Use terminal de pelo menos 64×17. Confira o título CONTROLE REAL. Selecione com ↑ ↓ e use Enter duas vezes para iniciar, parar ou trocar. Esc cancela a confirmação. A tecla m alterna entre execução exclusiva e simultânea. A tecla b propõe um backup da instância selecionada, inclusive com a JVM local ativa. Para sair, q e Enter se houver processos ativos. O encerramento aguarda as JVMs. Durante a operação, aguarde o resultado antes de outra ação. Os números são MiB reservados. A CPU e a RAM total são limites de planejamento. Xmx é aplicado na JVM.

## Console e recuperação

A sessão de texto é uma alternativa à tela interativa. Feche a tela antes de abrir outra sessão na mesma pasta.

```bash
./crias-tui-next --instances "$area" session 4096
```

Envie um comando por linha. start alpha inicia em modo exclusivo. start beta solicita gravação e parada de alpha antes da troca. parallel alpha mantém beta. status consulta processos locais. console beta list envia um comando ao servidor. logs beta lê as últimas 8192 posições em bytes do log. stop beta solicita gravação e saída. quit encerra os restantes. Em falha ao iniciar o destino, o controlador tenta voltar ao anterior quando confirma que não há processos conflitantes.

Com a sessão encerrada, execute os comandos necessários. Substitua TOKEN pelo identificador retornado pelo backup.

```bash
./crias-tui-next --instances "$area" list
./crias-tui-next --instances "$area" path alpha
./crias-tui-next --instances "$area" backup alpha
./crias-tui-next --instances "$area" restore alpha TOKEN
./crias-tui-next --instances "$area" unit alpha
```

A restauração valida o hash antes de publicar uma nova geração e preserva a anterior. Backups são cópias completas no mesmo volume. Mantenha também cópias externas. A remoção de gerações registradas exige prune com confirmação. Arquivos órfãos ficam fora da limpeza. O comando unit imprime uma proposta para contas e caminhos provisionados à parte. Não instala serviços.

## Limites de segurança e validação

Use somente arquivos e pacotes confiáveis, sem outros escritores. Todos os processos locais compartilham a conta e permissões do operador. O lock coordena as ferramentas da mesma área. Não há sandbox para mods. O endereço de jogo é 127.0.0.1 com RCON e Query desativados. Configure voz e portas de mods separadamente. Para importar servidor preparado, confira as propriedades simples, o mundo, o arquivo eula.txt e o suporte a java -jar server.jar nogui. Outras formas de inicialização de loaders ainda precisam de validação. O teste de prontidão procura Done no log e conexão TCP. Não comprova autenticação de jogadores.

A sessão funciona em primeiro plano. Não dependa dela para recuperação automática após reboot, encerramento forçado ou desconexão SSH. Se faltar confirmação de parada, confira as JVMs e portas. Para recuperar os commits, use git bundle verify Instancias.bundle em clone com b613a6953061788b1e72af2a485762b420dfaa3e e busque refs/heads/feat/instances-lab no bundle.

## Painel de instâncias em Go

No modo live, use **c** na instância ativa para digitar um comando. Enter revisa o destino e outro Enter envia. Esc cancela. Use **l** para consultar os últimos 8192 bytes do log, ↑ e ↓ para rolar e End para acompanhar. Com todas as instâncias paradas, use **r** para selecionar um backup e confirmar a restauração.

Para acrescentar beta a uma área que já contém alpha, abra uma sessão com a proposta abaixo e pressione **i**. Confira o ID e confirme com Enter. O painel verifica o pacote e a distribuição antes da instalação em Go. Use um ID livre. A instalação requer acesso à rede e herda o proxy e os certificados do ambiente. Sem --accept-eula, aceite a EULA na revisão com **e** se concordar.

```bash
./crias-tui-next --instances "$area" live 4096 beta.json mini.mrpack
```

Use **s** para consultar a unidade selecionada ou, fora da sessão, execute `./crias-tui-next --instances "$area" services`. A consulta é somente leitura e requer acesso ao barramento de sistema do systemd. O controle local das JVMs continua independente.

## Controle opcional de serviços já provisionados

O comando service usa o D-Bus do sistema e as permissões da conta atual. Não executa sudo, não cria contas, não copia mundos e não habilita inicialização automática. O nome da unidade é global no host. Duas áreas com o mesmo ID apontam para o mesmo serviço. Reserve IDs únicos no host. Não execute a JVM local e a unidade com as mesmas portas.

Por exemplo, para uma unidade já instalada pelo administrador com usuário e grupo mc-alpha e diretório /srv/crias/minecraft/alpha, escolha apenas a operação desejada.

```bash
./crias-tui-next --instances "$area" services
./crias-tui-next --instances "$area" service start alpha --confirm minecraft@alpha.service
./crias-tui-next --instances "$area" service restart alpha --confirm minecraft@alpha.service
./crias-tui-next --instances "$area" service stop alpha --confirm minecraft@alpha.service
```

Para conferir uma unidade sem iniciar a JVM, use `./crias-hubctl service-check alpha.json` ou pressione **c** na tela de serviços. O comando compara o perfil informado com as propriedades carregadas pelo systemd. O painel usa o perfil do cadastro local. A consulta não instala arquivos nem habilita serviços.

Iniciar e reiniciar repetem a conferência imediatamente antes do pedido. Além da identidade, o Hub exige Type=simple, NoNewPrivileges=yes, ProtectSystem=strict, limites MemoryMax e CPUQuotaPerSecUSec compatíveis e um único ExecStart com o caminho Java e os argumentos previstos. Uma propriedade indisponível ou NeedDaemonReload ativo impede essas duas operações. Revise a unidade e os arquivos de sobreposição antes de recarregar o gerenciador. Para parar uma JVM divergente, a identidade continua obrigatória, mas a política de inicialização não é exigida.

O teste cobre a configuração carregada. Ele não inspeciona o conteúdo do JAR, não comprova a versão efetiva de /usr/bin/java e não impede edições concorrentes depois da consulta. Use provision-doctor para revisar a imagem local separadamente.

Restart também pode iniciar uma unidade parada. O Hub verifica identidade, estado de carregamento, conta, grupo e diretório. Solicita o trabalho sem substituir operações conflitantes, aguarda o resultado por até 150 segundos e consulta o estado final. Se interrompido, consulte services antes de repetir. O processo pode continuar no systemd. O estado active/running não garante que o Minecraft terminou de carregar.

O modelo emitido por unit inclui limites de CPU e memória e permite habilitação externa para multi-user.target. Exige uma instalação independente, com permissões, EULA, mundo e portas revisados pelo administrador. Backups e restaurações da área local não abrangem esse diretório. A compatibilidade das restrições com cada modpack e a inicialização após reboot ainda precisam de teste em host real.

## Retomar a gestão após reiniciar o host

Com a área persistente já cadastrada, execute `./crias-tui-next --instances "$area" host`. A abertura consulta todas as unidades cadastradas em lote. O painel exibe o estado observado no systemd e não inicia servidores por conta própria. Não há restauração de sessões JVM locais ou de PIDs. Um serviço só volta automaticamente com o host se tiver sido provisionado e habilitado externamente.

Use ↑ e ↓ para selecionar, **s** para atualizar, **a** para iniciar, **p** para parar e **r** para reiniciar. Confira o nome completo da unidade e confirme com Enter. Esc cancela ou sai do painel. A tela mostra a última consulta, sem atualização periódica. Ao confirmar, o Hub consulta novamente o catálogo e cancela a operação se detectar uma alteração. Após uma falha de consulta, use **s** antes de tentar outra ação.

Em live, **s** abre a mesma tela e Esc volta ao controle local. Pare as JVMs locais da sessão antes de controlar serviços. Em hosts com /run/systemd/system, o início local exige consulta à unidade correspondente para evitar sobreposição. O orçamento e o modo exclusivo de live só cobrem JVMs locais. Não há coordenação entre catálogos independentes ou com operadores externos.

## Perfis, atualização e retorno de versão local

Para preparar um perfil, use `./crias-tui-next --instances "$area" profile gamma > gamma.json` fora da área. Revise o arquivo antes de usar install. As portas propostas evitam as já cadastradas na área. O comando não reserva portas, não configura mods de voz e não cria contas no host.

Encerre a sessão local. Faça uma cópia externa e reserve espaço para a instalação temporária, o backup completo e a nova geração. Use apenas pacotes confiáveis e compatíveis com o mundo. A atualização executa código do pacote com as permissões do operador. Para um modpack diferente, prefira instalar outro ID.

```bash
./crias-tui-next --instances "$area" versions alpha
./crias-tui-next --instances "$area" update -mrpack novo.mrpack -pack-sha256 "$HASH_PACK" -sha256 "$HASH_BASE" -confirm GERACAO_ATUAL -accept-eula alpha
```

Revise os hashes do novo pacote antes de atualizar. Substitua GERACAO_ATUAL pelo campo current exibido na consulta. Use a opção de aceite somente se concordar com o EULA. O Hub instala o pacote em área temporária, cria um backup e copia o mundo, server.properties, operadores, permissões de entrada e banimentos. Se o pacote já trouxer uma pasta que conflite com o mundo existente, a operação para. Configurações próprias de mods fora desses caminhos ficam na versão anterior. Revise-as antes de reabrir o servidor aos jogadores.

O teste exige Java, inicialização pelo launcher do perfil, indicação Done, conexão TCP, encerramento bem-sucedido e level.dat não vazio. Só então o Hub publica uma nova geração. Uma falha de inicialização mantém a anterior selecionada. O teste não comprova compatibilidade de todos os mods, itens ou dimensões.

Para desfazer a última atualização use **v** em live, ou consulte versions novamente e execute `./crias-tui-next --instances "$area" rollback alpha --confirm NOVA_GERACAO`. O retorno recupera também o mundo anterior, inclusive o progresso da época do backup. A geração substituída continua no disco. Para outros backups use restore com o token correspondente. Backups antigos sem metadados podem retornar sem identificação do pacote. O leitor anterior usa validação estrita e pode rejeitar os novos campos do registro. Guarde uma cópia da área antes de migrar.

## Gerenciar MRPack pelo terminal interativo

Abra `./crias-tui-next --instances "$area" live 4096` em uma área privada, inclusive vazia. Use caminhos absolutos ou relativos à pasta onde iniciou o Hub, sem aspas. A tecla Esc cancela antes de confirmar. Use pacotes confiáveis e mantenha um backup externo.

- **i** inicia o cadastro. Digite o ID, pressione Enter e informe o caminho do MRPack. O Hub gera um perfil com portas disponíveis no catálogo. Se você passou um perfil e pacote na linha de comando, **i** abre aquela proposta.
- **h** mostra nome, versão declarada, versão de Minecraft, geração, hash disponível e contagem de backups. Dados importados podem não incluir a identificação do pacote.
- **u** prepara uma atualização da instância selecionada. Pare as JVMs locais, informe o MRPack e confira o destino e o SHA-256. A atualização testa o servidor com uma cópia do mundo.
- Na revisão interativa, **e** alterna o aceite do EULA do Minecraft, inicialmente desmarcado. Enter confirma. O painel exige aceite nas duas operações. A revisão baixa a distribuição inicial e mostra os dois hashes antes da confirmação.
- **v** propõe retornar ao backup anterior à atualização, incluindo o mundo. Confirme com Enter somente se deseja retornar ao progresso daquela cópia.

O instalador verifica novamente o hash antes de executar o pacote. Uma versão declarada igual não garante conteúdo idêntico. Compare também o SHA-256.

## Recursos por instância

Em live, pressione **t** para alternar entre portas e limites planejados ou CPU e memória observadas. A coleta inicia desligada e usa o pulso de um segundo do painel. A CPU mede o intervalo entre duas leituras válidas do processo em Linux AMD64. 100% representa um núcleo lógico. O uso pode superar 100%. RSS mede a memória residente de toda a JVM em MiB, inclusive memória fora do heap. Um traço indica ausência de amostra. Ações demoradas pausam a coleta. A visão inclui apenas processos iniciados pela sessão local.

Em session, envie **metrics** para receber JSON por ID com PID, RSSBytes e CPUPercent. Aguarde ao menos um segundo entre leituras. A primeira porcentagem é null. Processos encerrados ou sem dados disponíveis ficam fora da resposta. Não há envio externo.

Com as JVMs locais paradas, pressione **d** para medir o espaço da instância selecionada. Para detalhes por cópia, fora da sessão, execute `./crias-tui-next --instances "$area" storage alpha`. O inventário informa bytes lógicos dos arquivos registrados na geração atual, nas anteriores e nos backups. O tipo rollback identifica a cópia usada para retorno. O levantamento não considera blocos físicos, logs externos ou pastas órfãs. Ele só percorre as pastas sob demanda e não apaga arquivos.

## Retenção manual por instância

Pare as JVMs, encerre o painel, mantenha uma cópia externa e evite outros escritores ou montagens na área. A política vale para uma execução. Por exemplo, para manter os três backups mais recentes com ordem conhecida e as duas últimas gerações anteriores de alpha, consulte primeiro a prévia.

```bash
./crias-tui-next --instances "$area" prune alpha 3 2
```

Ambas as quantidades precisam ser positivas. A geração ativa, a cópia reservada para rollback e backups antigos sem ordem registrada ficam protegidos. A proteção pode manter mais cópias do que o limite indicado. A lista remove contém os alvos. logicalBytes soma os tamanhos lógicos, e o espaço efetivamente liberado depende do sistema de arquivos. Se a lista estiver vazia, não há confirmação.

Para excluir permanentemente os itens revisados, substitua CODIGO pelo valor confirmation da prévia e repita os mesmos parâmetros.

```bash
./crias-tui-next --instances "$area" prune alpha 3 2 --confirm CODIGO
```

O Hub recalcula o plano, valida os hashes dos backups e recusa alterações nos alvos ou no registro da instância. A leitura pode demorar em mundos grandes. A publicação do catálogo precede a exclusão física. Uma interrupção pode deixar pastas órfãs. Não há agendamento ou remoção automática. A ordenação de backups passa a ser gravada nesta versão. Guarde uma cópia completa antes de migrar, pois leitores anteriores podem rejeitar o campo novo.

## Editar perfil e revisar retenção no painel

Na lista local de live, pare todas as JVMs e selecione a instância. As teclas abaixo valem na lista local. No painel systemd, **p** continua sendo o comando de parada.

- **e** abre o perfil. Use ↑ e ↓ ou Tab para trocar de campo. Ctrl+U limpa o campo. Enter apresenta as alterações. Confira antes de pressionar Enter novamente para salvar. Esc descarta a edição.
- O nome aceita até 32 caracteres entre letras sem acento, números, espaço, ponto, hífen e sublinhado. O heap mínimo é 512 MiB. A reserva de RAM deve exceder o heap em pelo menos 512 MiB. O heap controla o Xmx da próxima JVM local. RAM e CPU são parâmetros de planejamento e do modelo de unidade. Perfis acima do orçamento da sessão podem impedir a inicialização. O editor não modifica serviços instalados, portas, ID ou mundo.
- **p** abre a retenção. Os valores iniciais sugerem manter três backups e duas gerações anteriores. Ajuste as quantidades e pressione Enter para calcular a prévia. Percorra os alvos com ↑ e ↓. Esc cancela. A remoção permanente exige digitar EXCLUIR em maiúsculas e pressionar Enter. O Hub recalcula a prévia antes de excluir. A política vale somente para essa execução.

## Histórico local e alertas por JVM

Na lista de live, ative a coleta com **t**, selecione uma instância em execução e pressione **g**. Esc volta à lista sem interromper a coleta. Cada gráfico mostra até 60 leituras da JVM, da mais antiga à mais recente, com valor atual, média das amostras válidas e pico. A altura máxima representa o orçamento do perfil. Valores superiores continuam visíveis nos números. O ponto indica que a CPU ainda não tinha uma segunda leitura. RSS usa o orçamento de RAM total, não o heap.

Os indicadores !CPU, !RAM e !CPU+RAM aparecem após três leituras consecutivas a partir de 90% do respectivo orçamento. Cada alerta é retirado abaixo de 80%. Uma pausa superior a três segundos reinicia a contagem. São avisos locais, sem parada automática ou envio externo.

O histórico fica em memória e é descartado ao desligar a coleta, perder a leitura do processo ou encerrar a JVM. No modo session, cada comando metrics coleta uma amostra. Use history alpha para consultar as leituras de alpha em JSON sem produzir outra amostra. O intervalo depende de quando metrics é executado.

## Opções de jogo e diagnóstico

Na lista local de live, pare as JVMs e use **j** para editar server.properties. Tab ou as setas mudam de campo e Ctrl+U apaga o valor. Enter revisa, outro Enter cria um backup completo e grava o arquivo por substituição atômica. Esc descarta a edição. Confira o espaço livre antes de salvar. Se o arquivo mudar desde a leitura, reabra o editor. Evite outros escritores.

| Campo | Faixa aceita pelo editor |
|---|---|
| max-players | 1 a 1000 |
| view-distance | 3 a 32 chunks |
| simulation-distance | 3 a 32 chunks |
| difficulty | peaceful, easy, normal ou hard |

Campos ausentes precisam ser preenchidos. Chaves duplicadas ou ambíguas entre as quatro opções impedem a edição. Os demais campos, comentários e quebras de linha são preservados. A confirmação mostra o token do backup. Para desfazer, use restore com esse token. A restauração completa também retorna o mundo ao momento do backup.

Use **f** para consultar o diagnóstico ou, fora da sessão, execute `./crias-tui-next --instances "$area" diagnose alpha`. Cada item JSON contém Name e Issue. Issue vazio significa que a verificação passou. A consulta testa o Java escolhido pelo perfil, a abertura do JAR como ZIP, EULA, perfil e rede, opções aceitas pelo editor, disponibilidade momentânea da porta TCP em loopback e pelo menos 1 GiB livre. Uma opção ausente pode ter padrão válido no Minecraft e ainda gerar um aviso do editor. A consulta não inicializa a JVM e não valida compatibilidade entre mods e JVM.

## Escopo de consolidação do C03

A inspeção estática nesta rodada encontrou no código Go de execução chamadas diretas a java e ao fallback systemctl em internal/metrics/services.go. As ações locais de instâncias usam Go. A presença do executável por si só não substitui o provisionamento do host.

| Área do repositório | Scripts .sh | Responsabilidades ainda presentes |
|---|---:|---|
| Raiz | 4 | Bootstrap, instalação, atualização e painel legado |
| shared/lib | 14 | Configuração, downloads, backups, agendamento e ajustes |
| minecraft | 7 | Instalação, operação, cron, voz e mcrcon |
| terraria | 5 | Instalação, operação e cron |
| tests | 63 | Validação e regressão |

A contagem mede arquivos rastreados, não percentual de migração. A próxima auditoria deve comparar os fluxos de backup agendado e restauração externa, provisionamento do host, integração de voz e Terraria antes de retirar os scripts correspondentes.

## Exportação e recuperação em outra área

Encerre a sessão local e pare a JVM antes de copiar. Use somente pastas confiáveis, privadas, sem outros escritores, links ou montagens internas. Para sobreviver à perda do disco, escolha um destino em outro dispositivo e confira se ele está montado. O Hub aceita também outra pasta no mesmo volume. O diretório pai deve existir e a pasta final precisa ser nova. Reserve espaço para uma cópia completa.

```bash
copia=/mnt/backup/alpha-001
./crias-tui-next --instances "$area" export alpha "$copia"
```

Para exportar um backup específico em vez da geração ativa, acrescente o token depois de "$copia". A exportação usa o perfil atual do catálogo e a identificação do pacote associada à cópia, quando disponível. O formato crias-instance-v1 contém manifest.json e data. Não leva as demais instâncias, o histórico nem o conjunto de backups. Não aplica compressão ou criptografia. Os dados podem incluir logs, endereços e segredos de configuração.

Guarde o SHA-256 exibido pelo comando em um local separado e confiável. O Hub confere o manifesto com esse valor e compara os arquivos com o resumo registrado. A verificação dispensa o catálogo de origem. O hash permite detectar alterações, mas não autentica o autor do pacote. Ao mover a pasta, preserve a estrutura e os bits de execução dos arquivos.

```bash
./crias-tui-next --instances "$copia" verify SHA256_GUARDADO
./crias-tui-next --instances "$nova_area" recover "$copia" SHA256_GUARDADO
./crias-tui-next --instances "$nova_area" diagnose alpha
```

Defina nova_area como uma pasta privada fora da cópia, e substitua SHA256_GUARDADO pelo valor original. O Hub recusa um ID ocupado e só registra a geração após conferir o conteúdo copiado. Recover não inicia o servidor. Confira portas e permissões antes de abrir a nova sessão. O formato de diretório é independente dos arquivos zstd da rotina Bash legada.

## Matriz de validação C03

| Fluxo | Evidência local | Validação pendente |
|---|---|---|
| Exportação e recuperação | Instância isolada, arquivo adulterado, recusa de sobrescrita e retorno da JVM | Segundo dispositivo físico e interrupção de energia |
| Gestão de instâncias | Terminal, perfil, retenção, métricas e Minecraft 1.20.1 | Pack Forge completo, inclusive portas de voz |
| Serviços | Modelo de unidade e testes com respostas simuladas | Permissões, ciclo real e reboot em Linux com systemd |
| Backup em execução | Cópia local coordenada com a JVM e temporizador de sessão | Forge, jogadores conectados e arquivos legados |
| Instalação e atualização do host | Inventário de dependências | Migração do bootstrap e recuperação de falhas no host |

## Backup com a JVM local ligada

Na tela live, use **b** e Enter. No modo session, envie `backup alpha`. O Hub coordena a cópia com a JVM iniciada pela própria sessão. Solicita save-off, espera confirmação, envia save-all flush e aguarda a gravação antes de copiar. Depois solicita save-on mesmo em caso de erro ou cancelamento normal. Só registra a cópia após confirmar a retomada. Se o servidor já indicar que o salvamento estava desativado, a operação é recusada para preservar o estado anterior.

O reconhecimento depende das respostas padrão em inglês do Minecraft 1.20.1 no log da thread do servidor. O tempo limite da operação online é de três minutos, com até 15 segundos adicionais para confirmar save-on. Uma interrupção forçada do processo ou travamento pode impedir a retomada. Se houver aviso sobre save-on, confira imediatamente o console e o log e reative o salvamento antes de prosseguir. Não envie comandos de salvamento por outro canal durante a cópia.

A JVM continua atendendo jogadores. A pausa de gravação do mundo não bloqueia todas as escritas de plugins, mods ou dados de jogadores. A cópia pode falhar com arquivos em alteração. Para migrar servidores ou para garantir uma cópia a frio, pare a instância. A exportação externa continua separada e exige sessão encerrada.

## Agendamento local em session

Com `./crias-tui-next --instances "$area" session 4096`, envie os comandos abaixo em momentos distintos.

| Comando | Resultado |
|---|---|
| start alpha | Inicia a JVM |
| schedule alpha 30m | Programa a primeira cópia para daqui a 30 minutos |
| schedules | Mostra próximo horário, último token e falha, quando houver |
| schedule alpha off | Cancela os próximos disparos |

O intervalo aceito vai de 1m a 168h. Cada JVM tem seu próprio agendamento. O próximo prazo começa após o sucesso da cópia anterior. Os trabalhos são sequenciais. Em caso de falha, o agendamento afetado fica pausado e o erro é registrado em stderr. Consulte schedules e configure novamente após corrigir a causa. O horário zero indica pausa. Encerrar a JVM ou a sessão descarta o agendamento temporário criado por schedule.

Cada disparo grava uma cópia local completa. A verificação de espaço estima o tamanho dos arquivos e exige mais 1 GiB livre. Essa estimativa não garante espaço em sistemas com quotas ou outras escritas. A retenção continua manual. Não há cron, serviço em segundo plano ou exclusão automática.

## Política de backup por instância

Na lista de live, selecione a instância e pressione **a**. Use Ctrl+U para limpar o campo, digite o intervalo ou off, pressione Enter para revisar e Enter novamente para salvar. Esc cancela. A política começa desligada. A tela mostra a configuração salva e, com a JVM gerenciada em execução, o próximo horário ou uma falha.

Em session, use `policy alpha 30m` para gravar ou reativar o intervalo e `policy alpha off` para apagá-lo. Esses comandos funcionam também com a instância parada. Consulte o campo backupPolicy em versions fora da sessão. O comando schedules mostra os temporizadores das JVMs ativas. O comando schedule continua temporário e substitui a política somente até o encerramento da JVM.

O catálogo guarda o intervalo e a pausa após falha. O prazo recomeça quando o Hub confirma a inicialização da JVM ou quando a política é salva novamente. Não há execução retroativa, início automático da JVM ou cópia enquanto o Hub estiver fechado. No painel, uma operação em curso ou confirmação pendente pode adiar o disparo. Os comandos ficam bloqueados durante a cópia. Se houver falha, verifique o salvamento e o disco antes de confirmar o intervalo novamente. Uma falha na gravação do próprio catálogo pode impedir que a pausa persista.

A exportação portátil não transfere políticas para uma nova instalação. Faça uma cópia da área antes de migrar, pois versões anteriores podem rejeitar o novo campo. A retenção permanece manual.

## ZIP externo e retenção manual

Feche a sessão e use uma pasta privada já existente, de propriedade da conta atual, com permissões 0700, fora da área de instâncias. Use uma pasta diferente para cada catálogo. A retenção agrupa os arquivos pelo ID da instância. Se dois catálogos usarem o mesmo ID e a mesma pasta, as cópias entrarão na mesma política.

```bash
destino=/mnt/backup/crias
./crias-tui-next --instances "$area" archive alpha "$destino"
```

Para compactar um backup registrado, acrescente o token depois do destino. O comando gera um arquivo ID-SHA256.crias.zip e retorna nome, SHA-256 do ZIP, tamanho em bytes e horário UTC. Guarde o SHA-256 em local confiável separado. A compactação usa ZIP Deflate em Go, sem criptografia. Os arquivos podem conter segredos. O formato não importa arquivos zstd do mecanismo Bash.

A exportação cria uma cópia temporária completa no destino, compacta, relê e verifica antes de publicar. Verificação, retenção e recuperação também precisam de espaço para descompactar uma instância por vez em TMPDIR. A recuperação grava outra cópia na área final. Só abra arquivos confiáveis. Substitua NOME e SHA256 pelos valores retornados e defina nova_area fora do destino.

```bash
./crias-tui-next --instances "$destino/NOME" verify-zip SHA256
./crias-tui-next --instances "$nova_area" recover-zip "$destino/NOME" SHA256
./crias-tui-next --instances "$nova_area" diagnose alpha
```

Para manter as três exportações mais recentes de alpha, consulte a prévia. A ordem usa a data de exportação do manifesto, inclusive quando a origem era um backup antigo. Evite escritores externos durante a operação.

```bash
./crias-tui-next --instances "$destino" prune-zip alpha 3
```

Confira kept, remove e bytes. A prévia verifica os ZIPs reconhecidos da instância, inclusive os que serão mantidos. Arquivos renomeados fora do padrão ficam de fora. O mínimo é um ZIP. Nenhuma política de exclusão automática é aplicada. A proteção de rollback do catálogo local não é transferida para os ZIPs. Mova cópias que deseja preservar indefinidamente para outra pasta.

Para excluir permanentemente os itens da prévia, repita o comando com `--confirm CODIGO` usando o valor confirmation. Se a seleção mudar, refaça a prévia. Em caso de interrupção da remoção, alguns arquivos podem já ter sido excluídos. O bloqueio da pasta coordena apenas operações do Hub.

### Logs administrativos pelo Hub em Go

```sh
./crias-hubctl logs minecraft recent
./crias-hubctl logs terraria boot
./crias-hubctl logs minecraft@alpha alerts
./crias-tui-next --instances "$area" logs alpha follow
```

O controlador aceita os dois serviços tradicionais e unidades Minecraft por ID. O comando de instâncias exige cadastro local e libera o bloqueio antes da leitura. O modo padrão é recent (150 mensagens). boot limita às últimas 200 da inicialização atual. alerts procura avisos, erros, exceções, falta de memória e falhas de início nas últimas 400 mensagens visíveis. follow começa com 80 e acompanha até Ctrl+C.

No painel host ou na tela de serviços da sessão live, use **l** para recentes, **e** para alertas e **b** para o boot. As setas rolam e Esc volta aos serviços. Repita a tecla para atualizar. O painel conserva os últimos 32 KiB e corta linhas na largura do terminal. Use a CLI para linhas completas. Consultas finitas têm limite de 15 segundos e a leitura rejeita linhas de 1 MiB ou mais.

O Hub chama /usr/bin/journalctl diretamente com as permissões do usuário. Sem acesso ao journal, a ausência de alertas não comprova saúde. A consulta não lê logs das JVMs locais nem remove segredos das mensagens. Os gerenciadores Bash continuam disponíveis para instalações anteriores.

### Console Minecraft local em Go

Para um servidor administrado separadamente com `server-ip=127.0.0.1`, execute como proprietário da pasta e de server.properties. Confira o diretório absoluto e a porta RCON exclusiva daquela instância. Use uma máquina local confiável. RCON transmite a senha em texto claro e não autentica o servidor.

```sh
# Com o servidor parado, somente se precisar ativar RCON
./crias-hubctl setup-console -dir /srv/crias/minecraft/alpha -port 25575 -apply
# Após iniciar o servidor pelo gerenciador habitual
./crias-hubctl console -dir /srv/crias/minecraft/alpha -port 25575
```

O preparo exige a porta já configurada (padrão 25575) e diferente da porta do jogo. Mantém a senha existente ou gera 32 bytes aleatórios em hexadecimal. A troca do arquivo é atômica e o novo arquivo usa modo 0600. Proteja previamente arquivos com senha já definida. Use senha ASCII sem espaços ou escapes. O comando não verifica se a JVM está parada e não reinicia serviços. Não mude o endereço de um servidor público para usar esse recurso, pois isso impediria o acesso externo dos jogadores. As sessões locais gerenciadas por live e session continuam exigindo RCON desligado.

Em um terminal interativo, digite list, time query daytime ou save-all flush. Use sair ou Ctrl+D para fechar. Cada comando abre uma conexão com prazo de 15 segundos, sem repetição automática. Após três erros consecutivos o console fecha. Se a resposta se perder, confira o estado antes de repetir uma ação. O cliente mostra o primeiro pacote e avisa sobre possível corte a partir de 4096 bytes. Não requer mcrcon. Os scripts antigos de administração e backup continuam com suas dependências próprias.

### Backup de mundo Minecraft com o servidor ativo

Use o RCON local configurado acima e um diretório de destino privado (0700) fora do servidor, pertencente ao mesmo usuário. Os exemplos usam o perfil alpha. Confirme que a porta pertence à JVM correta. O protocolo RCON não identifica a pasta da JVM. Reserve senha e porta exclusivas por instância. Não sobreponha o agendamento ao cron legado.

```sh
./crias-hubctl backup -dir /srv/crias/minecraft/alpha -port 25575 -output /var/backups/crias/minecraft/alpha -keep 7
./crias-hubctl backup-resume -dir /srv/crias/minecraft/alpha -port 25575
```

O primeiro comando faz uma cópia imediata. Para repetir no mesmo processo, acrescente `-every 6h`. O intervalo começa quando a cópia termina e aceita no mínimo 1 minuto. O processo termina ao receber sinal ou encontrar um erro. Não instala serviço, timer nem cron. A retenção aceita de 1 a 365 cópias (padrão 7) por caminho do servidor e nome de mundo. O destino deve suportar hard links.

O Hub bloqueia operações concorrentes de backup no diretório, registra a pausa em disco, envia save-off e save-all flush, copia o mundo e tenta save-on mesmo se a cópia falhar. As confirmações esperadas são as do Minecraft Java 1.20.1 em inglês. Uma pausa preexistente reconhecida é preservada. Não use outro administrador de salvamento simultaneamente. O limite cooperativo da etapa de cópia é de cinco minutos. Cada comando RCON tem prazo de 15 segundos. Mods que gravam fora do ciclo de salvamento podem exigir cópia com o jogo parado.

Depois de uma queda abrupta, com o servidor acessível e a mesma porta, execute backup-resume imediatamente. O próximo backup também verifica a pendência antes de começar. Sem processo em execução, o salvamento pode ficar pausado até a recuperação. Um arquivo temporário .crias-part-* pode restar após SIGKILL. Confira se não existe cópia em andamento antes de removê-lo.

O ZIP sem compressão inclui level-name e suas pastas irmãs com sufixos _nether e _the_end, quando existentes. Não inclui session.lock, mods instalados fora do mundo nem server.properties. Links são recusados. O Hub relê o ZIP para validar os CRCs depois da retomada, grava o SHA-256 no final do nome e só então publica e aplica retenção. Se uma cópia antiga selecionada para remoção tiver sido alterada, a limpeza para e a nova cópia continua disponível. Para restaurar, confira o hash e extraia em pasta vazia para revisão com o servidor parado. Este formato contém só os mundos e é distinto do arquivo portátil de instância.

### Timers opcionais por instância

```sh
./crias-hubctl backup-timers -output "$HOME/timers-revisao" -minutes 360 -keep 7 alpha.json beta.json
```

Gera um serviço e um timer por perfil em uma pasta nova. Não instala, habilita nem remove tarefas. O intervalo pode ir de 1 a 10080 minutos. O primeiro disparo ocorre após a ativação do timer e os próximos contam a partir do término do serviço. A unidade exige a JVM ativa e usa o usuário da instância. ExecStopPost tenta retomar o salvamento após o encerramento. Um desligamento do host ainda pode exigir backup-resume.

O destino gerenciado pelo systemd é /var/lib/crias-backups/ID, privado e gravável pelo usuário do jogo. O diretório anterior /var/backups/crias/minecraft/ID pertence ao root e permanece separado. Preserve também uma cópia fora do alcance do usuário do jogo. A retenção não migra arquivos antigos.

Antes da futura ativação no host, confira os perfis, a JVM, o RCON local, as permissões, o binário confiável em /usr/local/bin/crias-hubctl e a ausência de outro agendamento. As unidades devem ficar sob controle do root. Habilite apenas o timer correspondente quando o cron antigo já estiver desativado. No painel de serviços host ou live, use **v** para consultar timer, serviço e caminho previsto. **s** atualiza e **Esc** volta. A consulta é somente leitura.

### Restauração assistida em pasta nova

```sh
./crias-hubctl backup-restore -file "$zip" -world world -sha256 "$hash" -output "$HOME/mundo-revisao"
./crias-hubctl backup-restore -file "$zip" -world world -sha256 "$hash" -output "$HOME/mundo-revisao" -apply
```

Use o SHA-256 registrado na criação da cópia. A primeira chamada valida o ZIP de mundo sem compressão, os CRCs, os caminhos e a presença de level.dat. Mostra número de arquivos e bytes. A segunda repete a verificação e publica uma pasta nova por renomeação atômica. O diretório pai deve pertencer ao usuário e não permitir escrita de terceiros. Reserve espaço temporário para o ZIP e os dados extraídos. Mesmo uma pasta vazia já existente é recusada. Nenhum servidor é parado ou substituído. Confira o mundo em uma instância isolada antes de decidir a troca.


### Dependências administrativas após a migração

O Hub Go consulta e controla as unidades de instâncias por D-Bus. RCON, cópia e restauração de mundos usam Go. A consulta do journal ainda chama journalctl e a telemetria pode consultar systemctl. A instalação de pacotes Arch depende do pacman. O servidor precisa de Java. Somente o instalador Bash legado ainda usa mrpack-install.

A imagem administrativa de compatibilidade ainda inclui crias-tui.sh, crias-update.sh, os gerenciadores de Minecraft e Terraria, utilitários de cron e bibliotecas compartilhadas. O preparo do ZIP em admin-stage e admin-apply chama /bin/bash com -n, sem executar os scripts, para recusar sintaxe inválida. Mantenha o Bash enquanto essa imagem ou os gerenciadores legados estiverem em uso. O controle de serviços Go não depende desse preparo.

### Distribuição nativa do Hub para Linux AMD64

O arquivo hub-native.zip contém apenas bin/crias-hubctl e bin/crias-tui-next. O controlador compilado com a tag hub_native exclui a preparação da imagem de scripts. A variante de compatibilidade também pode instalar o ZIP nativo. Nenhuma das operações native-* precisa de Bash, Git, Go ou rede no destino. Os recursos de jogos mantêm as dependências descritas acima.

Use uma conta sem sudo, uma pasta própria e o SHA-256 do ZIP obtido de fonte confiável. A verificação de hash não autentica o distribuidor. Só use pacotes confiáveis, pois o preparo executa os dois binários para testar a inicialização. Para iniciar com o ZIP avulso, verifique a origem antes de extrair os binários em uma pasta nova. Em extratores que perdem permissões, restaure o modo 0700 nos dois arquivos. A partir dessa pasta, com o ZIP original acessível e seu hash em HASH, use os comandos abaixo.

```sh
raiz="$HOME/crias-hub"
./bin/crias-hubctl native-install -root "$raiz" -file ../hub-native.zip -sha256 "$HASH"
"$raiz/native/bin/crias-hubctl" native-status -root "$raiz"
"$raiz/native/bin/crias-tui-next" --version
```

Para atualizar com outro ZIP já verificado e, se necessário, voltar à versão anterior, use os comandos separadamente.

```sh
"$raiz/native/bin/crias-hubctl" native-update -root "$raiz" -file "$novo_zip" -sha256 "$novo_hash"
"$raiz/native/bin/crias-hubctl" native-rollback -root "$raiz"
```

O link native aponta para uma geração completa em .crias-native. A troca vale para as próximas execuções. Processos abertos mantêm a versão original. Preserve uma cópia externa do controlador para recuperar a instalação se o próprio binário ativo for danificado. Os comandos install e update antigos continuam gerenciando apenas o painel em outro destino. O link current da imagem administrativa legada não é alterado. Nenhuma operação native-* instala serviços, remove scripts existentes ou migra mundos.

Para empacotar em uma máquina de desenvolvimento, compile ambos a partir do mesmo commit Git limpo no diretório crias-hub e use uma pasta de saída própria fora do checkout.

```sh
CGO_ENABLED=0 go build -trimpath -buildvcs=true -o "$dir/crias-tui-next" ./cmd/crias-tui-next
CGO_ENABLED=0 go build -tags hub_native -trimpath -buildvcs=true -o "$dir/crias-hubctl" ./cmd/crias-hubctl
"$dir/crias-hubctl" native-pack -dir "$dir" -output "$dir/hub-native.zip"
```

### Consultas administrativas sem Bash

Use caminhos absolutos de propriedade do usuário do jogo, sem sudo. Os exemplos abaixo leem a configuração existente e não alteram serviços ou firewall.

```sh
./crias-hubctl service-status minecraft@alpha
./crias-hubctl service-status terraria
./crias-hubctl health -game minecraft -dir "$mc"
./crias-hubctl health -game minecraft -dir "$mc" -rcon 25575
./crias-hubctl health -game terraria -dir "$tt"
./crias-hubctl chunky -dir "$mc" -port 25575 -watch 10
./crias-hubctl voice-status -dir "$mc"
./crias-hubctl files -game minecraft -dir "$mc" -area world
./crias-hubctl files -game terraria -dir "$tt" -area mods
```

service-status aceita minecraft, minecraft@ID ou terraria. O JSON indica o estado informado pelo systemd. Uma consulta bem-sucedida pode mostrar uma unidade inativa ou ausente.

health lê server.properties ou config/serverconfig.txt e verifica as tabelas TCP do Linux em /proc/net. Uma porta em escuta não identifica o jogo nem garante acesso externo. Com -rcon, o Hub também envia list por loopback e descarta a lista de jogadores. Use a porta exclusiva da instância. O comando chunky consulta chunky progress uma vez por padrão. Com -watch, use 5, 10, 15, 20, 30 ou 60 segundos. Ctrl+C encerra o monitor. Três falhas consecutivas de comunicação também o encerram. A resposta textual vem do servidor e pode indicar comando desconhecido.

voice-status lê a configuração de Simple Voice Chat e verifica a presença de um JAR pelo nome e da porta UDP local. O valor -1 utiliza a porta do jogo. Confirme compatibilidade e conectividade no cliente. files lista até 10000 entradas diretas em root, mods, world, config, backups ou logs. Links e arquivos especiais são omitidos. A área backups é a subpasta do servidor, independente do destino externo dos timers. A listagem não exibe conteúdo de arquivos.

O inventário de cobertura está em [Paridade administrativa](hub-paridade.md).

### Edição revisada e reversível de configurações

Execute sem sudo como proprietário de uma instalação independente, com o jogo parado. O controlador não verifica a parada e não reinicia o jogo. Evite edições simultâneas externas. Na área gerenciada por --instances, use o editor do painel para manter o cadastro e as gerações coerentes. Para uma imagem gerenciada por provision-sync, ajuste o perfil de origem antes da sincronização. Uma edição direta pode ser detectada como conflito.

A primeira chamada mostra a proposta em JSON. Copie Confirm para a segunda chamada, mantendo os demais argumentos. A resposta aplicada fornece Undo. A restauração exige nova prévia e o novo código de confirmação.

```sh
./crias-hubctl config-set -dir "$mc" -target voice -key port -value 24456
./crias-hubctl config-set -dir "$mc" -target voice -key port -value 24456 -confirm "$codigo"
./crias-hubctl config-undo -dir "$mc" -target voice -undo "$referencia"
./crias-hubctl config-undo -dir "$mc" -target voice -undo "$referencia" -confirm "$codigo_reversao"
```

| Alvo | Arquivo existente | Chaves |
|---|---|---|
| minecraft | server.properties | max-players (1–1000), view-distance e simulation-distance (3–32), difficulty (peaceful, easy, normal ou hard) |
| voice | config/voicechat/voicechat-server.properties | port (1024–65535), max_voice_distance e whisper_distance (inteiros de 1 a 1024) |
| terraria | config/serverconfig.txt | maxplayers (1–255), npcstream (0–100) |

Use uma porta de voz exclusiva em cada servidor. O Hub verifica o jogo, Query ativo e sockets UDP locais durante o ajuste. Portas reservadas por instâncias paradas podem não aparecer. A reversão recupera o arquivo anterior byte a byte e não reserva portas. Confira a rede antes de iniciar. Nenhuma regra de firewall é modificada.

A gravação substitui o arquivo por renomeação atômica com modo 0600 e preserva uma cópia em .crias-config na raiz do jogo. Essa pasta pode conter senhas antigas. Não a compartilhe. A retenção dessas cópias é manual. Alterações externas invalidam a referência de retorno se o conteúdo atual divergir. O bloqueio coordena operações do Hub que usam a mesma pasta, sem impedir gravações do jogo ou de outros editores.

### Relatório e ajuste de recursos

```sh
./crias-hubctl hardware-report
./crias-tui-next --instances "$area" tune alpha
./crias-tui-next --instances "$area" tune alpha --confirm "$codigo"
```

O relatório usa MemTotal, CPUs disponíveis ao processo e cotas ancestrais de memória e CPU do cgroup v2 quando acessíveis. CgroupV2 falso indica que o controlador não detectou a hierarquia. Confira limites externos antes de confirmar. O resultado é LOW abaixo de 3072 MiB ou até 200% de CPU, MID abaixo de 12288 MiB ou até 600% nos demais casos e HIGH acima desses cortes. Jogadores, distâncias e NPCStream são sugestões. O Hub não sobrescreve esses campos com tune.

A proposta para Minecraft reserva 10% da RAM com mínimo de 512 MiB e divide o restante igualmente entre todos os perfis da área, inclusive os parados. Desconta os limites dos demais perfis quando a divisão ultrapassaria a capacidade. Limita cada proposta a 16384 MiB e 400% de CPU. Para a JVM, reserva o maior valor entre 512 MiB e um quarto do limite para uso fora do heap. Não contabiliza outros aplicativos ou cadastros. Confira Before e After, especialmente se definiu limites manuais. A confirmação altera apenas heap, limite de memória e CPU no cadastro selecionado. Para serviços do host, revise e sincronize o provisionamento separadamente. A JVM local usa o heap configurado, sem impor quotas de cgroup por conta própria.

### Administração de Terraria e tModLoader

Veja o [roteiro de validação Arch](hub-arch.md). Os comandos abaixo usam caminhos absolutos e uma pasta de cópias já existente, privada (0700) e externa ao servidor.

```sh
./crias-hubctl terraria-backup -dir "$tt" -output "$copias" -keep 7
./crias-hubctl terraria-restore -mode tml -file "$zip" -sha256 "$hash" -output "$nova"
./crias-hubctl terraria-restore -mode tml -file "$zip" -sha256 "$hash" -output "$nova" -apply
./crias-hubctl terraria-timer -output "$HOME/tt-revisao" -minutes 360 -keep 7
```

A chave TERRARIA_USE_TMODLOADER em runtime.env prevalece sobre o lançador instalado. O modo vanilla requer worlds/ com .wld não vazio. O modo tml exige Worlds/ com .wld não vazio, inclui os arquivos .twld presentes e também worlds/ se existir. Inclui config/ nos dois modos e Mods/ no tML salvo -no-mods ou BACKUP_INCLUDE_MODS=false. Outros caminhos de mundos são recusados. O ZIP contém configurações potencialmente sensíveis, sem runtime.env nem os executáveis do jogo. Mantenha cópias privadas. A retenção separa pasta e modo. Use -every 6h para repetir no primeiro plano.

O Hub verifica alterações durante a cópia. Terraria não oferece o bloqueio de salvamento por RCON do Minecraft. Para uma cópia de migração, pare o jogo. O ZIP passa por leitura CRC e recebe o SHA-256 no final do nome. Guarde o hash em local confiável. Selecione vanilla ou tml ao restaurar. Antes de iniciar uma cópia, revise worldpath e world no serverconfig.txt, que podem continuar apontando para a instalação original. A restauração nunca ativa a cópia.

O timer é uma prévia, sem instalação. Usa terraria.service, usuário terraria, /opt/terraria-server e /var/lib/crias-terraria-backups. Confira esses caminhos e a instalação de /usr/local/bin/crias-hubctl antes de habilitar o timer em ambiente de testes.

### Serviços tradicionais e ferramentas opcionais

O controlador aceita `game-service -game terraria -action check -memory 2048` para uma unidade tradicional com MemoryMax de 2048 MiB. Use o valor real esperado. Também aceita minecraft. Para start e restart acrescente -confirm com o nome completo, como terraria.service. Para stop a confirmação continua obrigatória e a memória é dispensada. O controle exige nomes, pastas, usuários, grupos e lançadores padrão do projeto. Não força ações quando o perfil de partida diverge. As unidades tradicionais ainda usam os lançadores instalados anteriormente.

O comando `game-tune -target terraria -dir PASTA` sugere maxplayers e npcstream. O alvo minecraft sugere max-players, view-distance e simulation-distance. Use -confirm com o código retornado para aplicar os campos juntos no arquivo da instalação independente parada. A reversão usa config-undo. Para recursos da JVM cadastrada, use tune no painel de instâncias.

A administração integrada não requer Midnight Commander. Para quem usa o navegador externo, setup-files -apply solicita ao pacman a instalação de mc como administrador. Use somente um controlador confiável instalado em caminho protegido pelo administrador. Abra files-open com os mesmos argumentos de files como usuário do jogo. O navegador externo pode sair da pasta inicial e altera arquivos com os direitos do usuário. voice-edit -dir PASTA usa nano e não cria cópia automática. Prefira config-set para ajustes com reversão. voice-network -dir PASTA informa estado UDP e endereços disponíveis de tailscale0 sem modificar o firewall. Os comandos monitor cpu, monitor net e monitor disk PASTA abrem ferramentas opcionais do host.
