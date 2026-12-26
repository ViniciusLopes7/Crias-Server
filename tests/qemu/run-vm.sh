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
firmware=/usr/share/OVMF/OVMF
if [ -f "${firmware}_CODE_4M.fd" ]; then
    code="${firmware}_CODE_4M.fd"
    cp "${firmware}_VARS_4M.fd" "$tmp/vars.fd"
else
    code="${firmware}_CODE.fd"
    cp "${firmware}_VARS.fd" "$tmp/vars.fd"
fi
accel=tcg
cpu=max
if [ -r /dev/kvm ] && [ -w /dev/kvm ]; then accel=kvm; cpu=host; fi
qemu-system-x86_64 -machine q35,accel="$accel" -cpu "$cpu" -smp 2 -m 2048 \
    -drive if=pflash,format=raw,readonly=on,file="$code" \
    -drive if=pflash,format=raw,file="$tmp/vars.fd" \
    -drive if=virtio,format=qcow2,file="$tmp/$image" \
    -drive if=virtio,format=raw,file="$tmp/seed.img" \
    -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2222-:22 -device virtio-net-pci,netdev=net0 \
    -nographic > "$tmp/serial.log" 2>&1 &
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
bash "$root/tests/qemu/hub-run.sh" "$tmp/key" "$log_dir"
vm_success=true
