# Hub no terminal

Disponível nos builds da branch de desenvolvimento posteriores à pré-release C03 RC4. O instalador da tag RC4 permanece inalterado.

## Começar pelo painel

Execute o novo `./crias-install` como usuário comum. Para trocar a versão instalada, use `./crias-install -update` com a mesma raiz. Em um terminal novo, digite `hub`. No terminal da instalação, use `~/.local/bin/hub` imediatamente.

Escolha **0** para o fluxo de primeira instalação, **1** para criar outro servidor, **2** para jogar e administrar instâncias locais, **3** para Terraria, **4–6** para cuidar do host, **7** para telemetria e **8** para systemd. Em **9**, escolha uma das seis categorias ou digite o nome da ação sem o prefixo hub. Cada pergunta recebe um argumento por vez. Informe caminhos absolutos sem aspas no painel. Enter volta ao menu anterior.

Sem instâncias, abrir o painel de Minecraft, a sessão ou o painel de serviços em um terminal apresenta o assistente de criação. Em automações, a sessão vazia encerra com uma orientação curta. `hub list` também funciona com o catálogo vazio.

## Acesso rápido

O Tab sugere ações, IDs locais, perfis e filtros de logs. Experimente digitar `hub ba` e pressionar Tab, depois comece a digitar o nome da instância e pressione Tab novamente. Consulte `hub help` para todos os argumentos.

| Objetivo | Exemplo |
|---|---|
| Preparar Arch e jogo | `hub setup` |
| Criar uma instância | `hub install`, `hub install 1.20.1` ou `hub install "$HOME/meu pacote.mrpack"` |
| Consultar Modrinth | `hub search "Better MC"`, `hub releases SLUG 1.20.1 forge` |
| Baixar e revisar Java | `hub fetch SLUG pacote.mrpack VERSÃO`, `hub java pacote.mrpack` |
| Mostrar catálogo e abrir painel | `hub list`, `hub play` |
| Selecionar uma instância local | `hub switch alpha` e confirmar no painel |
| Administrar a pasta local | `hub manage alpha` |
| Diagnosticar | `hub doctor`, `hub doctor alpha`, `hub hardware` |
| Monitorar ou revisar ajustes | `hub monitor`, `hub optimize balanced`, `hub clean` |
| Consultar serviço instalado | `hub status alpha`, `hub logs alpha follow` |
| Controlar serviço instalado | `hub start alpha`, `hub restart alpha`, `hub stop alpha` |
| Fazer backup local e consultar tokens | `hub backup alpha`, `hub versions alpha` |
| Restaurar backup local | `hub restore alpha TOKEN` |
| Ver instalação e versão | `hub info`, `hub version` |

**Execução local.** O painel e a sessão mantêm o catálogo bloqueado enquanto estão abertos. Use os controles do próprio painel para trocar de instância, iniciar em paralelo, enviar comandos, agendar backups ou atualizar modpacks. Na sessão textual, use `start alpha` e depois `start beta` para trocar ou `parallel beta` para tentar rodar os dois. Ao sair, os processos locais são encerrados. O atalho switch abre uma nova sessão local com a instância selecionada e pede confirmação.

**Serviços persistentes.** O systemd administra uma cópia separada. Use o painel de provisionamento antes de iniciar o serviço. Confira o nome da unidade ao confirmar. O backup do catálogo local cobre os dados locais. Para administrar um mundo ativo no host, consulte o [guia do Arch](hub-arch.md).

**Atualizações.** `hub rollback alpha GERAÇÃO` pode restaurar também o mundo pré-atualização. `hub update ZIP SHA256` atualiza o próprio Hub com o pacote nativo conferido. `hub revert` volta à imagem anterior. Se a versão anterior não possuir a CLI, volte a usar o caminho completo do controlador.

## Integração do terminal

O instalador cria o link `~/.local/bin/hub` apontando para a instalação ativa, inclusive quando foi usado `-root`. Registra blocos delimitados em `~/.bashrc` e no perfil do Zsh quando usado ou já existente. A lógica de seleção e de sugestões é Go. Os blocos de inicialização conectam o Tab ao shell. O Tab lê os IDs sem abrir uma sessão, bloquear o catálogo ou consultar a rede.

- Use `-no-shell` para pular o registro. `-no-open` apenas pula a abertura do painel.
- Use `hub shell remove` para remover a integração. Para reativar, execute `"$HOME/.local/share/crias-hub/native/bin/crias-hubctl" hub shell install`. Ajuste o caminho se usou uma raiz personalizada.
- Se houver conflito com outro executável chamado hub ou com arquivos de inicialização protegidos, confira o aviso. Use `"$HOME/.local/share/crias-hub/native/bin/crias-hubctl" hub` como alternativa.
- `hub uninstall` desativa a instalação local mediante confirmação. Preserva os dados, as imagens instaladas, a cópia administrativa e os serviços do sistema. Reinstale na mesma raiz para recuperar o acesso.
- Os comandos avançados continuam acessíveis por `hub ctl --help` e `hub mc`. Para consultar JSON, use `hub mc list`. Operações administrativas privilegiadas continuam usando a cópia protegida do controlador.
