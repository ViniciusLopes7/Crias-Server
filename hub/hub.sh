#!/usr/bin/env bash
# Este arquivo é o instalador da página, sem o trecho de redirecionamento HTML.
# Confira o fim do arquivo local antes de iniciar a instalação.
if [[ ! -f $0 ]] || ! body=$(<"$0") || [[ $body != *'crias_rc7 # FIM_RC7' ]]; then
    echo 'Crias Hub · Arquivo incompleto. Baixe hub.sh novamente.' >&2
    exit 1
fi
unset body
# Crias Hub C03 RC7 · Linux x86-64
# https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc7
crias_rc7() (
    set -eu
    umask 077
    fail() { printf 'Crias Hub · %s\n' "$*" >&2; exit 1; }
    [ "$EUID" -ne 0 ] || fail 'Use sua conta comum, sem sudo.'
    [[ $OSTYPE == linux* && $HOSTTYPE == x86_64 ]] || fail 'A RC7 requer Linux x86-64.'
    [[ "$HOME" = /* && "$HOME" != / && -w "$HOME" ]] || fail 'Confira sua pasta pessoal.'
    tty=false
    if [[ -t 1 ]] && (: </dev/tty) 2>/dev/null; then tty=true; fi

    # Só nomes fixos podem entrar na transação, inclusive no caminho via su.
    inventory() {
        local tool core=false
        missing=()
        packages=()
        for tool in uname sha256sum mktemp chmod rm readlink; do
            if ! type -P "$tool" >/dev/null; then
                missing+=("$tool")
                core=true
            fi
        done
        if "$core"; then packages+=(coreutils); fi
        if ! type -P curl >/dev/null; then
            missing+=(curl)
            packages+=(curl)
        fi
        if [[ -f /etc/arch-release && ! -s /etc/ssl/certs/ca-certificates.crt && ! -s /etc/ssl/cert.pem ]]; then
            missing+=('certificados TLS')
            packages+=(ca-certificates ca-certificates-mozilla)
        fi
    }
    inventory
    if (( ${#missing[@]} )); then
        printf 'Crias Hub · Faltam %s\n' "${missing[*]}"
        printf 'Pacotes do Arch Linux · %s\n' "${packages[*]}"
        [[ -f /etc/arch-release && -x /usr/bin/pacman ]] ||
            fail 'A instalação automática requer Arch Linux com pacman. Instale os requisitos e tente novamente.'
        # Sem --needed, o pacman também recupera executáveis de pacotes já registrados.
        printf 'Comando proposto · /usr/bin/pacman -S %s\n' "${packages[*]}"
        "$tty" || fail 'Sem terminal para confirmar. Execute novamente em um terminal interativo.'
        if [[ -x /usr/bin/sudo ]]; then
            admin=(/usr/bin/sudo -- /usr/bin/pacman -S "${packages[@]}")
            echo 'Apenas a instalação dos pacotes usará sudo.'
        elif [[ -x /usr/bin/su ]]; then
            admin=(/usr/bin/su --login root -c "/usr/bin/pacman -S ${packages[*]}")
            echo 'Sem sudo. O su pedirá a senha de root para instalar os pacotes.'
        else
            fail 'Sem sudo ou su. Peça ao administrador para executar o comando proposto.'
        fi
        echo 'O pacman poderá reinstalar pacotes registrados e solicitar outra confirmação.'
        IFS= read -r -p 'Digite instalar para continuar ou Enter para cancelar: ' answer </dev/tty ||
            fail 'Confirmação não recebida. Instalação cancelada.'
        [[ "$answer" == instalar ]] || fail 'Instalação cancelada. Nenhum pacote foi solicitado.'
        (umask 022; "${admin[@]}" </dev/tty) || fail 'Falha ou cancelamento no pacman. Confira a mensagem acima e tente novamente.'
        hash -r
        inventory
        if (( ${#missing[@]} )); then
            fail "Ainda faltam ${missing[*]}. Confira os pacotes e o PATH antes de tentar novamente."
        fi
    fi
    [[ "$(uname -sm)" == 'Linux x86_64' ]] || fail 'A RC7 requer Linux x86-64.'

    root="$HOME/.local/share/crias-hub"
    hub="$HOME/.local/bin/hub"
    expected='hub C03 RC7 be96a885bb9643d7d9eaca99d06fc3aa246c4b39'
    sha='5b9521aa1b7ae3e7a748bb4119c85396c2fc600353728a3b23ee06ef5b4b1596'
    url='https://github.com/ViniciusLopes7/Crias-Server/releases/download/hub-c03-rc7/crias-install'
    ctl="$root/native/bin/crias-hubctl"
    # A RC7 avisa quando o registro do shell falha, mas retorna zero.
    # Execute essa etapa separadamente para observar o resultado real.
    register_rc7() {
        [[ -x "$ctl" && -x "$root/native/bin/crias-tui-next" ]] &&
            "$ctl" native-status -root "$root" >/dev/null ||
            fail 'Instalação incompleta ou alterada. Confira os arquivos do Hub antes de continuar.'
        "$ctl" hub shell install ||
            fail 'Integração do terminal incompleta. Confira o erro acima e repita a instalação para tentar o registro novamente.'
        [[ "$(readlink "$hub")" == "$ctl" ]] &&
            current=$("$hub" version) && [[ "$current" == "$expected" ]] ||
            fail 'Confira o registro do comando hub e a versão instalada.'
    }
    fresh=true
    args=(-no-open -no-shell)
    if [[ -e "$hub" || -L "$hub" ]]; then
        [[ "$(readlink "$hub")" == "$root/native/bin/crias-hubctl" && -x "$hub" ]] ||
            fail 'Já existe outro hub ou uma instalação personalizada. Use o atualizador dessa instalação.'
        current=$("$hub" version) || fail 'Não consegui identificar a instalação existente.'
        if [[ "$current" == "$expected" ]]; then
            register_rc7
            echo 'RC7 já instalada. Digite hub em um novo terminal.'
            exit 0
        fi
        [[ "$current" =~ ^hub\ C03\ RC[4-6]\ [a-f0-9]{40}$ ]] ||
            fail 'Versão diferente da esperada. Instalação preservada.'
        "$tty" || fail 'Abra um terminal interativo para confirmar a atualização.'
        echo "Versão atual · $current"
        echo 'Feche os jogos locais e guarde uma cópia externa dos dados.'
        read -r -p 'Digite atualizar para instalar a RC7 ou Enter para cancelar: ' answer </dev/tty
        [[ "$answer" == atualizar ]] || { echo 'Instalação preservada.'; exit 0; }
        fresh=false
        args+=(-update)
    elif [[ ! -L "$hub" && -x "$ctl" && -f "$ctl" ]] &&
         [[ "$(sha256sum < "$ctl")" == '101b4d428b382fcbdbfdef175b2ec173ce9fae23a5e143b3c158d9c93b82a2c3  -' ]]; then
        # Interrupção entre a instalação da RC7 oficial e a criação do atalho.
        "$tty" || fail 'Atalho ausente. Abra um terminal para confirmar o registro.'
        read -r -p 'RC7 sem atalho. Digite registrar para ativar hub ou Enter para cancelar: ' answer </dev/tty
        [[ "$answer" == registrar ]] || { echo 'Instalação preservada.'; exit 0; }
        register_rc7
        echo 'RC7 já instalada. Digite hub em um novo terminal.'
        exit 0
    elif [[ -e "$root/native" || -L "$root/native" || -e "$root/.crias-native" ]] || command -v hub >/dev/null; then
        fail 'Outra instalação detectada. Confira a origem antes de atualizar.'
    fi

    tmp=$(mktemp -d "$HOME/.crias-rc7.XXXXXXXX")
    trap 'rm -rf -- "$tmp"' EXIT
    echo 'Baixando Crias Hub RC7 · Amethyst Grafite…'
    curl -q -fsSL --proto '=https' --proto-redir '=https' --retry 3 --connect-timeout 20 --max-time 600 -o "$tmp/crias-install" "$url"
    (cd "$tmp" && printf '%s  crias-install\n' "$sha" | sha256sum -c -) || fail 'Arquivo inválido. Instalação interrompida.'
    chmod 700 "$tmp/crias-install"
    echo 'Instalando arquivos do Hub…'
    "$tmp/crias-install" "${args[@]}" >/dev/null
    register_rc7
    rm -rf -- "$tmp"
    trap - EXIT
    echo 'RC7 instalada. Em um novo terminal, digite hub.'
    if "$tty" && "$fresh"; then "$hub" setup </dev/tty; fi
)
crias_rc7 # FIM_RC7
