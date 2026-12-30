# Do Arch ao primeiro servidor

Use uma conta comum, com diretório pessoal gravável e acesso à rede. Execute o painel **sem sudo**.

Na [instalação rápida da RC7](../README.md#instalar-a-rc7-por-download), baixe `hub.sh` pelo navegador ou transfira o arquivo para o servidor. Abra o terminal na pasta do arquivo e execute `bash hub.sh`. Essa opção requer Bash e permite preparar o curl e os certificados antes de acessar a rede pelo script. Para instalar diretamente pelo terminal, o primeiro download exige Bash, curl ou wget e HTTPS funcionando. Antes de baixar o binário, o script procura curl, uname, sha256sum, mktemp, chmod, rm e readlink. No Arch, também confere se há um arquivo de certificados TLS.

Se faltar algo, confira a lista e o comando do pacman. Digite **`instalar`** para prosseguir. Qualquer outra resposta cancela. A autenticação usa sudo ou, se ele não estiver instalado, su com a senha de root. O pacman pode oferecer a reinstalação de um pacote cujo executável desapareceu. Confira a transação antes de confirmar.

O script repete a verificação antes de baixar o instalador. Se a execução falhar, verifique os erros do pacman e o PATH. Sem terminal interativo ou acesso administrativo, peça ao administrador para instalar os pacotes indicados e repita o comando. A etapa de dependências do jogo ocorre depois, no assistente.

### Se o primeiro download falhar

Se baixou o arquivo pelo navegador, confirme que o download terminou e que o arquivo se chama `hub.sh`. Caso esteja vazio ou incompleto, baixe-o de novo. O próprio arquivo só consegue detectar um corte se a parte que faz a conferência estiver presente.

Por SSH, use a [linha completa de instalação](../README.md#instalar-a-rc7-por-download) no Bash. Se tiver um comando antigo salvo com `| bash`, substitua-o. Ele pode ocultar o erro do primeiro download.

O comando atual guarda o script na memória até curl ou wget terminar com sucesso. Confira o resultado com `echo $?` imediatamente após o comando, no mesmo terminal.

- Se a transferência falhar, o comando retorna o código do programa de download. Por exemplo, o curl retorna `22` para um erro HTTP com a opção `-f` e `18` para uma transferência menor que o tamanho anunciado.
- Se a transferência terminar com sucesso, mas o conteúdo estiver vazio ou sem a marca final `FIM_RC7`, o comando retorna `1` sem iniciar o script. Confira a conexão e o endereço e tente novamente.
- Se o script começar, o código de saída passa a ser o dele. Uma instalação existente da mesma RC7 pode retornar `0` sem abrir o assistente. Digite `hub` em um novo terminal.

A marca final ajuda a detectar cortes no fim do script. A verificação de integridade do binário é separada e usa o SHA-256 fixado no script.

### Se o comando hub não aparecer

O script verifica a instalação nativa e registra o atalho e a conclusão por Tab. A RC7 publicada pode emitir apenas um aviso ao executar `crias-install` diretamente. Pelo site, um erro nessa etapa interrompe a instalação e retorna falha.

- Em caso de conflito com outro `hub`, confira a origem com `type -a hub`. Preserve a instalação existente até identificar qual quer usar.
- Se a mensagem citar `.bashrc` ou `.zshrc`, o Hub preserva links simbólicos, arquivos inseguros e blocos personalizados. Para abrir o painel sem editar o perfil, use `"$HOME/.local/share/crias-hub/native/bin/crias-hubctl" hub`. Resolva o conflito antes de repetir o instalador.
- Se o atalho estiver ausente e a RC7 oficial for reconhecida, digite `registrar` para recriá-lo. Se houver arquivos danificados, preserve os dados e consulte o [guia de recuperação](updates.md).

## 1. Identifique a instalação

| Situação | Próximo passo |
| --- | --- |
| Máquina nova, quero o instalador publicado | [Baixar a RC7](../README.md#instalar-a-rc7-por-download) |
| Quero compilar a RC7 a partir do código | [Compilar a revisão homologada](hub-arch.md#pelo-repositório) |
| Recebi os arquivos da RC5 | [Verificar o pacote](hub-rc5.md) |
| Já tenho o Hub | Confira a versão abaixo antes de [atualizar](updates.md) |

Na instalação padrão, use estes comandos. Se escolheu `-root`, troque a primeira linha pela pasta usada.

```sh
raiz="$HOME/.local/share/crias-hub"
"$raiz/native/bin/crias-hubctl" --version
"$raiz/native/bin/crias-hubctl" welcome -root "$raiz"
```

Na RC7, digite `hub` para abrir o [Amethyst Grafite](hub-rc7.md). Use **F2** para ver a lista numerada. Se ainda estiver no terminal da instalação, use `"$HOME/.local/bin/hub"`.

## 2. Prepare o host

Abra **0 · Primeira instalação guiada**. Na RC7, `hub setup` abre esse assistente diretamente.

1. Escolha Minecraft ou Terraria. Para Minecraft, escolha Vanilla, arquivo .mrpack ou a opção de Modrinth, outros loaders e retomada.
2. Confira a memória disponível e os pacotes. No Arch, `preparar` permite instalar a cópia administrativa em `/usr/local/bin/crias-hubctl`. Enter pula essa etapa.
3. Para manter o sistema como está, deixe a limpeza sem grupos selecionados. Revise cada ajuste antes de aplicá-lo.
4. Se precisar de dependências, confira a lista antes de digitar `instalar`. O pacman pede sua própria confirmação. Sair do assistente conserva as mudanças já aplicadas.
5. Escolha `continuar` para abrir o fluxo do jogo. Se interromper aqui, volte ao menu e selecione **1** ou **3**.

## 3. Crie o jogo

**Minecraft.** Comece com o ID `aventura`. Escolha uma versão limpa ou um pacote, confira Java, porta e memória. Leia a [EULA](https://aka.ms/MinecraftEULA) e confirme apenas se concordar. O servidor aparece parado no catálogo. Selecione-o e pressione Enter para revisar e iniciar. [Guia de Minecraft](minecraft/README.md).

**Terraria.** Informe a build oficial, confira a pasta e o hash e confirme a instalação. Revise a senha, o mundo e o endereço de escuta antes de iniciar. Volte à opção **3** para administrar a instalação. [Guia de Terraria](hub-rc6-p1.md).

## 4. Confira a primeira sessão

Em Minecraft, abra os logs com **l**. Teste a entrada de um jogador e confirme que o mundo esperado carregou. Faça um [backup](restore.md), pare o jogo pelo painel e abra de novo. Confira se o progresso permaneceu. Para continuar jogando após fechar o SSH, planeje a [implantação no systemd](hub-rc6.md).

## Quando algo falhar

| Sintoma | O que conferir na RC7 |
| --- | --- |
| `hub` não encontrado | Confira a versão pelo caminho completo. Na RC7, abra outro terminal e revise a [integração do shell](hub-cli.md#integração-do-terminal). |
| Catálogo ocupado | Use a sessão já aberta. Antes de sair, confira quais JVMs locais serão encerradas. |
| O mundo não aparece | Confirme o usuário, a raiz e `hub list`. Veja se o jogo foi instalado fora do catálogo ou se usa uma cópia do systemd. |
| Minecraft não inicia | Com o painel fechado, rode `hub doctor aventura`. Confira Java, EULA, porta, RAM e espaço em disco. |
| Serviço falhou | Consulte `hub status aventura` e `hub logs aventura boot`. Corrija a causa antes de repetir a partida. |
| Só o servidor consegue conectar | Confira se o jogo escuta apenas em `127.0.0.1`. Revise a [rede privada](Tailscale.md). |
