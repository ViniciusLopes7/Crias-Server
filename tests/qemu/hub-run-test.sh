#!/bin/bash
# Exercise host orchestration without network, root or QEMU.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export CRIAS_HUB_SEED=/bin/true CRIAS_HUB_QUICK=/bin/true CRIAS_HUB_INSTALLER=/bin/true CRIAS_HUB_TUI=/bin/true CRIAS_HUB_SYSTEMD_TEST=/bin/true CRIAS_HUB_INSTANCES_TEST=/bin/true
export GITHUB_SHA=abcd
export PATH="$tmp:$PATH"
ln -s /bin/true "$tmp/scp"
ln -s /bin/true "$tmp/sleep"
cat > "$tmp/ssh" <<'MOCK'
#!/bin/bash
case "${!#}" in
    *arch-validate*)
        jq -n -c --arg mode "$SCENARIO" '{Revision:(if $mode=="revision" then "bad" else "abcd" end), Checks:[range(9)|{OK:($mode!="failed")}]}'
        ;;
    *hub-instances.test*)
        [[ "$SCENARIO" != instances ]] || exit 1
        [[ "$SCENARIO" != missing ]] || exit 0
        names=${!#}
        names=${names#*Test(}
        names=${names%%)*}
        IFS='|' read -ra probes <<< "$names"
        printf -- '--- PASS: Test%s (0.01s)\n' "${probes[@]}"
        ;;
    *boot_id*) if [[ -f ready && "$SCENARIO" != stuck ]]; then echo boot2; else echo boot1; fi ;;
    *systemd-run*) touch ready ;;
    *prepare*) [[ "$SCENARIO" != installer ]] ;;
    *verify*) [[ "$SCENARIO" != restore ]] ;;
    *) exit 2 ;;
esac
MOCK
chmod 700 "$tmp/ssh"
for mode in ok revision failed instances missing installer stuck restore; do
    if SCENARIO="$mode" bash "$here/hub-run.sh" "$tmp/key" "$tmp" >"$tmp/log" 2>&1; then
        test "$mode" = ok
        grep -q 'boot1 -> boot2' "$tmp/reboot.log"
    else
        if [[ "$mode" == ok ]]; then cat "$tmp/log"; exit 1; fi
    fi
    echo "PASS: $mode"
done
