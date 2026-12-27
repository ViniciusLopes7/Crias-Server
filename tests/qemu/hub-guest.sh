#!/bin/bash
# Disposable Arch cloud guest ONLY. Never run on an installed server.
set -euo pipefail
test "$(</proc/sys/kernel/hostname)" = crias-ci
test -f /etc/arch-release
test "$(systemd-detect-virt --vm)" = kvm || test "$(systemd-detect-virt --vm)" = qemu
ctl=/usr/local/bin/crias-hubctl
game=/opt/terraria-server
vault=/var/lib/crias-terraria-backups
timer=crias-terraria-backup.timer
if [[ "$1" == verify ]]; then
    systemctl is-enabled "$timer"
    systemctl is-active --quiet terraria.service
    systemctl is-active --quiet "$timer"
    for i in {1..60}; do
        if compgen -G "$vault/*.zip" >/dev/null; then break; fi
        sleep 2
    done
    journalctl -b -u crias-terraria-backup.service --no-pager
    archives=("$vault"/*.zip)
    zip=${archives[0]}
    test -s "$zip"
    test "$(stat -c '%U:%a' "$vault")" = terraria:700
    hash=$(sha256sum "$zip" | cut -d' ' -f1)
    temp=$(runuser -u terraria -- mktemp -d)
    runuser -u terraria -- "$ctl" terraria-restore -mode vanilla -file "$zip" -sha256 "$hash" -output "$temp/restored" -apply
    cmp "$game/worlds/probe.wld" "$temp/restored/worlds/probe.wld"
    systemctl stop terraria.service
    test "$(systemctl show "$timer" -p ActiveState --value)" = inactive
    echo 'PASS: timer and restored world after reboot'
    exit 0
fi
test "$1" = prepare
test ! -e "$game"
test ! -e "$vault"
test ! -e "$ctl"
pacman -Syu --needed --noconfirm jq diffutils procps-ng
printf '[Service]\nUser=ci\nExecStart=/usr/bin/sleep infinity\n' > /run/systemd/system/minecraft.service
systemctl daemon-reload
for state in active inactive; do
    if [[ "$state" == active ]]; then systemctl start minecraft; else systemctl stop minecraft; fi
    runuser -u ci -- env CRIAS_HUB_REAL_SYSTEMD="$state" /tmp/hub-systemd.test -test.run '^TestRealSystemdReadOnly$' -test.v -test.timeout=30s | tee /tmp/metrics.log
    grep -Fq -- '--- PASS: TestRealSystemdReadOnly (' /tmp/metrics.log
done
bash /tmp/hub-install.sh "${2:?}"
install -m 700 "$0" /root/hub-guest.sh
install -Dm755 /tmp/crias-hubctl "$ctl"
runuser -u ci -- env CRIAS_DEPLOY_GUEST=1 /tmp/hub-instances.test -test.v -test.run '^TestArchHostDeployment$' -test.timeout=4m | tee /tmp/hub-deployment.log
grep -Fq -- '--- PASS: TestArchHostDeployment (' /tmp/hub-deployment.log
useradd -r -U -M terraria
install -d -o terraria -g terraria -m 700 "$game" "$game/config" "$game/worlds"
printf 'port=7777\n' > "$game/config/serverconfig.txt"
printf 'synthetic C03\n' > "$game/worlds/probe.wld"
chown terraria:terraria "$game/config/serverconfig.txt" "$game/worlds/probe.wld"
printf '[Service]\nUser=terraria\nExecStart=/usr/bin/sleep infinity\n[Install]\nWantedBy=multi-user.target\n' > /etc/systemd/system/terraria.service
"$ctl" terraria-timer -minutes 1 -output /root/generated
install -m644 /root/generated/crias-terraria-backup.* /etc/systemd/system/
systemctl daemon-reload
systemd-analyze verify crias-terraria-backup.service "$timer"
systemctl enable terraria.service "$timer"
