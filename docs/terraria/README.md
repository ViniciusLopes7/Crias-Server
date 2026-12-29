# Terraria no Arch

**RC6 em desenvolvimento** · Confira o [painel de Terraria e tModLoader](../hub-rc6-p1.md).

Use a opção **3** do menu ou `hub terraria` na RC5. O assistente trabalha com uma pasta Terraria por raiz do Hub. O catálogo de IDs de Minecraft é separado.

## Instalação vanilla

1. Na primeira abertura, informe o número da distribuição oficial. Por exemplo, `1449` é um número de build, não uma indicação da versão mais recente.
2. Confira a porta, o limite de jogadores, o caminho e o SHA-256. Digite `instalar` para confirmar.
3. Confira a senha gerada em `config/serverconfig.txt` e os caminhos `worldpath` e `world`. Terraria pode escutar em todas as interfaces. Revise o acesso antes de iniciar.
4. Use o comando de partida exibido ao final. O menu **3** volta ao painel quando a pasta já existe.

Para conferir o lançamento com a raiz padrão da RC5, rode primeiro a prévia.

```sh
jogo="$HOME/.local/share/crias-hub/terraria"
hub ctl terraria-launch -dir "$jogo"
```

Se os caminhos e a porta estiverem corretos, use `hub ctl terraria-launch -dir "$jogo" -exec` para executar em primeiro plano. Para escolher outra pasta, consulte o [instalador independente](../hub-arch.md#instalador-unificado).

## Backup e restauração

Para migrar, pare o jogo. Use a conta proprietária da pasta. O exemplo considera a variável `jogo` acima e um cofre novo.

```sh
cofre="$HOME/cofre-terraria"
mkdir -m 700 "$cofre" && hub ctl terraria-backup -dir "$jogo" -output "$cofre" -keep 7
```

Confirme que o ZIP contém o mundo desejado. Preserve o hash fora do cofre. Para conferir uma cópia vanilla, substitua `ARQUIVO.zip` e `HASH` pelos valores reais.

```sh
hub ctl terraria-restore -mode vanilla -file "$cofre/ARQUIVO.zip" -sha256 HASH -output "$HOME/terraria-revisao"
```

Revise a prévia e repita com `-apply` para extrair em uma pasta nova. A restauração não instala o servidor. Verifique os caminhos absolutos do mundo antes de abrir a cópia. Para um mundo com mods, use [o modo tml](../tmodloader.md).
