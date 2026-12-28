# Auditoria da C03 RC4 em desenvolvimento

Em 27 de dezembro de 2026, a auditoria local cobriu o instalador, os ajustes do host e as instâncias. A segunda execução aprovou a candidata no escopo do teste de Arch Linux com QEMU. A [homologação da RC3](hub-rc3-validation.md) pertence à revisão anterior.

## Achados e correções

| Área | Problema encontrado | Verificação |
|---|---|---|
| Atualização | A nova versão pessoal deixava o controlador anterior em modo de prévia, sem opção de sincronização. | O [assistente](hub-arch.md#preparação-administrativa-opcional) oferece a troca confirmada da versão anterior verificada. Os testes cobrem recusa, arquivo desconhecido, imagem corrompida, alteração concorrente e desaparecimento do destino. |
| Retomada | Um rascunho antigo podia exceder as cotas atuais. | Um perfil com limite de 6144 MiB e CPU de 300% foi reaberto com orçamento de 1024 MiB e CPU de 75%. A proposta passou a 512 MiB de heap, limite de 1024 MiB e CPU de 75%, mantendo o arquivo original até nova revisão. |
| Disco | O assistente oferecia discos removíveis e escalonadores sem suporte. | A seleção consulta as mesmas regras da prévia. Os testes excluem dispositivos incompatíveis e ajustes já ativos. |
| ZRAM | O assistente oferecia configuração fora da faixa recomendada e omitia o ajuste para ZRAM já ativa. | A sugestão segue o diagnóstico de 1 a 8 GiB sem swap. O ajuste temporário de swappiness exige ZRAM exclusiva e valor inferior a 100. |

## Evidências locais

- A suíte Go passou com detector de corridas, assim como os testes da compilação nativa, o `go vet`, os contratos e os testes de terminal do `make test-hub`.
- O roteiro do instalador passou em terminal simulado com dois binários diferentes da mesma revisão, diretório administrativo temporário e execução sem sudo real. A operação de troca também foi testada com o binário nativo em ambiente Linux isolado com mapeamento de usuário, primeiro com hash incorreto e depois com o hash da compilação anterior.
- Os 17 testes de instâncias selecionados para o convidado passaram no sandbox. A orquestração simulada cobriu oito cenários, incluindo ausência de evidências e falha de reinicialização.
- Duas cópias descartáveis do Adrenaline 26.6.0 e 26.7.0 rodaram com Minecraft 1.21.1, Fabric, Java 21 e 19 mods de servidor cada. A sessão iniciou beta, trocou para alpha no modo exclusivo e iniciou beta em paralelo. Os processos tinham PIDs e sementes diferentes. Cada console registrou apenas sua própria mensagem. Ambos salvaram os mundos. Ao parar alpha, beta manteve o PID e respondeu ao console. O catálogo permaneceu idêntico após a parada das duas instâncias.
- O teste de jogos usou arquivos locais e bloqueou a saída HTTPS das JVMs. A consulta à chave pública do Yggdrasil falhou. Autenticação, entrada de jogadores e desempenho sob carga continuam sem validação nesta rodada.

## Homologação no Arch Linux com QEMU

A [segunda execução, 52202237287](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52202237287), concluiu todas as etapas com sucesso. O checkout e os dois pacotes identificaram a revisão `2b8a62ba7c228f5e79eb01252c7d527e58e7ff80`. A branch de validação executou apenas o job da VM, sem publicar release. Os [diagnósticos da VM](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52202237287/artifacts/18013335860) têm retenção de 14 dias.

- Passaram os 17 testes de instâncias e a leitura do systemd com serviço ativo e inativo.
- O assistente passou nos quatro cenários de pular, preparar, atualizar e reutilizar a cópia administrativa. O teste conferiu proprietário, permissões, conteúdo, preservação dos marcadores de duas instâncias e inventário de pacotes. A atualização usou duas compilações distintas da mesma revisão.
- Passaram a proteção contra instalação com serviço de jogo ativo, a transação do pacman, a repetição sem alterações, o provisionamento e a verificação do perfil efetivo do systemd. Após reiniciar, a VM confirmou o timer e a restauração do mundo de teste.

| Limite de RAM do cgroup | Cota de CPU | RSS do controlador | Reserva do host | Teto de partida |
|---|---|---|---|---|
| 1536 MiB | 75% | 10,5 MiB | 512 MiB | 1024 MiB |
| 2048 MiB | 150% | 10,5 MiB | 512 MiB | 1536 MiB |

O RSS mede o processo do controlador durante o diagnóstico. A reserva cobre sistema, Hub e auxiliares. Os tetos são orçamentos calculados. Desempenho com jogadores e ajustes específicos de CPU e disco em hardware físico continuam fora do escopo desta VM.

## Primeira execução no Arch com QEMU

A [execução 52199473448](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52199473448) testou a revisão `4db2da90137bdc3f8fa38de59242a6c328263c16`. **Primeira tentativa interrompida.** O job terminou com código 124 após atingir o limite de 180 segundos no diálogo de instalação administrativa.

- Passaram a inicialização da VM, os 17 testes de instâncias, a leitura real do systemd com serviço ativo e inativo, a instalação rápida repetida e a opção de pular a preparação.
- O assistente informou que instalou e verificou o controlador. A resposta de saída já havia sido enviada pelo teste antes do sudo. Na revisão final, o assistente ficou aguardando entrada. A execução não chegou à conferência externa da cópia administrativa.
- O teste agora sincroniza as respostas com as perguntas no terminal, inclusive quando o host pula as etapas opcionais. A simulação local passou pelos quatro caminhos de pular, preparar, atualizar e reutilizar.
