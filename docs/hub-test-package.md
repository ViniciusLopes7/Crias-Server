# Pacote experimental do Hub Go — Linux AMD64

Artefato de testes, não release oficial. Não substitui o Hub Bash, não
instala pacotes e não muda serviços. O workflow compila o SHA exato com
Go 1.27.4 e publica somente após testes Go/race, contratos negativos,
smoke PTY Go-only e govulncheck. Não homologa hardware físico, SSH ou M2.

## Obter pelo GitHub Actions

Abra Actions → **Hub experimental test package**, selecione a execução
aprovada e baixe o artefato crias-hub-test-linux-amd64-<SHA curto>.
Retenção: três dias. O ZIP do Actions contém TAR.GZ e SHA256SUMS externo.
Compare o checksum externo com o resumo da execução autenticada.
O TAR.GZ mantém permissões de execução.

O workflow roda automaticamente no PR #48 quando arquivos relevantes mudam.
Após integração à branch padrão, pode ser acionado manualmente em Run
workflow. Não é necessário merge nem release para obter o pacote do PR.

## Verificação e extração na VM

Use conta sem root, Linux x86_64 e Python 3.10+. Não é necessário instalar
Go para executar o binário ou quick/full; a auditoria de código e --build
exigem a toolchain e cache. Para Bash/Gum, mantenha a instalação de teste
existente e Gum saudável. Use um diretório separado do checkout Git.

Após extrair o ZIP em pasta contendo somente este pacote:

~~~bash
sha256sum -c SHA256SUMS
mkdir hub-test
tar -xzf crias-hub-test-linux-amd64-*.tar.gz -C hub-test
cd hub-test
sha256sum -c SHA256SUMS
cat SOURCE_COMMIT VERSION WORKFLOW_RUN
./bin/crias-tui-next --version
~~~

Execute cada etapa e pare em qualquer falha; não execute se checksum divergir.
Checksums verificam integridade; a origem confiável é o artefato da execução
autenticada no GitHub com SHA correspondente, não apenas um hash isolado.

## Executar a bateria na VM

O executor atual exige checkout Git limpo no mesmo commit do binário.
A pasta reference/ contém scripts, locks e documentação para inspeção,
mas não é um checkout. Não copie arquivos sobre outro candidato.
Use checkout autenticado do repositório privado. O pacote deve ficar fora
da árvore Git. Em Bash, estando na pasta hub-test:

~~~bash
package="$(pwd -P)"
source_sha="$(cat "$package/SOURCE_COMMIT")"
binary="$package/bin/crias-tui-next"
expected="$(sha256sum "$binary" | cut -d ' ' -f 1)"
# Ajuste o caminho para seu checkout existente.
cd "$HOME/Crias-Server"
git fetch origin feat/hub-go-c03-metrics
git switch --detach "$source_sha"
test "$(git rev-parse HEAD)" = "$source_sha"
test -z "$(git status --porcelain)"
python3 tools/hub-vm-validation.py \
  --binary "$binary" --expected-binary-sha256 "$expected" --mode quick
~~~

Não use reset ou force para limpar alterações. Se Bash/Gum não estiverem
disponíveis, use explicitamente --go-only e mantenha a comparação pendente.
O padrão testa /usr/local/bin/crias-tui; use --legacy para outro caminho
confiável. Não é preciso instalar o binário: execute-o do pacote verificado.

Após quick aprovado, repita a chamada com --mode full. São 30 sessões,
600s em repouso por perfil Go e 600s Gum, aproximadamente 50 minutos só
de idle. Não é homologação física. O executor gera report.json e logs
em diretório privado no HOME; envie report.json e sanitize logs antes
de compartilhar. evidence/ contém resultados do runner, não da sua VM.
Veja reference/docs/hub-c03-host-validation.md e o documento correspondente
no checkout para critérios e testes manuais. M2 permanece aberto.
