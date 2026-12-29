# Terraria com tModLoader

**RC6 em desenvolvimento** · Consulte os [novos menus e procedimentos](hub-rc6-p1.md).

O fluxo rápido de `hub terraria` instala o servidor vanilla. Para administrar uma distribuição tModLoader já preparada, confira o runtime .NET compatível e a estrutura da pasta. O comando abaixo mostra o plano de dependências do Arch.

```sh
hub ctl host-plan -game terraria -tmodloader
```

## Conferir a pasta

| Caminho | O que verificar |
| --- | --- |
| `runtime.env` | Se definida, `TERRARIA_USE_TMODLOADER` prevalece sobre a detecção automática. |
| `server/tModLoader.dll` | Usado na detecção do modo com mods. |
| `config/serverconfig.txt` | Confira os caminhos absolutos de `worldpath` e `world`. |
| `Worlds/` | Preserve o mundo `.wld` e os dados complementares `.twld`. Respeite as maiúsculas. |
| `Mods/` | Confira se as versões correspondem ao mundo e aos clientes. |

Substitua o caminho abaixo pela instalação que você preparou. Execute a prévia sem `-exec` para conferir a configuração.

```sh
jogo="$HOME/meu-tmodloader"
hub ctl terraria-launch -dir "$jogo"
hub ctl panel -game terraria -dir "$jogo"
```

## Migrar o mundo

Siga o [roteiro de backup](terraria/README.md#backup-e-restauração) com a pasta correta. No modo tML, a cópia inclui `Worlds/`, `worlds/` quando presente, `config/` e, por padrão, `Mods/`. Verifique se `-no-mods` ou `BACKUP_INCLUDE_MODS=false` excluiu os mods.

Para restaurar, substitua `-mode vanilla` por `-mode tml`. Preserve separadamente a distribuição e `runtime.env`. Confira a cópia com os mesmos mods antes de disponibilizá-la para os jogadores.
