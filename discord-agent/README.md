# Agente remoto do Crias-Server

O agente Go recebe chamadas gRPC do [bot Discord](../discord-bot/README.md). Ele consulta e controla a unidade systemd definida no arquivo de configuração. Cada configuração aponta para um serviço. O agente não seleciona automaticamente a instância ativa no catálogo local do Hub.

## Compilar no Linux x86-64

Na pasta `discord-agent`, use Go compatível com [go.mod](go.mod), Make e `protoc`. O primeiro alvo instala os dois plugins Go nas versões do [Makefile](Makefile). Se definiu `GOBIN`, inclua esse caminho no PATH.

```sh
make install-deps
export PATH="$(go env GOPATH)/bin:$PATH"
make proto
make build
./build/crias-agent-linux-amd64 -version
go test ./...
```

## Configurar antes de iniciar

Use [agent.example.yaml](agent.example.yaml) como referência de campos. A instalação do Hub RC5 não cria a conta do agente, o arquivo de configuração, regras de sudo nem a unidade do agente. Cabe ao administrador preparar esses itens.

| Campo | O que conferir |
| --- | --- |
| `agent.bind_address` e `agent.port` | O exemplo escuta em `127.0.0.1` na porta 8473. Fora de loopback, o carregador exige `tls_cert` e `tls_key`. |
| `agent.auth_token` | Use um segredo aleatório de 64 caracteres hexadecimais minúsculos. Configure o mesmo valor em `CRIAS_AGENT_TOKEN` no bot. |
| `server.stack` e `server.service_name` | Confira o jogo e a unidade real. Não confunda uma JVM local do Hub com um serviço. |
| `server.server_dir` e `server.server_port` | Informe a pasta do jogo e a porta da cópia servida. |
| `server.rcon` | Para comandos Minecraft, confirme que o RCON local está ativo e que porta e senha correspondem ao jogo. Desative se não for usado. |

Mantenha `/etc/crias/agent.yaml` legível somente pelo administrador e pela conta do agente. Não use o antigo campo `manager_script` como requisito de instalação. O [servidor gRPC](internal/server/server.go) chama `sudo systemctl` para operações de controle e lê o journal para o console. Restrinja a autorização à unidade e às operações necessárias.

## Validar a conexão

Execute com a conta de serviço configurada, a partir da pasta usada para compilar.

```sh
./build/crias-agent-linux-amd64 -config /etc/crias/agent.yaml
```

1. Confirme no log o serviço alvo e o endereço de escuta. Não publique dados de autenticação.
2. Configure o bot e teste `/mc status`. Se houver erro de autenticação, confira o token nos dois lados.
3. Se a consulta funcionar e o controle falhar, confira a autorização da conta no host. Para falhas de console, verifique o journal.
4. Teste operações que interrompem o jogo apenas em uma janela autorizada. O teste em QEMU do Hub não cobre o percurso Discord → agente → jogo.

## Contrato

O arquivo [crias.proto](proto/crias.proto) define `ServerControl` para controle, status, saúde, RCON e console, e `EventBus` para assinatura de eventos. O cliente envia `x-api-token` nos metadados. Ao alterar o protocolo, regenere os arquivos Go e Python e teste os dois lados.
