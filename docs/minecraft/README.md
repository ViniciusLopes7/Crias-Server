# Minecraft no Hub

Para criar seu primeiro servidor na RC5, use `hub install`. Para administrar os que já existem, use `hub play`. Na RC4, entre pelo menu e escolha **1** ou **2**.

## Criar uma instância

1. Consulte `hub java 1.20.1` para ver o Java recomendado para a versão escolhida. Use `hub setup` se precisar revisar as dependências do Arch.
2. Execute `hub install 1.20.1` para iniciar com essa versão ou escolha um [modpack](modpacks.md).
3. Informe um ID como `aventura`. Use de 1 a 24 caracteres, começando por uma letra minúscula. Os demais podem ser letras minúsculas, números ou hífens.
4. Selecione Vanilla, Fabric, Quilt, Forge, NeoForge ou MRPack. **F3** abre os ajustes de porta e heap. Compare o limite com a [memória disponível](../hardware-tuning.md).
5. Confira o resumo, a origem dos arquivos e o Java. Use **e** apenas se concordar com a [EULA](https://aka.ms/MinecraftEULA). Confirme com Enter.
6. Com a instância selecionada, pressione Enter, confira a ação e confirme. Abra os logs com **l** e o console com **c**. Para parar, selecione o servidor ativo e pressione Enter.

Se a instalação foi interrompida, consulte `hub list` fora do painel. Se o ID ainda não estiver cadastrado, repita o assistente com o mesmo ID para recuperar o rascunho disponível. Confira a origem e os hashes novamente.

## Importar uma pasta existente

Pare o servidor de origem e faça uma cópia externa. Para um servidor compatível com `server.jar`, gere um perfil com um ID livre. Use nomes novos para os arquivos de trabalho.

```sh
hub profile aventura > aventura.json
```

Revise `World`, `Game`, `RCON`, `Query`, `Voice`, `JavaMajor`, `Heap` e `Limit`. Confira a correspondência com `server.properties` e os arquivos da pasta. A proposta de perfil não reserva portas. Para loaders com bibliotecas e argumentos próprios, prefira o assistente de MRPack.

```sh
hub import aventura.json "$HOME/servidor-parado"
hub path aventura
hub doctor aventura
```

O Hub copia a pasta para o catálogo. A partir daí, o caminho retornado por `hub path` identifica a geração ativa. Confira o mundo antes de liberar acesso aos jogadores.

[Outra instância ou serviço persistente](../hub-minecraft-instances.md) · [Mods e voz](mods.md) · [Backup](../restore.md)
