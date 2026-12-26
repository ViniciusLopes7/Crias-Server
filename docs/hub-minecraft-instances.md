> **Histórico anterior à RC2.** Os comandos de instalação e administração antigos foram retirados. Use o [guia atual](hub-rc.md) e a [operação em Go](hub-arch.md).

# Proposta para C04–C05 · instâncias Minecraft

C03 permanece somente leitura. O instalador seleciona uma fonte por execução (incluindo MRPack local, URL ou Modrinth) e usa MINECRAFT_SERVER_DIR. O manager fixa SERVICE_NAME=minecraft, o ajuste de memória usa minecraft.service.d e o Hub consulta minecraft.service. Trocar somente o caminho não separa os serviços.

## Dois usos

- Alternância em máquina limitada. CriasRealms e The Nest permanecem instalados. Só um processo roda por vez e pode reutilizar a porta de jogo após a liberação comprovada pelo anterior.
- Execução simultânea opcional. Exigir orçamento de memória incluindo folga da JVM e do host, reservas independentes de portas por protocolo e endereço, limites de CPU e memória por unidade.

## Contrato proposto

Um registro administrativo fora das pastas graváveis do jogo mapeia ID imutável a unidade minecraft@ID.service, conta de serviço, raiz exclusiva e destino de backup independente. Nome de exibição é separado do ID. Validar caminhos canônicos e proibir sobreposição, links para outra instância e IDs desconhecidos. Cada instância possui Java, loader, versão e hash do pack, heap, mundo, mods, configurações, logs, permissões, lista de jogadores, RCON, voz, timers e retenção próprios. Não sobrepor packs no mesmo mundo.

O Hub deve exibir instância e mundo em cada confirmação. Console, arquivos, Discord, status, logs, atualizador e restaurador recebem o mesmo ID validado. Registrar a instalação legada inicialmente em modo de consulta e manter sua unidade até migração aprovada.

## Aceitação antes de habilitar escrita

1. Criar duas instalações de teste e comparar inventários e hashes antes e depois de alternar A → B → A.
2. Bloquear operações concorrentes. Validar destino antes de parar A, confirmar gravação e parada, verificar portas e iniciar B somente quando liberadas. Se falhar, confirmar B parado antes de oferecer retorno a A.
3. Tentar colisões de diretório, backup, porta de jogo, consulta, voz e RCON. Recusar recursos incompatíveis antes de modificar qualquer instalação.
4. Restaurar em área temporária da própria instância. Rejeitar manifesto de outro ID por padrão. Confirmar que a outra instância manteve arquivos, serviço e console intactos.
5. Simular queda durante troca, reinício do host, falta de espaço e memória insuficiente. Validar recuperação e ausência de dois processos no modo exclusivo.

## Laboratório opt-in

Execute em Linux AMD64 como usuário comum, com terminal de pelo menos 60×20.

```bash
./crias-tui-next --instances-demo
```

A aba Servidores abre em modo exclusivo com dados de exemplo em memória. Use ↑ e ↓ para escolher, Enter para propor e novamente para confirmar, Esc para cancelar e M para alternar o modo. Q encerra a sessão e descarta o estado. A simulação reserva 10 GiB para limites de memória, 400% de CPU e exige pelo menos 1 GiB livre em disco. Valores ilustrativos, sem leitura do host.

- Selecione The Nest e confirme a troca. Volte para CriasRealms.
- Com CriasRealms ativo, pressione M e inicie The Nest. Tentar voltar ao exclusivo com os dois ativos deve ser recusado.
- Tente iniciar Vanilla enquanto CriasRealms estiver ativo no modo simultâneo. Os dois compartilham a porta de jogo 25565. A recusa preserva a sessão.

O planejador trata portas de mesmo protocolo como compartilhando o mesmo endereço. A fronteira Runtime é exercitada com doubles de teste. Ainda faltam registro persistente, verificação de caminhos e links reais, contas, integração com systemd, backup e restauração, exclusão entre processos e recuperação após reboot. O laboratório não abre portas, não instala packs e não altera o legado.
