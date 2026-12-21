# Pacote experimental do Hub Go — Linux AMD64

Pré-release experimental, **não** release estável do Crias-Server.
Não substitui o Hub Bash, não instala pacotes, não muda serviços.
A tag hub-test-<SHA completo> não usa o prefixo v, a pré-release
não é latest e não aciona a publicação estável. O bootstrap e atualizador
legados consultam releases/latest (ou uma tag explicitamente escolhida);
não apontar o instalador para esta pré-release.

O empacotamento é manual. O padrão gera apenas o artefato. A opção publish_preview fica restrita à branch feat/hub-go-c03-metrics. O pacote inclui bin/crias-hubctl e o guia reference/docs/hub-offline.md. O teste de instalação usa um prefixo temporário sem sudo.

O workflow compila o SHA exato com Go 1.27.5, valida Go/race, contratos
negativos, PTY, govulncheck e a execução do pacote extraído sem Git/Go.
O job de publicação recebe apenas o artefato testado e tem permissão
contents:write limitada ao job; não executa scripts do checkout.
O pacote de Actions também permanece por três dias. A pré-release é
versionada por SHA e não sobrescrita automaticamente. Nenhum merge
ou release estável é necessário. Aprovação CI não homologa M2.

## Baixar via curl

Em Linux x86_64, conta normal, Python 3.10+, Bash, curl, tar e sha256sum.
Gum saudável e o Hub Bash instalado são necessários para a comparação
legada. Sem token, Git, GitHub CLI ou Go na máquina de teste.

Abra https://github.com/ViniciusLopes7/Crias-Server/releases e selecione a
pré-release Hub experimental correspondente ao commit aprovado. Substitua
SHA_COMPLETO abaixo pelo SHA de 40 caracteres dessa tag. Use diretório novo:

~~~bash
set -euo pipefail
sha=SHA_COMPLETO
base="https://github.com/ViniciusLopes7/Crias-Server/releases/download/hub-test-$sha"
archive="crias-hub-test-linux-amd64-${sha:0:12}.tar.gz"
mkdir "$HOME/crias-hub-test-${sha:0:12}"
cd "$HOME/crias-hub-test-${sha:0:12}"
curl -fL --retry 3 "$base/$archive" -o "$archive"
curl -fL --retry 3 "$base/SHA256SUMS" -o SHA256SUMS
sha256sum -c SHA256SUMS
mkdir hub-test
tar -xzf "$archive" -C hub-test
cd hub-test
sha256sum -c SHA256SUMS
test "$(cat SOURCE_COMMIT)" = "$sha"
./bin/crias-tui-next --version
~~~

Confirme o SHA e checksum com a página autenticada do projeto. Checksums
verificam integridade, não são assinatura. Pare em qualquer falha. Não
execute scripts de origens desconhecidas nem use curl | bash.

## Teste no notebook

Na pasta hub-test, execute:

~~~bash
./bin/crias-tui-next --telemetry
~~~

Após sair do TUI, execute o modo rápido, como usuário normal:

~~~bash
python3 reference/tools/hub-vm-validation.py --package --mode quick
~~~

O executor confere o manifesto e rejeita arquivos extras, links simbólicos e divergências; confere o SHA de
origem e o binário, registra a identidade do pacote no report.json e
verifica a integridade novamente ao final. Não inventa um checkout VCS.
Não precisa de Git ou Go nem consulta a rede. O padrão compara com
/usr/local/bin/crias-tui; use --legacy para outro caminho confiável ou
--go-only somente se não existir instalação legada de teste. Não use
--build, --source-audit ou --check-updates em modo --package; esses
parâmetros exigem checkout completo. O resultado inclui logs privados
no HOME, e report.json; mantenha-os fora da árvore do pacote e envie o relatório após revisar dados sensíveis. O candidato original 9316aac não contém as correções da auditoria #49: não use sua comparação como homologação definitiva.

Após quick aprovado, execute:

~~~bash
python3 reference/tools/hub-vm-validation.py --package --mode full
~~~

São 30 sessões, 600s de repouso por perfil Go mais 600s do Gum (cerca de
50 minutos só de idle). Teste também navegação, sensores, bateria,
temperatura e SSH real, sem alterar serviços. Ver reference/docs/hub-c03-host-validation.md
para roteiro manual e critérios. evidence/ contém observações do CI, não
do notebook. Hardware físico, desempenho controlado e M2 seguem abertos.

## Distribuição sem Bash

O artefato de testes inclui hub-native.zip com o controlador nativo e o painel Go. Para instalar o par, consulte a seção de distribuição nativa de reference/docs/hub-offline.md. O pacote externo mantém as ferramentas de validação e o controlador de compatibilidade.
