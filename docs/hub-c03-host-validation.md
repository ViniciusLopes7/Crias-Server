# Teste físico da RC5 no Arch

Use um equipamento de teste, uma conta comum e uma cópia descartável do mundo. O objetivo é registrar o que depende do hardware, da conexão e do modpack real. Mantenha o servidor de produção fora deste ensaio.

## Antes de jogar

- [ ] Anote a revisão completa, a versão do Arch, CPU, RAM, tipo de disco e espaço livre.
- [ ] Registre se o sistema começou como Arch Minimal ou se já havia Java, Hub e serviços instalados.
- [ ] Confira a raiz da instalação, a origem do pacote e o backup externo. Para isolar o teste, use `-root` e `-no-shell`.
- [ ] Teste a abertura do painel no console e por SSH. Confira redimensionamento, ajuda, cancelamento e leitura dos relatórios.
- [ ] Em uma instalação com integração do terminal, abra outro Bash e confira `hub version` e o Tab.

## Durante a sessão

| Ensaio | Evidência a registrar |
| --- | --- |
| Instalar o pacote real em uma cópia | Versão do jogo, loader, Java, tempo de partida e conflitos. |
| Entrar com um cliente compatível | Mundo correto, itens, dimensões e voz, se disponível. |
| Explorar chunks novos | Jogadores, duração, CPU, memória, disco e sinais de travamento ou atraso. |
| Alternar duas instâncias | Portas, salvamento, isolamento e uso total. Teste o modo paralelo apenas se couber. |
| Restaurar em outra pasta | Hash conferido, entrada no mundo recuperado e progresso conhecido. |
| Testar persistência, se configurada | Serviço esperado após o boot, acesso por SSH e backup legível. |

## Como registrar

Para cada ensaio, marque **passou**, **falhou** ou **não executado**. Registre o resultado observado, o tempo aproximado e o primeiro erro relevante. Remova tokens, endereços privados, identificadores de jogadores e caminhos pessoais antes de publicar. Se a restauração não reproduzir o progresso esperado, preserve as cópias e interrompa a migração.
