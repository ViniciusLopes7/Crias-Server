# Instalar ou atualizar um MRPack

## Já tenho o arquivo

Use um arquivo de origem confiável. Os mods serão executados com as permissões da conta do jogo.

```sh
hub java "$HOME/Downloads/meu-pacote.mrpack"
hub install "$HOME/Downloads/meu-pacote.mrpack"
```

O índice define a versão do Minecraft e o loader. Na seleção de origem, **F4** alterna os arquivos opcionais do servidor. Na revisão, confira o ID, o Java, a memória e os hashes. Se concordar com a EULA, marque **e** e confirme com Enter.

## Quero escolher pelo Modrinth

Em `hub install`, selecione MRPack/Modrinth e informe `modrinth:PROJETO`, trocando `PROJETO` pelo identificador. Para escolher uma versão antes de abrir o painel, consulte o catálogo pelo terminal.

```sh
hub search "Better MC"
hub releases PROJETO 1.20.1 forge
hub fetch PROJETO "$HOME/Downloads/pacote.mrpack" VERSAO
```

Use o projeto encontrado e o identificador da versão desejada. Escolha um arquivo de destino novo. Se não houver uma combinação compatível, reveja o filtro. Trocar apenas o nome do arquivo não muda a versão declarada.

## Quero atualizar o mesmo mundo

1. Pare as JVMs locais e guarde um [ZIP verificado](../restore.md) fora do catálogo.
2. Em `hub play`, selecione o ID existente e pressione **u**. Informe o novo MRPack.
3. Na revisão, pressione **d**. Compare Java, loader, mods removidos, configurações em conflito e espaço estimado por volume. Esc retorna à revisão.
4. Confirme somente depois de conferir o destino. O Hub testa a nova geração com uma cópia do mundo. Se falhar, a geração anterior continua selecionada.
5. Antes de retomar a partida, confira o mundo, itens e dimensões relevantes. Uma inicialização bem-sucedida cobre apenas parte da compatibilidade.

Veja [o que é preservado e como voltar](../updates.md) ou consulte a [referência de instalação por linha de comando](../hub-arch.md#mrpack-no-gerenciador-local-em-go).
