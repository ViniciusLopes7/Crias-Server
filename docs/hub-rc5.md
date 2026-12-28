# Instalar um pacote do Hub C03 RC5

Este roteiro acompanha o artefato para Arch Linux x86-64. Use uma conta comum. A revisão homologada no QEMU é `94653ae16082e070161de9ac43c45731122c5b8f`. Compare o commit completo para distinguir pacotes com a mesma versão.

## Antes de executar

Extraia o artefato em uma pasta nova. Dentro dela, confira a revisão e as somas. Se estiver atualizando, pare as sessões e guarde uma cópia externa dos mundos e do catálogo.

```sh
cat SOURCE_COMMIT
sha256sum -c SHA256SUMS
```

Confira se `crias-install` e `hub-native.zip` passaram. Se a origem ou a revisão não for a esperada, interrompa a instalação.

## Escolha uma opção

Dê permissão de execução com `chmod 700 crias-install`. Use **um** dos comandos abaixo.

| Objetivo | Comando |
| --- | --- |
| Instalar e abrir o assistente | `./crias-install -guided` |
| Atualizar na raiz padrão | `./crias-install -update -guided` |
| Testar sem alterar o atalho do terminal | `./crias-install -root "$HOME/crias-rc5-lab" -no-shell -no-open` |

Se o Hub já usava uma raiz personalizada, acrescente `-root` com o mesmo caminho absoluto ao atualizar. A cópia administrativa em `/usr/local/bin/crias-hubctl` é opcional e compartilhada pelo host.

## Conferir o resultado

Na instalação padrão, abra um novo Bash. Confira `hub version` contra `SOURCE_COMMIT`, execute `hub doctor` e abra `hub`. Use Tab para completar comandos e IDs. Se escolheu o teste isolado, use o controlador diretamente.

```sh
raiz="$HOME/crias-rc5-lab"
"$raiz/native/bin/crias-hubctl" welcome -root "$raiz"
```

O catálogo local e o serviço systemd mantêm mundos independentes. Confira a cópia em uso antes de criar um backup ou restaurar uma geração.
