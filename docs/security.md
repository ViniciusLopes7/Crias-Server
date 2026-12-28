# Permissões, acesso e recuperação

## Qual conta usar?

| Operação | Conta e alcance |
| --- | --- |
| Instalar o Hub, abrir o painel, operar o catálogo | Usuário comum proprietário da instalação. `hub` recusa execução como root. |
| Preparar o controlador administrativo | O assistente pede autorização para instalar `/usr/local/bin/crias-hubctl`. Essa cópia é compartilhada pelo host. |
| Aplicar mudanças no Arch | Revise a prévia e autorize a operação específica. Instalar dependências e habilitar serviços são decisões separadas. |
| Executar uma instância provisionada | A unidade `minecraft@aventura.service` usa `mc-aventura`. O controle pelo painel depende das permissões no systemd. |

## Antes de instalar ou migrar

- Confira a origem, a revisão e os hashes. Uma soma obtida junto com o arquivo permite conferir os bytes recebidos. A confiança na origem continua necessária.
- Use uma pasta privada para o catálogo e outra para o cofre. Mods e instaladores podem executar código com as permissões do usuário do jogo. A sessão local compartilha essa conta entre instâncias.
- Trate ZIPs, `server.properties`, `serverconfig.txt`, `agent.yaml` e `.env` como privados. Exclua credenciais e dados de jogadores de relatos públicos.

## Antes de abrir a rede

Confirme qual processo escuta em qual endereço. O endereço local `127.0.0.1` só atende o próprio host. A porta de jogo, a voz UDP, o RCON e o agente Discord têm finalidades diferentes. Mantenha o RCON local. Consulte o [guia de rede privada](Tailscale.md).

## Em caso de falha

Confira o ID e o caminho do mundo ativo antes de restaurar. Preserve o estado atual, teste a recuperação em outra pasta e só então decida a troca. Consulte [backup](restore.md), [atualizações](updates.md) e [diagnóstico](tutorial.md#quando-algo-falhar).
