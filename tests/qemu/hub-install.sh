#!/bin/bash
# Only invoked by hub-guest.sh in the disposable Arch guest.
set -euo pipefail
expected="${1:?expected SHA-256 required}"
[[ "$expected" =~ ^[0-9a-f]{64}$ ]]
test "$(ps -p 1 -o comm=)" = systemd
test -f /etc/arch-release
lab="$(mktemp -d)"
ctl="$lab/crias-hubctl"
install -m 0700 /tmp/crias-hubctl "$ctl"
printf '%s  %s\n' "$expected" "$ctl" | sha256sum -c -
quick=$(runuser -u ci -- mktemp -d)
for pass in 1 2; do
    runuser -u ci -- env PATH=/nonexistent /tmp/crias-install -root "$quick" -no-open
    for tool in crias-hubctl crias-tui-next; do
        cmp "/tmp/$tool" "$quick/native/bin/$tool"
    done
done
# Exercise the real installer on a PTY under the cloud-init account. No
# package, cleaning or tuning action is confirmed during the guided runs.
admin=/usr/local/bin/crias-hubctl
[[ ! -e "$admin" && ! -L "$admin" ]]
pacman -Q > "$lab/guided-before"
guided() {
    local command='exec /tmp/crias-install -root "$QUICK_ROOT" -guided'
    case "$2" in
        install) command='exec "$QUICK_ROOT/native/bin/crias-hubctl" welcome -root "$QUICK_ROOT" -guided' ;;
        upgrade) command='exec /tmp/crias-install -root "$QUICK_ROOT" -update -guided' ;;
    esac
    printf '%s' "$1" | runuser -u ci -- env QUICK_ROOT="$quick" SHELL=/bin/sh \
        timeout 180 script -qefc "$command" /dev/null \
        | tee "$lab/guided-$2"
    echo
}
guided $'3\n\n\nq\n' skip
grep -Fq 'Digite preparar' "$lab/guided-skip"
[[ ! -e "$admin" && ! -L "$admin" ]]
# Deploy a distinct, verified binary of the same commit to exercise the
# upgrade without downloading or publishing an older release.
seed_hash=$(sha256sum /tmp/hub-seed.zip | cut -d' ' -f1)
runuser -u ci -- /tmp/crias-hubctl native-update -root "$quick" -file /tmp/hub-seed.zip -sha256 "$seed_hash"
runuser -u ci -- mkdir -m 700 -p "$quick/instances/alpha" "$quick/instances/beta"
for id in alpha beta; do
    runuser -u ci -- touch "$quick/instances/$id/$id.marker"
done
guided $'3\n\npreparar\nq\n' install
grep -Fq 'Controlador administrativo instalado e verificado.' "$lab/guided-install"
test ! -L "$admin"
test "$(stat -c '%u:%g:%a' "$admin")" = '0:0:755'
cmp "$quick/native/bin/crias-hubctl" "$admin"
if cmp -s "$ctl" "$admin"; then echo 'FAIL: identical upgrade fixture' >&2; exit 1; fi
guided $'3\n\natualizar\nq\n' upgrade
grep -Fq 'Controlador administrativo atualizado e verificado.' "$lab/guided-upgrade"
cmp "$ctl" "$admin"
test ! -L "$admin"
test "$(stat -c '%u:%g:%a' "$admin")" = '0:0:755'
for id in alpha beta; do
    test -f "$quick/instances/$id/$id.marker"
done
echo 'PASS: guided admin upgrade and preserved catalog'
inode=$(stat -c '%d:%i' "$admin")
guided $'3\n\nq\n' repeat
grep -Fq 'Controlador administrativo já verificado.' "$lab/guided-repeat"
test "$(stat -c '%d:%i' "$admin")" = "$inode"
test -z "$(find /usr/local/bin -maxdepth 1 -name '.crias-hubctl-*' -print -quit)"
pacman -Q > "$lab/guided-after"
cmp "$lab/guided-before" "$lab/guided-after"
echo 'PASS: guided admin preparation, skip and reuse'
for size in 1536 2048; do
    cpu=75
    if [[ "$size" == 2048 ]]; then cpu=150; fi
    systemd-run --quiet --pipe --wait --collect --uid=ci \
        -p "MemoryMax=${size}M" -p "CPUQuota=${cpu}%" \
        --setenv="CRIAS_GUEST_CTL=$quick/native/bin/crias-hubctl" --setenv="CRIAS_GUEST_SIZE=$size" \
        /tmp/hub-instances.test -test.run '^TestArchTuning$' -test.v -test.timeout=60s | tee "$lab/tune-$size"
    grep -Fq -- '--- PASS: TestArchTuning (' "$lab/tune-$size"
