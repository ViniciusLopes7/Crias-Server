# Hub Go C03 RC3 para Arch Linux x86-64

Esta candidata é destinada a testes em uma conta comum, com dados descartáveis. O número RC3 identifica o Hub. O commit identifica a compilação exata. A candidata não altera o canal estável do Crias-Server.

## Instalação rápida da RC3

Em uma pasta com os dois arquivos conferidos da candidata, use `sha256sum -c crias-install.sha256 && chmod 700 crias-install && ./crias-install` como usuário comum. O menu oferece uma nova instância, o painel e Terraria. No painel, use `o` para revisar recursos e `t` para telemetria. A validação QEMU gera somente diagnósticos. O roteiro de ZIP abaixo se refere ao workflow de empacotamento separado.

## Obter e conferir

Na branch `feat/instances-lab`, o workflow manual **Hub experimental test package** gera o artefato `crias-hub-c03-rc3-linux-amd64-<commit>`. Mantenha `publish_preview` desligado. A geração de artefatos depende do sucesso das verificações do pacote. O artefato nativo expira em sete dias.

Extraia o artefato do Actions em uma pasta nova. Confira o arquivo SOURCE_COMMIT com a revisão da execução no GitHub. O SHA-256 detecta danos no ZIP. Ele não prova a origem se vier junto de um pacote não confiável. Use apenas uma execução de confiança.

Dentro da pasta extraída, execute em um terminal, sem sudo. O roteiro cria uma instalação exclusiva para o teste.

```bash
set -eu
sha256sum -c SHA256SUMS
rev=$(cat SOURCE_COMMIT)
hash=$(awk '$2 == "hub-native.zip" {print $1}' SHA256SUMS)
lab=$(mktemp -d "$HOME/crias-rc3.XXXXXXXX")
unzip -q hub-native.zip -d "$lab/source"
ctl="$lab/source/bin/crias-hubctl"
"$ctl" native-install -root "$lab" -file "$PWD/hub-native.zip" -sha256 "$hash"
bin="$lab/native/bin"
"$bin/crias-hubctl" native-status -root "$lab"
for tool in crias-hubctl crias-tui-next; do
  test "$("$bin/$tool" --version)" = "$tool C03 RC3 $rev"
done
printf 'Instalação de teste em %s\n' "$lab"
"$bin/crias-hubctl" arch-validate > "$lab/arch-report.json"
"$bin/crias-tui-next" --telemetry
```

## Atualização e recuperação

Guarde o ZIP e o controlador externo. Para testar uma revisão posterior, verifique o novo pacote em outra pasta e use `native-update` na mesma raiz. Uma instalação inicial ainda não tem geração anterior. Após uma atualização, `"$ctl" native-rollback -root "$lab"` recupera o par anterior de binários. Esse comando não recupera mundos. Use o backup da instância para isso.

## Escopo e critérios de promoção

O ZIP contém apenas o painel e o controlador em Go. A instalação nativa não requer Bash no destino. O roteiro usa ferramentas de terminal para conferência e extração. O instalador rápido da RC3 oferece o menu interativo em Go. Use `host-plan` para conferir dependências, `host-install` para aplicá-las e o painel de instâncias para instalar pacotes. Contas e serviços do sistema exigem configuração explícita. Java, pacman, systemd e journalctl continuam necessários conforme a operação.

O [registro de homologação da RC3](hub-rc3-validation.md) distingue o teste no Arch com systemd do ciclo de modpack real em Linux. A aprovação de uma revisão não se estende automaticamente a outras compilações. Antes de promover a candidata, confira login online e estabilidade com jogadores no hardware de destino.

Consulte a [operação no Arch](hub-arch.md), o [gerenciamento de instâncias](hub-offline.md) e a [paridade administrativa](hub-paridade.md).
