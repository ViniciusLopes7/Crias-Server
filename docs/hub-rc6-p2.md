# RC6 · Encontrar uma ação no Hub

Abra `hub` com a conta que instalou o programa. Este guia vale para a [pré-release RC6](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc6). Quem instalou a RC5 por download deve seguir o [guia da RC5](tui.md).

## Criar um backup local

1. No início, digite **instancias** e pressione **Enter**. Também vale escolher **2 · Instâncias Minecraft** com as setas.
2. Selecione a instância. Confira o nome e o mundo antes de continuar.
3. Pressione **Tab** ou **→**. Digite **backup** e selecione **Criar backup**.
4. Pressione **Enter** para revisar. Confira o ID na pergunta. Pressione **Enter** novamente para criar a cópia ou **Esc** para cancelar.

Esse caminho usa a cópia local do jogo. Para o mundo que roda como serviço do sistema, abra **8 → Gerenciar serviço instalado → ID → Backups automáticos**. Veja [como exportar e testar a restauração](hub-rc6-p1.md).

## Como navegar

| Onde estou | Como escolher |
| --- | --- |
| Início e listas numeradas | Use as setas ou Tab para mover a seleção. Digite o número ou palavras do título. A busca destaca a primeira correspondência. Confira a linha destacada antes de pressionar Enter. |
| Lista de instâncias ou painel systemd | Tab ou → abre as ações do painel. Os atalhos antigos continuam disponíveis. |
| Lista de ações | Digite palavras em qualquer ordem, com ou sem acentos. Use ↑ e ↓ entre os resultados, Backspace para corrigir e Ctrl+U para limpar. Esc fecha a lista. |
| Ajuda das listas | Pressione ? ou F1 para ler a descrição da opção. Outra tecla fecha a ajuda. |
| Confirmação | Leia a operação, o destino e a tecla ou palavra solicitada. No painel local, Esc cancela a confirmação. |

O início, as categorias de ferramentas, os grupos de comandos e o painel do jogo lembram a seleção enquanto o respectivo menu estiver aberto. A busca pode ficar vazia se você digitar uma frase que não aparece na lista. Apague algumas letras e tente um termo curto, como **logs**, **perfil** ou **agenda**.

Reserve ao menos 30 colunas por 8 linhas para os seletores e 64 por 17 para o painel ao vivo. Se a janela ficar pequena durante uma confirmação, amplie o terminal e revise a ação de novo.

## Primeira instalação do Minecraft

Abra **0 → Minecraft**. O assistente interativo oferece três caminhos.

- **Vanilla** pede a versão para conferir o Java. Enter com o campo vazio volta à escolha da origem.
- **Arquivo .mrpack** abre o navegador na pasta pessoal. Se preferir, use **Digitar caminho**. Esc no navegador retorna à escolha da origem.
- **Modrinth, outros loaders ou retomada** deixa a escolha para o painel após o diagnóstico.

Confira a reserva de memória, as dependências e os pedidos de permissão. Ainda será preciso informar dados como versão, ID e credenciais quando solicitados. Use os [menus de Terraria e acesso remoto](hub-rc6-p1.md) para configurar os outros componentes.

## Jogo local ou serviço do Arch?

**Local** · Sair com **q** quando há jogos locais em execução pede confirmação para salvá-los e encerrá-los. A agenda local depende do painel aberto.

**Serviço** · Fechar a visualização do systemd mantém o serviço em execução. Em **8 → Gerenciar serviço instalado**, escolha o ID. A tela informa se o processo está ativo, se inicia no boot e qual é a política de recuperação. Após uma operação bem-sucedida, pressione Enter para retornar ao mesmo serviço e consultar o estado atualizado. A cópia de volta ao catálogo encerra esse fluxo.

Em **8 → Estado e controle ao vivo → Tab → Backups e agendas**, confira as unidades do Hub da RC6 e as unidades opcionais via RCON. Os arquivos da agenda da RC6 ficam em `/var/lib/crias-backups/ID/archives`. Substitua ID pelo nome da instância. Um timer ativo indica que o agendamento está em funcionamento. Verifique os registros e restaure uma cópia em outra pasta para testar os dados.

Para publicar o jogo, escolher a rede e ativar a recuperação, siga [Minecraft no Arch](hub-rc6.md).

## Validação da P2

A [homologação #410](https://github.com/ViniciusLopes7/Crias-Server/actions/runs/52426493451) passou em cerca de 9 min 44 s com o [código e8f882f](https://github.com/ViniciusLopes7/Crias-Server/commit/e8f882fa335da9c29469b6d4251d3cc56f019768).

| Ambiente | O que foi conferido |
| --- | --- |
| Terminal local | Seletores em 30×8, ações em 64×17, bloqueio em 35×10, retorno a 80×24, cancelamento e criação de backup. O conteúdo de `world/level.dat` na cópia coincidiu com o do mundo de teste. |
| Testes Go | 300 testes principais passaram com o detector de corridas. Quatro testes dependentes de Arch ou systemd ficaram para a VM. O ciclo de atualização, dano simulado e rollback passou em mais quatro repetições. |
| Arch em QEMU | Instalação, atualização administrativa com preservação do catálogo, resposta na LAN, parada normal e recuperação após falha. O processo Java voltou com outro PID. Após o reboot, o teste confirmou a resposta do serviço, a agenda do Minecraft e a restauração do mundo de teste do Terraria. |

O teste da VM usou um processo Java que responde ao protocolo de status do Minecraft. O teste local do tModLoader usou um executável simulado. Ainda faltam uma sessão com jogadores e modpack real, a migração do notebook físico e a validação das integrações externas descritas na [P1](hub-rc6-p1.md).
