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
probe=minecraft@deploy-lab.service
# Only the disposable guest opts into boot. Check the Java fixture's response.
probe_ready() (
    exec 3<>/dev/tcp/127.0.0.1/25565 || exit 1
    printf '\x13\x00\xff\xff\xff\xff\x0f\x09127.0.0.1\x63\xdd\x01\x01\x00' >&3
    timeout 5 tail -c +4 <&3 | jq -e '.version.name == "lab" and .version.protocol == 767'
)
if [[ "$1" == verify ]]; then
    systemctl is-enabled "$probe"
    for i in {1..60}; do
        if probe_ready 2>/dev/null; then break; fi
        sleep 1
    done
    systemctl is-active --quiet "$probe"
    probe_ready
    systemctl is-enabled crias-snapshot-deploy-lab.timer
    systemctl is-active --quiet crias-snapshot-deploy-lab.timer
    systemctl start crias-snapshot-deploy-lab.service
    snapshots=(/var/lib/crias-backups/deploy-lab/archives/*.crias.zip)
    test "${#snapshots[@]}" -ge 2
    systemctl disable --now crias-snapshot-deploy-lab.timer
    echo 'PASS: managed Minecraft timer after reboot'
    systemctl disable --now "$probe"
    echo 'PASS: Minecraft probe after reboot'
    runuser -u ci -- bash /usr/local/lib/crias-ci/hub-cli.sh verify
    runuser -u ci -- python3 /usr/local/lib/crias-ci/hub-amethyst.py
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
pacman -Syu --needed --noconfirm jq diffutils procps-ng python-pexpect
printf '[Service]\nUser=ci\nExecStart=/usr/bin/sleep infinity\n' > /run/systemd/system/minecraft.service
systemctl daemon-reload
for state in active inactive; do
    if [[ "$state" == active ]]; then systemctl start minecraft; else systemctl stop minecraft; fi
    runuser -u ci -- env CRIAS_HUB_REAL_SYSTEMD="$state" /tmp/hub-systemd.test -test.run '^TestRealSystemdReadOnly$' -test.v -test.timeout=30s | tee /tmp/metrics.log
    grep -Fq -- '--- PASS: TestRealSystemdReadOnly (' /tmp/metrics.log
done
bash /tmp/hub-install.sh "${2:?}"
install -m 644 /tmp/hub-amethyst.py /usr/local/lib/crias-ci/hub-amethyst.py
runuser -u ci -- python3 /usr/local/lib/crias-ci/hub-amethyst.py
install -m 700 "$0" /root/hub-guest.sh
cmp /tmp/crias-hubctl "$ctl"
runuser -u ci -- env CRIAS_DEPLOY_GUEST=1 /tmp/hub-instances.test -test.v -test.run '^TestArchHostDeployment$' -test.timeout=4m | tee /tmp/hub-deployment.log
grep -Fq -- '--- PASS: TestArchHostDeployment (' /tmp/hub-deployment.log
systemctl is-enabled "$probe"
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
