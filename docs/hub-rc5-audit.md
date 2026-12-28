# C03 RC5 homologada no Arch em QEMU

A [pré-release RC5](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc5) usa a revisão homologada `94653ae`. A [execução de publicação](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52375801204) conferiu a instalação, a reaplicação da RC5 e os hashes dos arquivos baixados. A [CLI](hub-cli.md) inclui sugestões no terminal. Em um novo Bash, abra o painel com `hub` ou digite `hub backup ` e pressione Tab para listar as instâncias.

## O que muda

- O painel e `hub profile` usam o mesmo cálculo para reduzir o perfil às cotas de CPU e RAM do host. O diagnóstico confere a folga para uma nova JVM. Se faltar memória disponível, o Hub só tenta reiniciar uma unidade já ativa dentro das cotas.
- Em um host de 1536 MiB com reserva de 512 MiB, sobram até 1024 MiB para o jogo, incluindo a memória da JVM fora do heap. A reserva é uma regra de planejamento. O consumo real depende do sistema, dos serviços e do modpack.
- A atualização compara os valores originais, os ajustes locais e a nova distribuição em `config`, `defaultconfigs`, `serverconfig` e `kubejs/config`. Uma alteração incompatível com a base registrada bloqueia a substituição. Em importações sem histórico, revise a prévia e mantenha um backup. Scripts e mods antigos ficam fora dessa cópia de configurações.
- A verificação e a extração dos arquivos de sobreposição do MRPack usam blocos de 32 KiB e conferem tamanho e CRC. Esse valor cobre o buffer de leitura. O pacote e os downloads ainda consomem memória adicional.

## Evidências do sandbox

- A suíte Go passou em 286 testes de primeiro nível. Quatro testes dependem da VM. Também foram verificados conflitos, cancelamento, recuperação de atualização interrompida, espaço em disco, limites de recursos e isolamento.
- Instalação sem ferramentas no PATH, repetição da instalação e atualização a partir da revisão de desenvolvimento anterior à RC5. O teste usou dois mundos sintéticos, arquivos de configuração distintos e um backup arquivado e verificado por SHA-256. O instalador público da tag RC4 não participou do teste.
- Terminal interativo com menus, troca de seleção, ajuda, cancelamento, redimensionamento e modo texto. Verificação estática da unidade gerada com `systemd-analyze verify` e dos dois workflows com `actionlint`.

## Homologação de 28 de dezembro de 2026

A [execução #405](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52364905556) concluiu o job Arch VM com sucesso em 8 min 29 s. A branch de validação usou o [código 94653ae](https://github.com/ViniciusLopes7/Crias-Server/commit/94653ae16082e070161de9ac43c45731122c5b8f). Os [logs da VM](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52364905556/artifacts/18079587986) têm retenção de 14 dias.

| Teste | Resultado verificado |
| --- | --- |
| TestArchGuided | Preparação opcional, atualização e reutilização do controlador |
| TestArchHostDeployment | Implantação, falha induzida e recuperação confirmada por host-start |
| TestRealSystemdReadOnly | Leitura de estados ativo e inativo |
| TestArchTuning | Perfis com 1536 e 2048 MiB e cotas de CPU de 75% e 150% |

O teste confirmou a mudança do identificador de boot, a resposta da JVM sintética habilitada apenas na VM, acesso ao catálogo e ao backup pelo atalho instalado, temporizador ativo e restauração do mundo sintético do Terraria. Ainda falta [medir a carga com o modpack real](hub-c03-host-validation.md) antes de definir a capacidade de produção.

## Como interpretar falhas

A imagem de teste é Arch Cloud com cloud-init. Ela permite validar pacman, systemd e o reboot, mas difere de um Arch Minimal instalado manualmente. O teste local sem PATH cobre o instalador autônomo. A resposta de status usa uma JVM sintética, sem carga de mundo real.

A unidade Minecraft mantém `Restart=no`. Apenas o teste habilita `minecraft@deploy-lab.service` no boot. Em produção, confira `hub status alpha`, `hub logs alpha alerts` e `hub logs alpha boot`. Se a unidade estiver em falha, corrija a causa antes de limpar o estado com `sudo systemctl reset-failed minecraft@alpha.service` e usar `hub start alpha`. Substitua alpha pelo ID correto. O catálogo local não inicia servidores ao abrir um terminal.
