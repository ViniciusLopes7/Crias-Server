# Hub no terminal

Disponível nos builds da branch de desenvolvimento posteriores à pré-release C03 RC4. O instalador da tag RC4 permanece inalterado.

## Começar pelo painel

Execute o novo `./crias-install` como usuário comum. Para trocar a versão instalada, use `./crias-install -update` com a mesma raiz. Em um terminal novo, digite `hub`. No terminal da instalação, use `~/.local/bin/hub` imediatamente.

Escolha **0** para o fluxo de primeira instalação, **1** para criar outro servidor, **2** para jogar e administrar instâncias locais, **3** para Terraria, **4–6** para cuidar do host, **7** para telemetria e **8** para systemd. Em **9**, escolha uma das seis categorias ou digite o nome da ação sem o prefixo hub. Cada pergunta recebe um argumento por vez. Informe caminhos absolutos sem aspas no painel. Use Esc para voltar nas listas.

Sem instâncias, abrir o painel de Minecraft, a sessão ou o painel de serviços em um terminal apresenta o assistente de criação. Em automações, a sessão vazia encerra com uma orientação curta. `hub list` também funciona com o catálogo vazio.

## Navegação no painel

| Tecla | Nos menus de seleção |
|---|---|
| ↑ e ↓ ou Tab e Shift+Tab | Mover a seleção |
| Home e End | Ir ao início ou ao fim |
| PgUp e PgDown | Avançar ou voltar uma página |
| Enter | Abrir a opção selecionada |
| Esc | Voltar ou cancelar a seleção |
| ? ou F1 | Consultar a ajuda da opção |

Digite um número nos menus numerados, um comando na lista de ações ou o início do nome de uma instância. Confira a linha destacada antes de pressionar Enter. Em **9 → Backups, versões e recuperação → Restaurar backup**, escolha a instância e o token. Os backups aparecem do mais recente para o mais antigo. A restauração ainda exige confirmação escrita.

No painel local, pressione **?** fora de formulários e confirmações para revisar os atalhos. Em operações demoradas, o Hub sinaliza que a tarefa continua em andamento. Os relatórios do painel exibem campos em linhas e seções. Para processar dados em scripts, continue usando a saída original dos comandos, como `hub hardware` e `hub storage alpha`.

Na instalação guiada, a limpeza começa sem grupos selecionados. Marque os grupos disponíveis e escolha **Revisar seleção**. A prévia e a confirmação da remoção são etapas separadas. Em ajustes opcionais, a primeira opção mantém a configuração existente.

O seletor de menus pede pelo menos 30 colunas e 8 linhas. O painel local pede 64 colunas e 17 linhas. Para usar a navegação textual em um terminal simples, execute `TERM=dumb hub`. Os painéis de telemetria e de instâncias continuam dependendo de um terminal interativo compatível.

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

## Perfis e arquivos na RC5

Use `hub profile NOME` para sugerir um perfil com as cotas detectadas. A memória disponível para iniciar uma JVM pode cair enquanto outros serviços estiverem ativos. Confira o diagnóstico no painel antes de iniciar outra instância.

Em `hub archive ID COFRE [TOKEN]`, informe o caminho de uma pasta privada existente com permissão `0700`. O Hub gera o nome do ZIP e retorna o SHA-256. Use `hub verify ZIP SHA256` com o caminho do arquivo gerado. Guarde uma cópia verificada fora do disco do servidor.
