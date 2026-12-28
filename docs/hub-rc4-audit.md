# Auditoria da C03 RC4 em desenvolvimento

Em 27 de dezembro de 2026, a auditoria local cobriu o instalador, os ajustes do host e as instâncias. A validação da candidata no Arch Linux com QEMU ainda está pendente. A [homologação da RC3](hub-rc3-validation.md) pertence à revisão anterior.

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

## Antes da publicação

Executar o fluxo de validação do Hub com `validate_hub_install=true` e `create_release=false` na revisão candidata. A VM deve confirmar instalação, atualização e reutilização do controlador com sudo, preservação dos diretórios de instâncias, inventário de pacotes, cotas de cgroup, serviços e restauração após reiniciar. O teste usa uma segunda compilação da mesma revisão apenas como origem da atualização. Ela fica fora dos artefatos de publicação.

O teste de VM preserva os pacotes durante o trecho guiado e não altera o hardware físico. Conferir separadamente um host representativo antes de recomendar ajustes específicos de CPU ou disco. A reserva mínima de 512 MiB destina-se ao sistema, Hub e auxiliares. O orçamento disponível para jogos é calculado à parte.

## Primeira execução no Arch com QEMU

A [execução 52199473448](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52199473448) testou a revisão `4db2da90137bdc3f8fa38de59242a6c328263c16`. **Homologação pendente.** O job terminou com código 124 após atingir o limite de 180 segundos no diálogo de instalação administrativa.

- Passaram a inicialização da VM, os 17 testes de instâncias, a leitura real do systemd com serviço ativo e inativo, a instalação rápida repetida e a opção de pular a preparação.
- O assistente informou que instalou e verificou o controlador. A resposta de saída já havia sido enviada pelo teste antes do sudo. Na revisão final, o assistente ficou aguardando entrada. A execução não chegou à conferência externa da cópia administrativa.
- O teste agora sincroniza as respostas com as perguntas no terminal, inclusive quando o host pula as etapas opcionais. A simulação local passou pelos quatro caminhos de pular, preparar, atualizar e reutilizar.
- A próxima execução precisa confirmar a correção no Arch e completar a atualização administrativa, os testes sob cotas de cgroup, a transação do pacman, o provisionamento de serviços e a restauração após reiniciar. Nenhuma release foi gerada.
