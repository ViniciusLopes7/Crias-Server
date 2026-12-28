# Hub Go C03 RC4 para Arch Linux x86-64

Este guia cobre a pré-release RC4. Para usar `hub` e Tab, veja [como obter a RC5](hub-arch.md#pelo-repositório).

Esta candidata é destinada a testes no hardware real. Faça backup dos mundos e use uma conta comum. A publicação mantém o canal estável do Crias-Server.

## Instalação rápida da RC4

Use uma conta comum no Arch Linux x86-64 com `curl` e `sha256sum`. O comando baixa a [pré-release C03 RC4](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc4) em uma pasta nova, confere o SHA-256 e abre o assistente. Execute sem sudo.

```sh
(cd "$(mktemp -d "$HOME/crias-XXXXXXXX")" && curl --fail-early -fsSLO 'https://github.com/ViniciusLopes7/Crias-Server/releases/download/hub-c03-rc4/crias-install{,.sha256}' && sha256sum -c crias-install.sha256 && chmod 700 crias-install && ./crias-install -guided)
```

O destino padrão é `~/.local/share/crias-hub`. Se já houver uma instalação nativa, use `./crias-install -update -guided` na pasta do novo instalador conferido. Para isolar o teste, acrescente `-root "$HOME/crias-rc4-lab"`. A opção `preparar` instala um controlador compartilhado pelo host, mesmo com uma pasta de teste. Enter pula essa etapa.

Para conferir a versão, diagnosticar o Arch e reabrir o menu na instalação padrão, execute

```sh
bin="$HOME/.local/share/crias-hub/native/bin"
"$bin/crias-hubctl" --version
"$bin/crias-tui-next" --version
"$bin/crias-hubctl" arch-validate
"$bin/crias-hubctl" welcome
```

## Alternativa pelo ZIP

Baixe `hub-native.zip`, `SHA256SUMS` e `SOURCE_COMMIT` da mesma pré-release para uma pasta nova. Use o roteiro abaixo com `unzip` disponível. O arquivo de somas também lista o instalador opcional.

```bash
set -eu
sha256sum -c --ignore-missing SHA256SUMS
rev=$(cat SOURCE_COMMIT)
hash=$(awk '$2 == "hub-native.zip" {print $1}' SHA256SUMS)
lab=$(mktemp -d "$HOME/crias-rc4.XXXXXXXX")
unzip -q hub-native.zip -d "$lab/source"
ctl="$lab/source/bin/crias-hubctl"
"$ctl" native-install -root "$lab" -file "$PWD/hub-native.zip" -sha256 "$hash"
bin="$lab/native/bin"
"$bin/crias-hubctl" native-status -root "$lab"
for tool in crias-hubctl crias-tui-next; do
  test "$("$bin/$tool" --version)" = "$tool C03 RC4 $rev"
done
printf 'Instalação de teste em %s\n' "$lab"
"$bin/crias-hubctl" arch-validate > "$lab/arch-report.json"
"$bin/crias-tui-next" --telemetry
```

## Atualização e recuperação

Guarde o ZIP e o controlador externo. Para testar uma revisão posterior, verifique o novo pacote em outra pasta e use `native-update` na mesma raiz. Uma instalação inicial ainda não tem geração anterior. Após uma atualização, `"$ctl" native-rollback -root "$lab"` recupera o par anterior de binários. Esse comando não recupera mundos. Use o backup da instância para isso.

## Escopo e critérios de promoção

O ZIP contém apenas o painel e o controlador em Go. A instalação nativa não requer Bash no destino. O roteiro usa ferramentas de terminal para conferência e extração. O instalador rápido da RC4 oferece o menu interativo em Go. Use `host-plan` para conferir dependências, `host-install` para aplicá-las e o painel de instâncias para instalar pacotes. Contas e serviços do sistema exigem configuração explícita. Java, pacman, systemd e journalctl continuam necessários conforme a operação.

O [registro de homologação da RC4](hub-rc4-audit.md) distingue o teste no Arch com systemd do ciclo de modpack real em Linux. A aprovação de uma revisão não se estende automaticamente a outras compilações. Antes de promover a candidata, confira login online e estabilidade com jogadores no hardware de destino.

Consulte a [operação no Arch](hub-arch.md), o [gerenciamento de instâncias](hub-offline.md) e a [paridade administrativa](hub-paridade.md).
