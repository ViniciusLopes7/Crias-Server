#!/bin/bash
# GitHub runner: boots a disposable official Arch cloud VM via QEMU.
set -euo pipefail
root="$(cd "$(dirname "$0")/../.." && pwd)"
tmp="$(mktemp -d)"
# CI publica os logs em artifact mesmo se uma etapa da VM falhar.
log_dir="${QEMU_LOG_DIR:-${RUNNER_TEMP:-$root}/crias-qemu-artifacts}"
mkdir -p "$log_dir"
vm_ready=false
vm_success=false
cleanup() {
    local status="$?"
    trap - EXIT
    if [ "$vm_success" != true ]; then
        echo "QEMU falhou (exit=$status); diagnosticos em $log_dir" >&2
        if [ "$vm_ready" = true ]; then
            ssh "${ssh_opts[@]}" ci@127.0.0.1 \
                "sudo journalctl -b --no-pager -n 250" \
                > "$log_dir/failure-journal.log" 2>&1 || true
            ssh "${ssh_opts[@]}" ci@127.0.0.1 \
                "sudo systemctl --failed --no-pager; free -h; df -h" \
                > "$log_dir/failure-system.log" 2>&1 || true
        fi
    fi
    # Recupere todos os logs Minecraft, inclusive quando o convidado falhou.
    # Apenas dados sinteticos sao usados no CI; mantenha o conteudo completo
    # para investigar avisos Forge e erros de download nao resumidos.
    if [ "$vm_ready" = true ] && [ ! -s "$log_dir/minecraft-logs.tar.gz" ]; then
        if ssh "${ssh_opts[@]}" ci@127.0.0.1 \
            "sudo -n test -d /tmp/crias-qemu-minecraft && sudo -n tar -C /tmp -czf - crias-qemu-minecraft" \
            > "$log_dir/minecraft-logs.tar.gz" 2> "$log_dir/minecraft-log-collection.log"; then
            echo "Logs Minecraft individuais: $log_dir/minecraft-logs.tar.gz"
        else
            rm -f -- "$log_dir/minecraft-logs.tar.gz"
            echo "Aviso: logs Minecraft do guest indisponiveis; consultar guest.log e serial.log" >&2
        fi
    fi
    if [ -f "$tmp/serial.log" ]; then cp "$tmp/serial.log" "$log_dir/serial.log" || true; fi
    if [ -n "${vm_pid:-}" ]; then kill "$vm_pid" 2>/dev/null || true; wait "$vm_pid" 2>/dev/null || true; fi
    rm -rf "$tmp"
    exit "$status"
}
trap cleanup EXIT
base=https://fastly.mirror.pkgbuild.com/images/latest
image=Arch-Linux-x86_64-cloudimg.qcow2
curl -fsSL --retry 3 --connect-timeout 20 --max-time 900 "$base/$image" -o "$tmp/$image"
curl -fsSL --retry 3 --connect-timeout 20 --max-time 900 "$base/$image.SHA256" -o "$tmp/$image.SHA256"
(cd "$tmp" && sha256sum -c "$image.SHA256")
qemu-img resize "$tmp/$image" 12G
ssh-keygen -q -t ed25519 -N '' -f "$tmp/key"
key=$(cat "$tmp/key.pub")
cat > "$tmp/user-data" <<CLOUD
#cloud-config
users:
  - name: ci
    groups: [wheel]
    sudo: ALL=(ALL) NOPASSWD:ALL
    shell: /bin/bash
    ssh_authorized_keys:
      - $key
ssh_pwauth: false
CLOUD
printf 'instance-id: crias-ci\nlocal-hostname: crias-ci\n' > "$tmp/meta-data"
cloud-localds "$tmp/seed.img" "$tmp/user-data" "$tmp/meta-data"
cp /usr/share/OVMF/OVMF_VARS.fd "$tmp/vars.fd"
accel=tcg
if [ -r /dev/kvm ] && [ -w /dev/kvm ]; then accel=kvm; fi
qemu-system-x86_64 -machine q35,accel="$accel" -cpu max -smp 2 -m 2048 \
    -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE.fd \
    -drive if=pflash,format=raw,file="$tmp/vars.fd" \
    -drive if=virtio,format=qcow2,file="$tmp/$image" \
    -drive if=virtio,format=raw,file="$tmp/seed.img" \
    -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2222-:22 -device virtio-net-pci,netdev=net0 \
    -nographic -no-reboot > "$tmp/serial.log" 2>&1 &
