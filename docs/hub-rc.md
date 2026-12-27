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

O ZIP contém apenas o painel e o controlador em Go. A instalação nativa não requer Bash no destino. O roteiro usa ferramentas de terminal para conferência e extração. A RC2 remove os scripts do produto e os comandos admin-stage, admin-apply, admin-status e admin-rollback. O instalador interativo antigo foi retirado. Use host-plan para conferir dependências, host-install para aplicá-las e o painel de instâncias para instalar pacotes. Contas e serviços do sistema exigem configuração explícita. Java, pacman, systemd e journalctl continuam necessários conforme a operação.

A [execução 404](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/51959018543) validou a base anterior 3584676 em Arch com QEMU. A VM verificou o perfil de lançamento sem iniciar o Minecraft. Antes de promover a candidata, valide o artefato da revisão exata no Arch e faça um ciclo com duas versões de um modpack real em uma instância descartável. Confirme início, salvamento, parada, atualização, reinício, rollback e isolamento de uma segunda instância. Preserve os logs e confira o mundo após cada transição.

Consulte no repositório os roteiros em `docs/hub-arch.md`, `docs/hub-offline.md` e `docs/hub-paridade.md`.
