#!/bin/bash
# Test fixture for an isolated, unprivileged HOME. No Minecraft process.
set -euo pipefail
test "$(id -u)" != 0
cd "$HOME"
hub="$HOME/.local/bin/hub"
data="$HOME/hub-fixture"
test -x "$hub"
test "$(grep -Fc '>>> Crias Hub >>>' .bashrc)" = 1
# Read the installed profile in a new interactive shell instead of sourcing it
# in this script. Arch's default .bashrc returns early in noninteractive shells.
bash -ic '[[ $(command -v hub) == "$HOME/.local/bin/hub" ]] && complete -p hub && hub version'
"$hub" version | grep -E '^hub C03 RC7-dev [0-9a-f]{40}$'
if [[ "$1" == seed ]]; then
    mkdir -m700 "$data" "$data/vault"
    for id in alpha beta; do
        dir="$data/$id"
        mkdir -m700 "$dir" "$dir/world" "$dir/config"
        "$hub" profile "$id" > "$dir.json"
        jq -r '"server-port=\(.Game)\nrcon.port=\(.RCON)\nquery.port=\(.Query)"' "$dir.json" > "$dir/server.properties"
        printf 'world-%s\n' "$id" > "$dir/world/level.dat"
        printf 'custom-%s\n' "$id" > "$dir/config/test.toml"
        mkdir -p "$dir/serverconfig" "$dir/kubejs/config" "$dir/world/serverconfig"
        for sub in serverconfig kubejs/config world/serverconfig; do
            printf '%s-%s\n' "$id" "$sub" > "$dir/$sub/local.json"
        done
        "$hub" import "$dir.json" "$dir" > "$dir.generation"
    done
    "$hub" backup alpha > "$data/token"
    "$hub" archive alpha "$data/vault" "$(<"$data/token")" > "$data/archive.json"
else
    test "$1" = verify
fi
test "$("$hub" __complete backup)" = $'alpha\nbeta'
for id in alpha beta; do
    dir=$("$hub" path "$id")
    test "${dir##*/}" = "$(<"$data/$id.generation")"
    cmp "$data/$id/world/level.dat" "$dir/world/level.dat"
    for file in config/test.toml serverconfig/local.json kubejs/config/local.json world/serverconfig/local.json; do
        cmp "$data/$id/$file" "$dir/$file"
    done
done
"$hub" versions alpha | jq -e --arg token "$(<"$data/token")" '.backups | has($token)'
zip=$(jq -er .name "$data/archive.json")
sha=$(jq -er .sha256 "$data/archive.json")
"$hub" verify "$data/vault/$zip" "$sha" >/dev/null
echo 'PASS: RC7-dev CLI, completion, worlds, settings and backup'
