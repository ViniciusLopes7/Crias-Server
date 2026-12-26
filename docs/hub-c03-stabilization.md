> **Histórico anterior à RC2.** Os comandos de instalação e administração antigos foram retirados. Use o [guia atual](hub-rc.md) e a [operação em Go](hub-arch.md).

# C03 — estabilização pós-auditoria #49

## Base e decisão

- PR #50 (base experimental anterior: 9316aac). Correções em cd9bc02dfa7a53adce9c873e13517e2d1ab0feeb.
- [Workflow de pacote e trial isolado](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/48932096150): jobs 150496587342 e 150496587257 concluídos com sucesso. Publicação pulada; o pacote original continua inalterado.
- Trial em duas cópias isoladas do mesmo código; Go 1.27.4, go get com versões explícitas, tidy, mod verify, vet, race (quatro pacotes), compilação, govulncheck e PTY/lifecycle/telemetria. Os logs contêm os locks completos produzidos por go mod tidy. Este commit promove exatamente esses locks (sem atualizar outras dependências manualmente), não o binário do trial, e desativa o job pontual redundante. A validação integral do novo SHA é obrigatória.
- Bubble Tea 2.3.0 e x/term 0.49.0; Lip Gloss 2.1.1 e toolchain mantidas. Transitivas alteradas pelo resolvedor: ultraviolet, x/ansi, x/sys, inclusão de bitset. Não ativar novos recursos de renderização.
- Motivo: [Bubble Tea 2.1.3](https://github.com/charmbracelet/bubbletea/releases/tag/v2.1.3) corrige panic do renderer com sequências ANSI malformadas; [2.3.0](https://github.com/charmbracelet/bubbletea/releases/tag/v2.3.0) muda a renderização e foi testada com o código atual. Não alegar vulnerabilidade explorável no Hub nem ausência de vulnerabilidades desconhecidas. Scanner sem achados reportados no trial.

## Resultados observacionais do trial (mesmo runner, ordem fixa, uma janela de 15s por perfil)

| Perfil | CPU anterior (% núcleo) | CPU candidato (% núcleo) | RSS anterior (KiB, mediana) | RSS candidato (KiB, mediana) | Navegação p95 anterior/candidato (ms) |
|---|---:|---:|---:|---:|---:|
| Estático | 0,000 | 0,000 | 6144 | 6272 | 17,16 / 17,54 |
| Econômico | 0,333 | 0,333 | 7936 | 8320 | 17,67 / 17,16 |
| Balanceado | 0,667 | 0,733 | 8384 | 8576 | 17,19 / 17,23 |
| Detalhado | 1,000 | 1,200 | 9024 | 9472 | 17,22 / 17,08 |

Binário: 6162218 → 6761876 bytes (+599658, ~9,73%); ambas as versões abaixo da meta desejável de 10 MiB. Startup mediana por perfil 22,52–23,25 ms → 22,96–23,30 ms. O trial é curto, não pareado/alternado por ordem; os perfis balanceado e detalhado excedem a referência de CPU de 0,5% nas duas variantes. A diferença observada não prova regressão causal nem ganho do renderer. A prioridade da promoção é correção e compatibilidade, não ganho de CPU. Não alterar cadências nem metas para mascarar consumo. Repetir comparações de 60s em CI e 600s em host físico controlado; investigar por perfil e atribuir custos antes de otimizar.

## Gates

CI de cd9bc02 e CI/pacote do novo SHA são distintos; o novo candidato não está aprovado pelo trial sozinho. A pré-release experimental 9316aac permanece disponível como referência; sem nova publicação pública automática nesta branch, sem merge, sem alterações no Hub legado. Gate M2 permanece aberto para notebook físico, identidade do Bash instalado, SSH, comparação controlada e revisão de sensores. C10/C11 preservados. Não iniciar C04 nem trocar o Hub padrão nesta rodada.
