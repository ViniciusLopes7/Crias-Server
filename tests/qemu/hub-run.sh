#!/bin/bash
# Host side. Only send the binaries and the guest probes.
set -euo pipefail
key=${1:?}
logs=${2:?}
here=$(cd "$(dirname "$0")" && pwd)
opts=(-i "$key" -o Port=2222 -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile="$key.hosts" -o ConnectTimeout=5 -o BatchMode=yes)
guest() { ssh "${opts[@]}" ci@127.0.0.1 "$@"; }
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
install -m 700 "$CRIAS_HUB_INSTALLER" "$stage/crias-hubctl"
install -m 600 "${CRIAS_HUB_SEED:?}" "$stage/hub-seed.zip"
install -m 700 "${CRIAS_HUB_QUICK:?}" "$stage/crias-install"
install -m 700 "$CRIAS_HUB_TUI" "$stage/crias-tui-next"
install -m 700 "$CRIAS_HUB_SYSTEMD_TEST" "$stage/hub-systemd.test"
install -m 700 "${CRIAS_HUB_INSTANCES_TEST:?}" "$stage/hub-instances.test"
cp "$here"/hub-{install,guest,cli}.sh "$stage/"
cp "$here/hub-amethyst.py" "$stage/"
cd "$stage"
sha256sum crias-* hub-* > SHA256SUMS
sha=$(sha256sum crias-hubctl | cut -d' ' -f1)
scp -q "${opts[@]}" ./* ci@127.0.0.1:/tmp/
guest 'cd /tmp && sha256sum --quiet -c SHA256SUMS && ./crias-hubctl arch-validate' > "$logs/arch-report.json" || {
    cat "$logs/arch-report.json"
    exit 1
}
jq -e --arg rev "${GITHUB_SHA:?}" '.Revision == $rev and (.Checks | length >= 9) and all(.Checks[]; .OK == true)' "$logs/arch-report.json"
probes=(PersistentArchive NetworkModes LegacyMigration Modes Conflicts Profile SessionTuning VoiceIsolation UpdateRollback InterruptedUpdateReopen UpdatePublicationGuard PackReplacement PreviewUpdate PreviewRenames VolumePeaks PreviewImportedSettings ConfigMerge ConfigNestedLink RestartUnderPressure Recovery ConfigRollbackRestoresBaseline ConfigureIsolation NativeConfigConflictBeforeJVM ResidualCleanup)
pattern=$(IFS='|'; echo "${probes[*]}")
guest "cd /tmp && ./hub-instances.test -test.v -test.timeout=90s -test.run '^Test($pattern)$'" 2>&1 | tee "$logs/hub-instances.log"
for probe in "${probes[@]}"; do
    grep -Fq -- "--- PASS: Test$probe (" "$logs/hub-instances.log"
done
guest "sudo -n bash /tmp/hub-guest.sh prepare $sha" 2>&1 | tee "$logs/hub-install.log"
boot=$(guest 'cat /proc/sys/kernel/random/boot_id')
test -n "$boot"
guest 'sudo -n systemd-run --on-active=2s /usr/bin/systemctl reboot'
for i in {1..120}; do
    sleep 3
    if next=$(guest 'cat /proc/sys/kernel/random/boot_id' 2>/dev/null) && [[ -n "$next" && "$next" != "$boot" ]]; then
        echo "boot_id $boot -> $next" > "$logs/reboot.log"
        guest 'sudo -n bash /root/hub-guest.sh verify' 2>&1 | tee -a "$logs/reboot.log"
        exit 0
    fi
done
echo 'FAIL: no new boot ID' >&2
exit 1
