# Homologação em Arch Linux com QEMU

A [execução #405](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52364905556) aprovou a [RC5](hub-rc5-audit.md) com um único job. O workflow isolado conferiu o código do commit `94653ae` em uma VM Arch Cloud de 3 GiB e duas vCPUs.

## O que os logs comprovam

| Arquivo em `qemu-arch-logs` | Evidência |
| --- | --- |
| `arch-report.json` | Revisão do binário e verificações do host. |
| `hub-instances.log` | Perfis, conflitos, prévia, integridade, atualização interrompida e recuperação. |
| `hub-install.log` | Assistente, pacman, permissões, cotas, journal, implantação e recuperação de falha da JVM de teste. |
| `reboot.log` | Mudança de boot, resposta da JVM, atalho, catálogo, mundos sintéticos, configurações, backup e restauração Terraria. |
| `serial.log` | Saída da VM para investigar falhas de inicialização. |

## Repetir em outra revisão

Uma execução consome minutos do Actions. Na branch que contém o [workflow](../.github/workflows/ci.yml), use a opção manual `validate_hub_install=true` com `create_release=false`. O fluxo manual inclui a classificação do escopo e o job da VM. A combinação com publicação é rejeitada.

```sh
gh workflow run ci.yml --ref feat/instances-lab -f validate_hub_install=true -f create_release=false
```

Esse comando testa a ponta da branch no momento do disparo. Compare o SHA com o relatório antes de associar o resultado à sua revisão. Os scripts de [tests/qemu](../tests/qemu) são exclusivos do ambiente descartável e alteram pacotes, serviços e a inicialização da VM.

O teste usa uma classe Java que responde ao protocolo de status e um mundo sintético Terraria. A imagem Cloud já tem infraestrutura de inicialização e acesso remoto. Para medir o jogo com carga real, siga o [roteiro físico](hub-c03-host-validation.md).
