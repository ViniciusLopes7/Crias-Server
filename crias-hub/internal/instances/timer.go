package instances

import (
	"errors"
	"fmt"
)

func (s Server) SnapshotBase() string { return "crias-snapshot-" + s.ID }
func (s Server) BackupBase() string   { return "crias-backup-" + s.ID }
func (s Server) TimerOutput() string  { return "/var/lib/crias-backups/" + s.ID }

// BackupFiles builds a separate opt-in image. It never changes an existing
// provision manifest, cron job, or RCON configuration.
func BackupFiles(servers []Server, minutes, keep int) (map[string]string, error) {
	if minutes < 1 || minutes > 10080 || keep < 1 || keep > 365 {
		return nil, errors.New("intervalo de 1 a 10080 minutos e retenção de 1 a 365")
	}
	if err := (Fleet{Servers: servers}).Validate(); err != nil {
		return nil, err
	}
	files := map[string]string{}
	ports := map[int]bool{}
	for _, s := range servers {
		for _, port := range []int{s.Game, s.RCON} {
			if ports[port] {
				return nil, errors.New("porta TCP compartilhada entre instâncias")
			}
			ports[port] = true
		}
		base := s.BackupBase()
		files[base+".service"] = fmt.Sprintf(`[Unit]
Description=Backup Minecraft %s
Requisite=%s
After=%s

[Service]
Type=oneshot
User=%s
Group=%s
StateDirectory=crias-backups/%s
StateDirectoryMode=0700
UMask=0077
ExecStart=/usr/local/bin/crias-hubctl backup -dir %s -port %d -output %s -keep %d
ExecStopPost=/usr/local/bin/crias-hubctl backup-resume -dir %s -port %d
TimeoutStartSec=30min
TimeoutStopSec=60s
NoNewPrivileges=yes
ProtectSystem=strict
ReadWritePaths=%s
ProtectHome=yes
PrivateTmp=yes
PrivateDevices=yes
RestrictAddressFamilies=AF_UNIX AF_INET
`, s.ID, s.Unit(), s.Unit(), s.User(), s.User(), s.ID, s.Root(), s.RCON, s.TimerOutput(), keep, s.Root(), s.RCON, s.Root())
		files[base+".timer"] = fmt.Sprintf(`[Unit]
Description=Backup periódico Minecraft %s
PartOf=%s
After=%s

[Timer]
OnActiveSec=%dmin
OnUnitInactiveSec=%dmin
AccuracySec=10s
Unit=%s.service

[Install]
WantedBy=%s
`, s.ID, s.Unit(), s.Unit(), minutes, minutes, base, s.Unit())
	}
	return files, nil
}
