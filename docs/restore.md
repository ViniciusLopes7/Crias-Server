# Backup e recuperação

**Primeiro, identifique o mundo em uso.** Os comandos curtos desta página operam o catálogo Minecraft local da RC5. Um serviço em `/srv/crias/minecraft/` e uma instalação Terraria têm rotinas próprias.

## Fazer uma cópia local

Com a JVM em execução no painel, use **b**. O Hub coordena a pausa e a retomada do salvamento. Verifique o resultado antes de sair. Para agendar, use **a**. A agenda local só funciona durante a sessão.

Com a instância parada e o painel fechado, use o terminal. Troque `aventura` pelo ID mostrado em `hub list`.

```sh
hub backup aventura
hub versions aventura
```

Guarde o **token** retornado pelo backup. Ele identifica a cópia que você poderá restaurar. O campo `current` identifica a geração ativa, usada para reverter uma atualização.

## Guardar um ZIP fora do catálogo

Crie uma pasta privada nova, preferencialmente em outro disco. Para arquivar um backup específico, substitua `TOKEN` pelo valor guardado. Sem o token, o Hub exporta a geração atual.

```sh
cofre="$HOME/crias-cofre"
mkdir -m 700 "$cofre" && hub archive aventura "$cofre" TOKEN
```

Anote `name` e `sha256`. No exemplo seguinte, substitua `ARQUIVO.zip` e `HASH` por esses valores. O ZIP pode conter dados privados e não é criptografado. Guarde o hash separadamente.

```sh
hub verify "$cofre/ARQUIVO.zip" HASH
```

## Testar a recuperação sem substituir a instância

Escolha uma pasta nova fora do cofre e do catálogo original. Para os comandos abaixo, use a mesma sessão de terminal e uma instalação na raiz padrão.

```sh
teste="$HOME/crias-recuperado"
hub recover "$teste" "$cofre/ARQUIVO.zip" HASH &&
  "$HOME/.local/share/crias-hub/native/bin/crias-tui-next" --instances "$teste" diagnose aventura
```

A recuperação cria uma área separada. O atalho `hub` continua apontando para a raiz habitual. Confira Java, portas, mundo e configurações antes de iniciar o teste. Não use as mesmas portas de um servidor ativo.

## Restaurar no catálogo original

1. Pare as JVMs e preserve o estado atual com outro backup.
2. Abra `hub play`, selecione a instância e pressione **r**. Confira o token e confirme.
3. Como alternativa, com o painel fechado, use `hub restore aventura TOKEN` e digite `restore` quando solicitado.
4. Inicie a instância, entre no mundo e verifique uma construção ou alteração conhecida. Só depois revise a retenção.

## Outros formatos

- **Minecraft no systemd** — consulte [backup do mundo ativo](hub-offline.md#backup-de-mundo-minecraft-com-o-servidor-ativo) e [restauração em pasta nova](hub-offline.md#restauração-assistida-em-pasta-nova).
- **Terraria e tModLoader** — use [backup por modo](terraria/README.md#backup-e-restauração). Revise os caminhos do mundo antes de iniciar a cópia.
- **Exportação em diretório** — `hub export` usa um manifesto. Siga a [recuperação por diretório](hub-offline.md#exportação-e-recuperação-em-outra-área). `hub verify` e `hub recover` esperam o ZIP de `hub archive`.
