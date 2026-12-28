# Hub Go C03 RC5 para Arch Linux x86-64

Use uma conta comum. Antes de atualizar, guarde uma cópia dos mundos fora do servidor. Na pasta extraída do artefato, confira os dois arquivos e a revisão de origem.

~~~sh
sha256sum -c SHA256SUMS && cat SOURCE_COMMIT
~~~

Se as duas somas conferirem e a revisão for a esperada, execute o instalador fornecido.

~~~sh
chmod 700 crias-install
./crias-install -guided
~~~

Para atualizar uma instalação, substitua o último comando por `./crias-install -update -guided`. Se usou uma raiz personalizada, informe a mesma pasta com -root. A preparação administrativa é opcional e afeta todo o host.

Abra um novo Bash. Compare a saída de hub version com SOURCE_COMMIT. Digite hub para abrir o painel ou hub doctor para diagnosticar o host. O Tab completa comandos e instâncias. O catálogo local e os serviços systemd usam cópias separadas dos mundos.

Para investigar uma falha da unidade alpha, use hub status alpha e hub logs alpha boot. Confira a causa e as cotas antes de iniciar de novo. A unidade gerada usa Restart=no. Habilitar a partida no boot é uma decisão separada do administrador.
