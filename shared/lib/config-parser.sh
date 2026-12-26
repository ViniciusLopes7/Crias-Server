#!/bin/bash

# Shared config parsing helpers used by the root installer and tests.

OVERRIDABLE_VARS=(
    SERVER_TYPE
    FORCE_HARDWARE_TIER
    INSTALL_TAILSCALE
    APPLY_SYSTEM_TUNING
    SYSTEM_TUNING_SCOPE
    CRIAS_TUNE_CPU_GOVERNOR
    CRIAS_TUNE_BLOCK_DEVICE
    CLEANUP_OTHER_STACK
    DRY_RUN
    NON_INTERACTIVE
    VIRT_TUNING_BEHAVIOR
    HW_LOW_TIER_MAX_RAM_MB
    HW_LOW_TIER_MAX_CPU_CORES
    HW_MID_TIER_MAX_RAM_MB
    HW_MID_TIER_MAX_CPU_CORES
    MINECRAFT_USER
    MINECRAFT_SERVER_DIR
    MINECRAFT_PORT
    MINECRAFT_ONLINE_MODE
    MINECRAFT_MOTD
    MINECRAFT_VERSION
    MINECRAFT_LOADER
    MINECRAFT_INSTALL_MODPACK
    MINECRAFT_ADRENALINE_VERSION
    MINECRAFT_INSTALL_QOL_MODS
    MINECRAFT_QOL_MODS
    MINECRAFT_EXTRA_MODS
    MINECRAFT_SYNC_CHUNK_WRITES
    MINECRAFT_MODPACK_SOURCE
    MINECRAFT_MODPACK_SLUG
    MINECRAFT_MODPACK_FILE
    MINECRAFT_MODPACK_URL
    MINECRAFT_SERVER_ICON_URL
    MINECRAFT_INSTALL_TIMEOUT_SECONDS
    ACCEPT_EULA
    TERRARIA_USER
    TERRARIA_SERVER_DIR
    TERRARIA_PORT
    TERRARIA_WORLD_NAME
    TERRARIA_MOTD
    TERRARIA_DOWNLOAD_URL
    BACKUP_RETENTION_DAYS
    BACKUP_ZSTD_LEVEL
    BACKUP_REQUIRE_CONSISTENT
    BACKUP_REMOTE_PATH
    BACKUP_NOTIFY_WEBHOOK
    MINECRAFT_MODS_STRICT
    TERRARIA_MODS_STRICT
    TML_STEAMCMD_TIMEOUT
    INSTALL_AGENT
    INSTALL_SSH
    SSH_USER
    INSTALL_MONITOR_TOOLS
    TERRARIA_USE_TMODLOADER
    TERRARIA_TMODLOADER_VERSION
    TERRARIA_TMODLOADER_MODS
)

capture_env_overrides() {
    local var_name
    local has_name
    local value_name

    for var_name in "${OVERRIDABLE_VARS[@]}"; do
        has_name="ENV_HAS_${var_name}"
        value_name="ENV_VALUE_${var_name}"

        if [[ -v $var_name ]]; then
            printf -v "$has_name" '%s' "true"
            printf -v "$value_name" '%s' "${!var_name}"
        else
            printf -v "$has_name" '%s' "false"
        fi
    done
}

# Safely set a dynamic variable name (no export — variável fica local ao shell).
set_config_var() {
    local __key="$1"
    local __val="$2"

    printf -v "$__key" '%s' "$__val"
}

restore_env_overrides() {
    local var_name
    local has_name
    local value_name

    for var_name in "${OVERRIDABLE_VARS[@]}"; do
        has_name="ENV_HAS_${var_name}"
        value_name="ENV_VALUE_${var_name}"

        if [ "${!has_name}" = "true" ]; then
            printf -v "$var_name" '%s' "${!value_name}"
        fi
    done
}

apply_config_with_env_precedence() {
    local config_file="${1:-}"

    # Capture current environment state (idempotent).
    capture_env_overrides
    load_config_file "$config_file"
    restore_env_overrides
}

load_config_file() {
    local config_file="${1:-}"

    if [ -z "$config_file" ]; then
        return 0
    fi

    if [ -f "$config_file" ]; then
        while IFS= read -r line || [ -n "$line" ]; do
            local __trim
            __trim="${line%%[![:space:]]*}"
            line="${line#"$__trim"}"
            __trim="${line##*[![:space:]]}"
            line="${line%"$__trim"}"

            [ -z "$line" ] && continue
            [[ "$line" == \#* ]] && continue

            if [[ "$line" =~ ^([A-Za-z_][A-Za-z0-9_]*)=(.*)$ ]]; then
                local key="${BASH_REMATCH[1]}"
                local value="${BASH_REMATCH[2]}"

                # Reject variable names that could hijack shell execution.
                case "$key" in
                    PATH|IFS|BASH_ENV|ENV|SHELLOPTS|HOME|USER|SHELL|LD_PRELOAD|LD_LIBRARY_PATH|PYTHONPATH|\
                    FUNCNAME|BASH_ALIASES|PROMPT_COMMAND|BASH_CMDS|DIRSTACK|GLOBIGNORE|INPUTRC|RC_URL|\
                    TERM|COLUMNS|LINES|SHLVL|OPTERR|OPTIND|ORACLE_HOME|JAVA_HOME|PERL5LIB|RUBYLIB|NODE_PATH|\
                    PS1|PS2|PS3|PS4|EUID|UID|PPID|BASH_VERSINFO|BASH_LINENO|BASH_SOURCE|LINENO|RANDOM|\
                    SRANDOM|SECONDS|PIPESTATUS|MAPFILE)
                        printf '[AVISO] Variavel perigosa %q ignorada em %s\n' "$key" "$config_file" >&2
                        continue
                        ;;
                esac

                if [ -z "$value" ]; then
                    continue
                fi

                if [[ "$value" == '"'*'"' ]] || [[ "$value" == "'"*"'" ]]; then
                    value="${value:1:${#value}-2}"
                fi

                # set_config_var usa printf -v '%s' que não interpreta
                # command substitution nem expansão de variáveis, então
                # $(, ${, e ` são tratados como literais (sem escaping).
                # A validação de variáveis perigosas (case acima) protege
                # contra hijack de PATH/IFS/etc.

                set_config_var "$key" "$value"
            else
                printf '%s\n' "Linha ignorada em ${config_file} (formato invalido): ${line}" >&2
            fi
        done < "$config_file"
    fi
}
