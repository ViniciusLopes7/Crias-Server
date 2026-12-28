# Quais testes o CI seleciona?

O [workflow principal](../.github/workflows/ci.yml) roda em pull requests para `main`, pushes em `main`, tags previstas no workflow e disparos manuais. O [classificador](../tools/ci-scope.py) usa a diferença completa entre revisões. Se faltar histórico, amplia a cobertura.

| Alteração isolada | Testes de execução do Hub | Agente | Bot |
| --- | --- | --- | --- |
| `README.md` da raiz ou Markdown em `docs/` | Não | Não | Não |
| Código em `crias-hub/` | Sim | Não | Não |
| `discord-agent/` fora de `proto/` | Sim | Sim | Não |
| `discord-bot/` ou `.dockerignore` | Sim | Não | Sim |
| `discord-agent/proto/`, workflows ou classificador | Sim | Sim | Sim |

Arquivos como `ROADMAP.md`, `CONTRIBUTING.md` e os READMEs dos componentes ficam fora da exceção para documentação geral. A seleção de um componente não implica publicação. O job de classificação e os verificadores independentes têm suas próprias condições.

O disparo manual padrão cobre a matriz integral. Para uma [homologação isolada do Hub](testing-qemu.md), selecione `validate_hub_install` e deixe `create_release` desativado. Para testar as regras sem consumir Actions, execute `python3 tests/ci-scope-test.py` na raiz.
