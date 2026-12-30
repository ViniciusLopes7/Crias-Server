# O que você quer atualizar?

**Pré-release RC7** · Consulte o [guia do Amethyst Grafite](hub-rc7.md).

| Alvo | Onde atualizar | Como voltar |
| --- | --- | --- |
| Programa Hub | Instalador conferido ou `hub update ZIP SHA256` | `hub revert` se houver imagem anterior |
| Modpack Minecraft local | **u** em `hub play` | **v** ou `hub rollback ID GERAÇÃO` |
| Mundo de um backup local | [Restauração](restore.md) | Escolha o token do estado desejado |
| Cópia no systemd | Planeje a troca dos dados do serviço separadamente | Use o backup daquela cópia |
| Arch, Java ou .NET | Administração de pacotes do host | Planeje a recuperação do host antes da intervenção |

## Trocar o Hub

Feche as sessões locais e guarde uma cópia externa do catálogo. Use a mesma conta e a mesma raiz da instalação original. Para passar da RC6 à RC7, escolha um dos métodos.

- **Pelo painel** · Abra `hub`, escolha **9 → Atualizar pelo GitHub**, selecione **hub-c03-rc7** e confira a revisão antes de confirmar. Reabra o Hub.
- **Pelo comando curto** · Use o [instalador rápido](../README.md#instalar-a-rc7-por-download) em um terminal interativo na instalação padrão. Digite `atualizar` para confirmar ou pressione Enter para cancelar.
- **Manualmente** · Baixe `crias-install` e `crias-install.sha256` na [pré-release RC7](https://github.com/ViniciusLopes7/Crias-Server/releases/tag/hub-c03-rc7) em uma pasta nova. Siga o bloco abaixo.

Na pasta que contém o novo instalador e sua soma, execute apenas se confiar na origem.

```sh
sha256sum -c crias-install.sha256 && chmod 700 crias-install && ./crias-install -update -guided
```

Se a instalação usou `-root`, acrescente a mesma opção com o caminho absoluto. O assistente pode oferecer a atualização de `/usr/local/bin/crias-hubctl`. Confira os dois hashes. A troca administrativa é separada e requer confirmação. Verifique `hub version` e `hub info` em outra sessão da RC7.

`hub revert` reativa a imagem anterior da instalação pessoal. Se ela for RC4, reabra pelo [caminho completo](tutorial.md). Confira a cópia administrativa à parte. Se o controlador ativo estiver danificado, use o [controlador externo](hub-offline.md#distribuição-nativa-do-hub-para-linux-amd64).

## Trocar o modpack

Siga o [roteiro de atualização](minecraft/modpacks.md#quero-atualizar-o-mesmo-mundo). A nova geração recebe o mundo, `server.properties`, operadores, lista de acesso e banimentos. Os mods e scripts vêm da nova distribuição.

Em `config/`, `defaultconfigs/`, `serverconfig/` e `kubejs/config/`, o Hub compara o original registrado, a cópia local e a nova distribuição.

| O que mudou | Resultado esperado |
| --- | --- |
| Você manteve o original | Entra a versão do pacote, inclusive uma remoção. |
| Só você editou ou excluiu | O ajuste ou a exclusão permanece. |
| O pacote retirou um arquivo que você personalizou | A cópia personalizada permanece. |
| Há mudanças incompatíveis no mesmo caminho | A operação para. Guarde a edição e resolva o conflito antes de repetir. |
| A importação não tem histórico de padrões | Os arquivos locais existentes têm prioridade. Revise a compatibilidade manualmente. |

Para voltar, feche o painel, consulte `hub versions aventura` e use `hub rollback aventura GERAÇÃO` com o valor atual de `current`. Digite `rollback` quando solicitado. **O mundo volta ao ponto anterior à atualização.** Guarde o progresso posterior antes de confirmar. Para escolher outra data, use um [token de backup](restore.md).