vm_pid=$!
ssh_opts=(-i "$tmp/key" -p 2222 -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o ConnectTimeout=5 -o LogLevel=ERROR)
ready=false
for i in $(seq 1 120); do
    if ssh "${ssh_opts[@]}" ci@127.0.0.1 true 2>/dev/null; then ready=true; break; fi
    if ! kill -0 "$vm_pid" 2>/dev/null; then break; fi
    sleep 5
done
if [ "$ready" != true ]; then cat "$tmp/serial.log" >&2; exit 1; fi
vm_ready=true
ssh "${ssh_opts[@]}" ci@127.0.0.1 'sudo cloud-init status --wait'
tar -C "$root" --exclude=.git --exclude=crias-qemu-artifacts -czf "$tmp/repo.tar.gz" .
scp -q -i "$tmp/key" -P 2222 -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null "$tmp/repo.tar.gz" ci@127.0.0.1:/tmp/crias-repo.tar.gz
if [ -n "${CRIAS_HUB_SYSTEMD_TEST:-}" ]; then
    test -x "$CRIAS_HUB_SYSTEMD_TEST"
    scp -q -i "$tmp/key" -P 2222 -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null "$CRIAS_HUB_SYSTEMD_TEST" ci@127.0.0.1:/tmp/hub-systemd.test
    expected_sha="$(sha256sum "$CRIAS_HUB_SYSTEMD_TEST" | cut -d ' ' -f 1)"
    guest_sha="$(ssh "${ssh_opts[@]}" ci@127.0.0.1 "sha256sum /tmp/hub-systemd.test" | cut -d ' ' -f 1)"
    test "$expected_sha" = "$guest_sha"
    ssh "${ssh_opts[@]}" ci@127.0.0.1 'mkdir -p /tmp/crias-repo && tar -xzf /tmp/crias-repo.tar.gz -C /tmp/crias-repo && sudo bash /tmp/crias-repo/tests/qemu/guest-test.sh /tmp/crias-repo /tmp/hub-systemd.test' 2>&1 | tee "$log_dir/guest.log"
else
    echo 'NOTE: local QEMU run without compiled Hub integration test'
    ssh "${ssh_opts[@]}" ci@127.0.0.1 'mkdir -p /tmp/crias-repo && tar -xzf /tmp/crias-repo.tar.gz -C /tmp/crias-repo && sudo bash /tmp/crias-repo/tests/qemu/guest-test.sh /tmp/crias-repo' 2>&1 | tee "$log_dir/guest.log"
fi
# Artefatos de loader sao parte do gate: nao aceitar CI verde quando a
# politica SSH/sudo torna os WARN do Forge invisiveis para o operador.
if ! ssh "${ssh_opts[@]}" ci@127.0.0.1 \
    "sudo -n test -d /tmp/crias-qemu-minecraft && sudo -n tar -C /tmp -czf - crias-qemu-minecraft" \
    > "$log_dir/minecraft-logs.tar.gz" 2> "$log_dir/minecraft-log-collection.log"; then
    echo "FAIL: QEMU concluido, mas log Minecraft nao foi coletado (ver minecraft-log-collection.log)" >&2
    exit 1
fi
if ! tar -tzf "$log_dir/minecraft-logs.tar.gz" | grep -Fxq 'crias-qemu-minecraft/forge-1.20.1.log'; then
    echo 'FAIL: artefato QEMU sem log completo Forge 1.20.1' >&2
    exit 1
fi
echo "PASS: logs individuais Minecraft coletados e validados no QEMU"
# Reuse the same guest only after all baseline checks and log collection.
if [ -n "${CRIAS_HUB_INSTALLER:-}" ]; then
    test -x "$CRIAS_HUB_INSTALLER"
    expected_sha="$(sha256sum "$CRIAS_HUB_INSTALLER" | cut -d ' ' -f 1)"
    scp -q -i "$tmp/key" -P 2222 -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null "$CRIAS_HUB_INSTALLER" ci@127.0.0.1:/tmp/crias-hubctl
    ssh "${ssh_opts[@]}" ci@127.0.0.1 \
        "sudo -n bash /tmp/crias-repo/tests/qemu/hub-install.sh $expected_sha" 2>&1 | tee "$log_dir/hub-install.log"
fi
vm_success=true

