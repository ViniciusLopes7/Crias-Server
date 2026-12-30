# Do Arch ao primeiro servidor

Use uma conta comum, com diretório pessoal gravável e acesso à rede. Execute o painel **sem sudo**.

Para [instalar a RC7 pelo terminal](../README.md#instalar-a-rc7-por-download), use o Bash localmente ou por SSH, com curl ou wget e HTTPS funcionando. O comando com curl ocupa uma linha. Se usar a opção de automação ou wget, cole as duas linhas juntas. Se errar, pressione Ctrl+C e recomece.

Se nenhum dos dois programas estiver disponível, use `pacman -S curl ca-certificates` em uma conta administrativa e volte à conta comum. Outra opção é transferir o arquivo `hub.sh` para o servidor e executar `bash hub.sh` na pasta de destino.

Antes de baixar o binário, o script procura curl, uname, sha256sum, mktemp, chmod, rm e readlink. No Arch, também confere se há um arquivo de certificados TLS.

Se faltar algo, confira a lista e o comando do pacman. Digite **`instalar`** para prosseguir. Qualquer outra resposta cancela. A autenticação usa sudo ou, se ele não estiver instalado, su com a senha de root. O pacman pode oferecer a reinstalação de um pacote cujo executável desapareceu. Confira a transação antes de confirmar.

O script repete a verificação antes de baixar o instalador. Se a execução falhar, verifique os erros do pacman e o PATH. Sem terminal interativo ou acesso administrativo, peça ao administrador para instalar os pacotes indicados e repita o comando. A etapa de dependências do jogo ocorre depois, no assistente.

### Se o primeiro download falhar

**No terminal**, confira a mensagem do curl e a confirmação de instalação do Hub. O Bash inicia o código recebido pelo endereço oficial por HTTPS. Esse código lê o restante em memória até o fim da entrada e confere o número de bytes e a marca `FIM_RC7` antes de iniciar qualquer instalação. Com `sha256sum` já presente, também verifica o SHA-256 desse trecho. Sem ele, a verificação de dependências pode oferecer o pacote coreutils. O binário só é executado após a conferência obrigatória do seu SHA-256.

O código inicial e o valor de referência do script vêm do mesmo endereço. A conferência detecta corrupção acidental e depende da confiança nesse endereço. Se precisar revisar o código antes de executar, consulte a [instalação manual](../README.md#instalar-a-rc7-por-download).

**Em automações**, use a opção de duas linhas no README. Com `curl | bash`, o status padrão é o do Bash. Uma resposta vazia pode retornar zero. Se o curl detectar uma falha depois de entregar o conteúdo completo, o Bash pode iniciar a instalação mesmo assim. Habilitar `pipefail` ajuda a sinalizar erros, mas não impede esse início.

Na opção de automação, confira `echo $?` imediatamente após a tentativa.

- Uma falha de transferência preserva o código do curl, como `22` para erro HTTP ou `18` para transferência parcial.
- Uma resposta vazia ou sem a marca final retorna `1` sem iniciar o script.
- Uma transferência completa com a marca correta retorna o resultado do instalador. A RC7 já instalada pode retornar `0` sem abrir o assistente.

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
