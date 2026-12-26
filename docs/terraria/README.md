> **Histórico anterior à RC2.** Os comandos de instalação e administração antigos foram retirados. Use o [guia atual](../hub-rc.md) e a [operação em Go](../hub-arch.md).

# Stack Terraria

Guia de operação do Terraria no Crias-Server, com servidor vanilla e opção de tModLoader. A instalação inicial é explicada no [tutorial](../tutorial.md).

## Componentes instalados

| Arquivo | Função |
|---------|--------|
| `/opt/terraria-server/start-terraria.sh` | Launcher runtime |
| `/usr/local/libexec/crias/tt-manager.sh` | CLI de gerenciamento (start/stop/status/console/backup/health/...) |
| `/opt/terraria-server/backup-cron.sh` | Backup com zstd + flock |
| `/usr/local/libexec/crias/setup-cron.sh` | Configura timer systemd de backup (script administrativo) |
| `/opt/terraria-server/terraria.service` | Unit systemd (gerada via envsubst com hardening) |
| `/opt/terraria-server/config/serverconfig.txt` | Config do servidor |
| `/opt/terraria-server/runtime.env` | Tuning aplicado (backup retention, zstd level) |
| `/opt/terraria-server/hardware-profile.env` | Perfil de hardware detectado + tier |
| `/opt/terraria-server/comandos.sh` | Aliases de shell (autoload via `/etc/profile.d/`) |

## Operação diária

### Comandos principais

```bash
sudo systemctl start terraria                                   # iniciar
sudo systemctl stop terraria                                    # parar (graceful)
sudo systemctl restart terraria                                 # reiniciar
sudo systemctl status terraria                                  # status systemd
sudo /usr/local/libexec/crias/tt-manager.sh status                  # status + hardware
sudo /usr/local/libexec/crias/tt-manager.sh console                 # logs em tempo real (sem RCON nativo)
sudo /usr/local/libexec/crias/tt-manager.sh backup                  # backup imediato
sudo /usr/local/libexec/crias/tt-manager.sh health                  # verifica porta
sudo /usr/local/libexec/crias/tt-manager.sh hardware-report         # perfil aplicado
sudo /usr/local/libexec/crias/tt-manager.sh reconfigure-hardware            # recalibrar tier
sudo /usr/local/libexec/crias/tt-manager.sh reconfigure-hardware HIGH       # forçar tier
sudo /usr/local/libexec/crias/tt-manager.sh setup-cron         # configurar timer de backup
```

### Aliases de shell

Os aliases estáticos são publicados em `/etc/profile.d/crias-server.sh`. Para carregá-los na sessão atual:

```bash
source /etc/profile.d/crias-server.sh
```

| Alias | Equivalente |
|-------|-------------|
| `ttstart` | `sudo systemctl start terraria` |
| `ttstop` | `sudo systemctl stop terraria` |
| `ttrestart` | `sudo systemctl restart terraria` |
| `ttstatus` | `sudo /usr/local/libexec/crias/tt-manager.sh status` |
| `ttlogs` | `sudo journalctl -u terraria -f` |
| `ttconsole` | `sudo /usr/local/libexec/crias/tt-manager.sh console` (logs em tempo real) |
| `ttbackup` | `sudo /usr/local/libexec/crias/tt-manager.sh backup` |
| `ttsetupcron` | `sudo /usr/local/libexec/crias/tt-manager.sh setup-cron` |
| `ttdir` | `cd /opt/terraria-server` |
| `tthw` | `sudo /usr/local/libexec/crias/tt-manager.sh hardware-report` |
| `ttreconfig` | `sudo /usr/local/libexec/crias/tt-manager.sh reconfigure-hardware` |

## Diferenças em relação ao Minecraft

