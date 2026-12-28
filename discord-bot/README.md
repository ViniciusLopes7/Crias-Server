# Bot Discord do Crias-Server

O bot recebe comandos `/mc` e consulta o [agente Go](../discord-agent/README.md) por gRPC. Configure o agente e o serviço do jogo antes de testar o controle remoto. O bot não inicia sessões locais do Hub.

## Comandos registrados

| Acesso no bot | Comandos |
| --- | --- |
| Consulta | `/mc status` e `/mc players` |
| Moderação ou administração | `/mc say` para enviar uma mensagem pelo RCON |
| Administração | `/mc start`, `/mc stop`, `/mc restart`, `/mc health` e `/mc console` |

O [código de permissões](src/crias_bot/bot.py) reconhece administradores do servidor Discord e os cargos configurados. Use um canal restrito para a saída do console.

## Preparar o ambiente local

Dentro de `discord-bot`, use Python 3.12 e um ambiente virtual. O protocolo fica no diretório irmão `discord-agent`.

```sh
python3.12 -m venv .venv
. .venv/bin/activate
python -m pip install -r requirements.txt
mkdir -p src/crias_bot/grpc_gen
python -m grpc_tools.protoc \
  -I ../discord-agent/proto \
  --python_out=src/crias_bot/grpc_gen \
  --grpc_python_out=src/crias_bot/grpc_gen \
  ../discord-agent/proto/crias.proto
sed -i 's/^import crias_pb2 as crias__pb2/from crias_bot.grpc_gen import crias_pb2 as crias__pb2/' src/crias_bot/grpc_gen/crias_pb2_grpc.py
touch src/crias_bot/grpc_gen/__init__.py
```

O ajuste do import segue o [Dockerfile](Dockerfile). Se usar Docker, execute `docker build -f discord-bot/Dockerfile -t crias-bot .` na **raiz do repositório** para incluir o protocolo no contexto.

## Conectar ao Discord e ao agente

Para desenvolvimento, copie [.env.example](.env.example) para `.env` apenas se ainda não tiver configuração. Em hospedagem, use as variáveis privadas da aplicação. Remova os valores fictícios e deixe vazios os campos opcionais que não usa.

| Variável | Valor esperado |
| --- | --- |
| `DISCORD_TOKEN` | Credencial do bot Discord. |
| `CRIAS_AGENT_HOST` | Endereço alcançável pelo processo do bot. Dentro de um contêiner, `localhost` aponta para o próprio contêiner. |
| `CRIAS_AGENT_TOKEN` | Mesmo segredo de 64 caracteres hexadecimais configurado no agente. |
| `CRIAS_AGENT_USE_TLS` e `CRIAS_AGENT_TLS_CA_PATH` | TLS para endereço sem esquema e caminho opcional da autoridade certificadora. O cliente exige TLS fora de loopback. |
| `DISCORD_GUILD_ID` | ID do servidor para sincronização específica. Sem esse valor a sincronização é global. |
| `DISCORD_ADMIN_ROLE_IDS` e `DISCORD_MODERATOR_ROLE_IDS` | IDs separados por vírgulas. |
| `DISCORD_CONTROLE_CHANNEL_ID` e `DISCORD_CONSOLE_CHANNEL_ID` | Canais para eventos e console. |

Na primeira execução, defina `FORCE_SYNC_COMMANDS=true` para sincronizar os comandos. Após conferir o log, volte a `false` para as próximas partidas. Repita ao mudar os comandos ou o escopo.

```sh
PYTHONPATH=src python -m crias_bot
```

Confira `/mc status` antes de qualquer ação administrativa. Se os comandos não aparecerem, confira a sincronização e o ID do servidor. Se aparecerem mas falharem, revise endereço, TLS, token e a unidade atendida pelo agente.

## Testar sem iniciar o bot

```sh
python -m pip install pytest==8.0.2 pytest-asyncio==0.23.5 pytest-cov==4.1.0
PYTHONPATH=src python -m pytest tests/ -q
```

Consulte [config.py](src/crias_bot/config.py) para os campos lidos e [agent_client.py](src/crias_bot/agent_client.py) para conexão, cache e reconexão.
