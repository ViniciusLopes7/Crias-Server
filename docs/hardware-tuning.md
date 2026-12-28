# Quanto cabe no servidor?

Na RC5, comece por `hub hardware` e `hub doctor`. Para uma instância existente, feche o painel e execute `hub doctor aventura`. O diagnóstico considera a memória disponível naquele momento.

## Leia os limites na ordem certa

1. **Memória efetiva** é a capacidade visível ao Hub, considerando as cotas detectadas.
2. **Orçamento de jogos** desconta a reserva do host. O código reserva 10% da memória, com mínimo de 512 MiB e máximo de 1024 MiB, limitado à capacidade da máquina. Swap e ZRAM não ampliam esse orçamento.
3. **Partida agora** usa o menor valor entre o orçamento e a memória disponível menos uma margem de 256 a 512 MiB. Serviços já ativos podem reduzir bastante o teto.
4. **Limite da instância** inclui o heap da JVM e o restante do processo. Evite dedicar todo o limite ao heap.

Em uma máquina de 2048 MiB com apenas 1200 MiB disponíveis, o orçamento é 1536 MiB, mas o teto para iniciar agora é 944 MiB. Um perfil de 1024 MiB pode ser válido e ainda assim precisar esperar.

## Exemplos testados em QEMU

| Memória da unidade de teste | Orçamento de jogo | Heap aplicado no teste de ajuste | CPU |
| --- | --- | --- | --- |
| 1536 MiB | 1024 MiB | 512 MiB | 75% |
| 2048 MiB | 1536 MiB | 1024 MiB | 150% |

100% representa um núcleo lógico. Esses valores verificam a aplicação das cotas. Para dimensionar um modpack, meça com o mundo real, jogadores conectados e geração de chunks.

## Ajustar com o jogo parado

- **Novo ID** — `hub profile aventura` sugere um perfil. O nome deve estar livre.
- **Instância existente** — compare `hub tune aventura` com o ajuste **o** de `hub play`. A CLI considera a divisão entre os perfis do catálogo. O painel considera também o modo de sessão. Revise os valores antes de confirmar.
- **CPU do host** — `hub optimize balanced` apresenta a proposta. Consulte os [ajustes do Arch](hub-arch.md#ajuste-temporário-do-host).
- **Acompanhamento** — use **t** na sessão local para observar as JVMs ou `hub monitor` para acompanhar o host. A sessão aplica o heap. As unidades systemd também definem `MemoryMax` e `CPUQuota`.

## Se faltar disco

Confira `hub storage aventura`. Compare o uso lógico com o espaço livre no volume do mundo, no cofre e na pasta temporária. Uma atualização pode manter o original, o backup e uma geração de teste ao mesmo tempo.

Use `hub clean-temp aventura` para listar resíduos e `hub prune aventura 3 2` para revisar a retenção. Sem o código de confirmação, essas chamadas apresentam a prévia. Preserve um [backup verificado](restore.md) antes de excluir dados.