done
echo 'PASS: quick installer and cgroup tuning'
options=(-game minecraft -version 1.20.1 -monitor)
"$ctl" host-plan "${options[@]}" | tee "$lab/before.json"
jq -e '.Java == 17 and .Inventory == "pacman -Qq" and (.Missing | length > 0)' "$lab/before.json"
unit="minecraft@hubctl-test-$$.service"
systemd-run --unit="$unit" --collect /bin/sh -c 'echo "WARN hubctl-journal-test"; exec /usr/bin/sleep 180'
trap 'systemctl stop "$unit" || true' EXIT
for attempt in {1..10}; do
    "$ctl" logs "${unit%.service}" alerts > "$lab/alerts"
    if grep -Fq 'WARN hubctl-journal-test' "$lab/alerts"; then break; fi
    sleep 1
done
grep -Fq 'WARN hubctl-journal-test' "$lab/alerts"
"$ctl" logs "${unit%.service}" boot > "$lab/boot"
grep -Fq 'WARN hubctl-journal-test' "$lab/boot"
pacman -Q > "$lab/before"
if "$ctl" host-install -apply "${options[@]}" </dev/null >"$lab/guard" 2>&1; then
    echo "FAIL: active instance ignored" >&2
    exit 1
fi
cat "$lab/guard"
grep -Fq 'serviços de jogos ativos' "$lab/guard"
systemctl is-active --quiet "$unit"
pacman -Q > "$lab/blocked"
cmp "$lab/before" "$lab/blocked"
systemctl stop "$unit"
trap - EXIT
# Approval is supplied only inside this disposable VM.
printf 'y\n' | "$ctl" host-install -apply "${options[@]}"
"$ctl" host-plan "${options[@]}" | jq -e '.Missing == []'
pacman -Q > "$lab/after"
"$ctl" host-install -apply "${options[@]}" </dev/null
pacman -Q > "$lab/repeated"
cmp "$lab/after" "$lab/repeated"
echo 'PASS: Hub Go installer, active instance guard, inventory and idempotence'

# Compare the effective D-Bus properties with a generated profile without
# starting Minecraft. This fixture lives only in the disposable guest.
profile="$lab/profile.json"
cat > "$profile" <<'JSON'
{"ID":"check-lab","Name":"Lab","World":"world","Game":25565,"Query":25565,"Voice":24454,"RCON":25575,"Heap":1024,"Limit":2048,"CPU":150}
JSON
# Keep the package transaction and unit installation privileged. Generate
# the preview as the ordinary VM user, just like a real operator.
work=$(runuser -u ci -- mktemp -d)
install -o ci -g "$(id -gn ci)" -m 0600 "$profile" "$work/profile.json"
runuser -u ci -- /tmp/crias-hubctl provision -output "$work/preview" -memory 4096 -cpu 300 -disk 4096 "$work/profile.json"
fixture=minecraft@check-lab.service
test ! -e "/run/systemd/system/$fixture"
install -m 0644 "$work/preview/etc/systemd/system/$fixture" "/run/systemd/system/$fixture"
trap 'rm -f "/run/systemd/system/$fixture"; systemctl daemon-reload' EXIT
systemctl daemon-reload
"$ctl" service-check "$profile"
for field in Heap Limit CPU; do
    jq --arg field "$field" '.[$field] += 1' "$profile" > "$lab/drift.json"
    if "$ctl" service-check "$lab/drift.json" > "$lab/check" 2>&1; then
        echo "FAIL: ignored $field drift" >&2
        exit 1
    fi
    grep -Eq '(ExecStart|MemoryMax|CPUQuotaPerSecUSec) divergente' "$lab/check"
done
test "$(systemctl show "$fixture" -p ActiveState --value)" = inactive
echo 'PASS: checked effective systemd launch profile without starting Minecraft'
