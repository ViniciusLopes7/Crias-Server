# Instalar um pacote do Hub C03 RC5

Este roteiro acompanha o artefato para Arch Linux x86-64. Use uma conta comum. A revisão homologada no QEMU é `94653ae16082e070161de9ac43c45731122c5b8f`. Compare o commit completo para distinguir pacotes com a mesma versão.

## Antes de executar

Baixe os cinco arquivos da [pré-release](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc5) em uma pasta nova. Para isso, use o bloco abaixo e continue no mesmo terminal. Os arquivos automáticos de código-fonte do GitHub não são necessários.

```sh
pasta=$(mktemp -d "$HOME/crias-rc5-XXXXXXXX") &&
  cd "$pasta" &&
  curl --fail-early -fsSLO 'https://github.com/ViniciusLopes7/Crias-Server/releases/download/hub-c03-rc5/{crias-install,crias-install.sha256,hub-native.zip,SHA256SUMS,SOURCE_COMMIT}'
```

Confira a revisão e as somas. Se estiver atualizando, pare as sessões e guarde uma cópia externa dos mundos e do catálogo.

```sh
cat SOURCE_COMMIT
sha256sum -c SHA256SUMS
```

Confira se `crias-install`, `hub-native.zip` e `SOURCE_COMMIT` passaram. O SHA-256 do instalador publicado é `92a0977ed4697fcc76d486003049812556721a111b701416231c60d8d683edb4`. Se a origem ou a revisão não for a esperada, interrompa a instalação.

## Escolha uma opção

Dê permissão de execução com `chmod 700 crias-install`. Use **um** dos comandos abaixo.

| Objetivo | Comando |
| --- | --- |
| Instalar e abrir o assistente | `./crias-install -guided` |
| Atualizar na raiz padrão | `./crias-install -update -guided` |
| Testar sem alterar o atalho do terminal | `./crias-install -root "$HOME/crias-rc5-lab" -no-shell -no-open` |

Se o Hub já usava uma raiz personalizada, acrescente `-root` com o mesmo caminho absoluto ao atualizar. A cópia administrativa em `/usr/local/bin/crias-hubctl` é opcional e compartilhada pelo host.

## Quem vem do Bash

A opção `-update` é para instalações nativas em Go. No notebook com a versão Bash, escolha o teste isolado. Mantenha a instalação antiga e os backups. A opção `-no-shell` evita trocar o atalho da conta. Pule a preparação administrativa e os ajustes do host durante esse teste. Não execute as duas cópias nas mesmas portas ou sobre o mesmo mundo.

## Conferir o resultado

Na instalação padrão, abra um novo Bash. Confira `hub version` contra `SOURCE_COMMIT`, execute `hub doctor` e abra `hub`. Use Tab para completar comandos e IDs. Se escolheu o teste isolado, use o controlador diretamente.

```sh
raiz="$HOME/crias-rc5-lab"
"$raiz/native/bin/crias-hubctl" welcome -root "$raiz"
```

O catálogo local e o serviço systemd mantêm mundos independentes. Confira a cópia em uso antes de criar um backup ou restaurar uma geração.