- **Sem RCON nativo**: Terraria Dedicated Server não tem protocolo RCON. Console interativo via `tt-manager.sh console` mostra logs em tempo real (não aceita comandos).
- **Sem mods QoL**: não há ecossistema de mods equivalente ao Fabric/Quilt.
- **Backup**: sem `save-off`/`save-on` (sem RCON). Apenas `tar` + `zstd` dos diretórios `worlds/` e `config/`.
- **Health check**: só verifica se a porta está em escuta (não há RCON para validar).

## Terraria com mods (tModLoader)

O Crias-Server agora suporta **tModLoader** como substituto do servidor vanilla
do Terraria. Quando `TERRARIA_USE_TMODLOADER=true`, o instalador baixa o
tModLoader do GitHub Releases, extrai em `server/`, e o `start-terraria.sh`
detecta automaticamente qual binário rodar (vanilla vs tModLoader).

> **Status**: Implementado (v1.2.1). Veja [../tmodloader.md](../tmodloader.md)
> para o guia completo (instalação, catálogo de mods, SteamCMD, troubleshooting).

### Resumo do fluxo

```bash
sudo ./install.sh
# 1. Stack: Terraria
# 2. "Usar tModLoader (Terraria com mods)?" → Y
# 3. Versão tModLoader (busca fuzzy no GitHub Releases)
# 4. Mods: catálogo curado / sem mods / Workshop IDs manuais
```

### Mods suportados (catálogo curado)

| Mod | Workshop ID | Descrição |
|-----|-------------|-----------|
| Calamity Mod | `2824688072` | Conteúdo massivo |
| Calamity Mod Music | `2824688266` | Trilha sonora |
| Thorium Mod | `2909886416` | Conteúdo equilibrado |
| Magic Storage | `2563309347` | Armazenamento mágico |
| Recipe Browser | `2619954303` | Navegador de receitas |

Para detalhes de instalação manual, backup (inclui `Mods/` e `Worlds/`
automaticamente), e gotchas do .NET JIT sob systemd, veja
[../tmodloader.md](../tmodloader.md).

## Arquivos de runtime relevantes

| Arquivo | O que contém |
|---------|--------------|
| `/opt/terraria-server/runtime.env` | `BACKUP_RETENTION_DAYS`, `BACKUP_ZSTD_LEVEL` |
| `/opt/terraria-server/hardware-profile.env` | `HW_TOTAL_RAM_MB`, `HW_CPU_CORES`, `HW_DISK_TYPE`, `HW_TIER`, `TT_*` |
| `/opt/terraria-server/config/serverconfig.txt` | Config do servidor (porta, maxplayers, motd, worldpath, autocreate) |

## Troubleshooting

### Servidor não inicia

```bash
sudo journalctl -u terraria -n 50 --no-pager
sudo /usr/local/libexec/crias/tt-manager.sh health
```

Causas comuns:
- Porta 7777 em uso: `sudo ss -tlnp | grep 7777`
- `TerrariaServer.bin.x86_64` sem permissão: `sudo chmod +x /opt/terraria-server/TerrariaServer.bin.x86_64`
- Download do servidor falhou (URL mudou): verifique `TERRARIA_DOWNLOAD_URL` em `config.env`

### Backup falha

```bash
# Verificar se serviço está ativo (backup pula se offline)
sudo systemctl is-active terraria

# Verificar último backup
ls -lh /opt/terraria-server/backups/

# Ver logs do timer systemd
sudo journalctl -u terraria-backup.service -n 50
```

## Veja também

- [../tutorial.md](../tutorial.md) — Tutorial de operação passo-a-passo
- [../Tailscale.md](../Tailscale.md) — Conexão via Tailscale
- [../restore.md](../restore.md) — Restore de backups
- [../security.md](../security.md) — Firewall, logs, hardening

## Recuperação de instalação parcial

Se a configuração do Terraria falhar antes de concluir o instalador, use `sudo crias-tui --doctor` e `sudo journalctl -u terraria -n 80 --no-pager` para separar erro de instalação, falta de memória e problema de serviço. O TUI não requer que o servidor já esteja ativo.

