# Comandos do Hub C03 RC7

Na [RC7 instalada](../README.md#instalar-a-rc7-por-download), digite `hub` para abrir o painel ou `hub help` para listar os argumentos. A [RC4](hub-rc.md) usa o caminho completo do controlador.

## Começar pelo painel

Em um terminal novo, digite o prefixo **hub ba** e pressione Tab. Depois de `hub backup `, pressione Tab para listar os IDs cadastrados. Use `hub list` para conferir a grafia.

Se o catálogo estiver vazio, abrir `hub play`, `hub session` ou `hub services` em um terminal interativo leva ao assistente de criação. Para apenas consultar o cadastro, use `hub list`.

Prefere navegar? Abra **9 · Todas as ferramentas** e selecione a categoria desejada. As seis primeiras agrupam a CLI. As opções 7 a 10 incluem atualização, seleção de modpacks, acesso remoto e operações avançadas. Informe um argumento por vez, sem aspas no painel. Veja as [teclas de navegação](hub-rc7.md).

## Referência por tarefa

Troque os termos em maiúsculas pelos seus valores. Colchetes indicam argumentos opcionais. Para um caminho com espaços no shell, use aspas, como em `hub install "$HOME/Downloads/meu pacote.mrpack"`.

### Minecraft e sessão local

| Comando | Função |
| --- | --- |
| `hub install [VERSÃO_OU_MRPACK]` | Abrir o assistente de uma nova instância Minecraft |
| `hub play` | Painel de instâncias |
| `hub session` | Sessão local de comandos |
| `hub switch ID` | Abrir a sessão local e confirmar a partida exclusiva |
| `hub list` | Catálogo de instâncias |
| `hub path ID` | Pasta da instância |
| `hub manage ID` | Arquivos, voz, Chunky e configurações |
| `hub console ID` | Usar RCON da pasta local, se configurado |
| `hub import PERFIL_JSON PASTA` | Importar servidor |
| `hub profile NOVO_NOME` | Gerar uma proposta de perfil em JSON para um ID livre |
| `hub java VERSÃO_OU_MRPACK` | Java recomendado |

### Serviços systemd

| Comando | Função |
| --- | --- |
| `hub services` | Painel systemd |
| `hub status [ID]` | Serviços systemd |
| `hub start ID` | Iniciar serviço systemd |
| `hub stop ID` | Parar serviço systemd |
| `hub restart ID` | Reiniciar serviço systemd |
| `hub logs ID [MODO]` | Ler o journal com recent, boot, alerts ou follow |

### Backups, versões e recuperação

| Comando | Função |
| --- | --- |
| `hub backup ID` | Criar backup |
| `hub versions ID` | Versões e tokens de backup |
| `hub restore ID TOKEN` | Restaurar backup |
| `hub rollback ID GERAÇÃO` | Retornar ao backup anterior à atualização, inclusive o mundo |
| `hub archive ID COFRE [TOKEN]` | Criar ZIP em pasta privada existente de modo 0700 |
| `hub export ID PASTA [TOKEN]` | Exportar instância |
| `hub verify ZIP SHA256` | Validar um ZIP produzido por hub archive |
| `hub recover PASTA_NOVA ZIP SHA256` | Recuperar um ZIP de instância em outro catálogo |

### Recursos e manutenção

| Comando | Função |
| --- | --- |
| `hub monitor` | Telemetria |
| `hub hardware` | Relatório do hardware |
| `hub doctor [ID]` | Auditar host ou diagnosticar instância |
| `hub optimize [PERFIL]` | Consultar a prévia de CPU com eco, balanced ou performance |
| `hub clean` | Abrir a revisão de pacotes do host |
| `hub tune ID [CÓDIGO]` | Revisar recursos do perfil local |
| `hub storage ID` | Uso de disco |
| `hub compact ID [CÓDIGO]` | Revisar gerações duplicadas antes da exclusão |
| `hub prune ID BACKUPS HISTÓRICO [CÓDIGO]` | Simular a retenção por número de backups e gerações |
| `hub clean-temp ID [CÓDIGO]` | Limpar temporários |

### Modrinth e Terraria

| Comando | Função |
| --- | --- |
| `hub search TEXTO` | Pesquisar no Modrinth |
| `hub releases PROJETO [MINECRAFT] [LOADER]` | Versões do projeto no Modrinth |
| `hub fetch PROJETO DESTINO [VERSÃO]` | Baixar um MRPack para um arquivo novo |
| `hub terraria` | Instalar ou administrar Terraria |

### Hub e terminal

| Comando | Função |
| --- | --- |
| `hub setup` | Abrir a primeira instalação guiada |
| `hub info` | Estado da instalação do Hub |
| `hub version` | Versão do Hub |
| `hub update ZIP SHA256` | Atualizar Hub com pacote nativo |
| `hub revert` | Reverter o próprio Hub |
| `hub shell AÇÃO` | Registrar ou remover o atalho com install ou remove |
| `hub uninstall` | Desativar Hub local e preservar dados |

## Antes de confirmar

- `hub start aventura` opera `minecraft@aventura.service`. Para iniciar localmente, use `hub play`. [Compare as duas cópias](hub-minecraft-instances.md).
- `hub restore` pede um token de backup. `hub rollback` pede a geração atual. `hub revert` troca os executáveis pessoais. [Escolha a recuperação correta](updates.md).
- `hub tune`, `hub compact`, `hub prune` e `hub clean-temp` mostram uma prévia sem o código. Para aplicar, acrescente o código retornado como último argumento, sem `--confirm` na CLI curta.
- `hub play` e `hub session` bloqueiam o catálogo enquanto estão abertos. Use os controles da própria sessão para gerenciar os jogos ativos. [Veja como criar uma cópia](restore.md).
- `hub ctl --help` lista as operações avançadas. `hub mc` encaminha comandos ao catálogo instalado. Por exemplo, `hub mc list` produz JSON e `hub mc unit aventura` mostra a definição prevista para o serviço.

## Integração do terminal

O instalador cria o link `~/.local/bin/hub` apontando para a instalação ativa, inclusive quando foi usado `-root`. Registra blocos delimitados em `~/.bashrc` e no perfil do Zsh quando usado ou já existente. A lógica de seleção e de sugestões é Go. Os blocos de inicialização conectam o Tab ao shell. O Tab lê os IDs sem abrir uma sessão, bloquear o catálogo ou consultar a rede.

- Use `-no-shell` para pular o registro. `-no-open` apenas pula a abertura do painel.
- Use `hub shell remove` para remover a integração. Para reativar, execute `"$HOME/.local/share/crias-hub/native/bin/crias-hubctl" hub shell install`. Ajuste o caminho se usou uma raiz personalizada.
- Se houver conflito com outro executável chamado hub ou com arquivos de inicialização protegidos, confira o aviso. Use `"$HOME/.local/share/crias-hub/native/bin/crias-hubctl" hub` como alternativa.
- `hub uninstall` desativa a instalação local mediante confirmação. Preserva os dados, as imagens instaladas, a cópia administrativa e os serviços do sistema. Reinstale na mesma raiz para recuperar o acesso.
- Os comandos avançados continuam acessíveis por `hub ctl --help` e `hub mc`. Para consultar JSON, use `hub mc list`. Operações administrativas privilegiadas continuam usando a cópia protegida do controlador.
