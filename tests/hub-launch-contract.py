"""Execute na raiz do checkout Crias-Server com Python 3 e Bash, sem privilégios."""
import re
import subprocess
import tempfile
from pathlib import Path

root = Path.cwd()
install = (root / "install.sh").read_text()
block = install.split('cat > "$sshd_dropin" << EOF\n',1)[1].split('\nEOF',1)[0]
if re.findall(r'(?mi)^\s*PermitRootLogin\s+(\S+)',block)!=['no']:
    raise RuntimeError("Diretiva SSH divergente no arquivo gerado")
calls = re.findall(r'(?m)^\s*(useradd [^\n]+)',install)
if [x for x in calls if '"$ssh_user"' in x] != ['useradd -m -s /bin/bash "$ssh_user"']*2:
    raise RuntimeError("Verificar as duas rotas de criação do usuário SSH")
print("PASS SSH: diretiva do drop-in e duas rotas de criação de conta (estático)")
with tempfile.TemporaryDirectory() as tmp:
    d = Path(tmp)
    java = d/"probe"
    java.write_text('#!/bin/bash\nif [[ $1 == -version ]]; then echo \'openjdk version "21.0.13"\'; else printf "%s\\n" "$@" >"$SERVER_DIR/args"; fi\n')
    java.chmod(0o700)
    (d/"server.jar").touch()
    (d/"server.properties").write_text("server-port=0\n")
    for loader in ("vanilla","fabric","quilt","forge","neoforge"):
        if loader in ("forge","neoforge"):
            p = d/"libraries"/"net"/"test"/loader/"test"/"unix_args.txt"
            p.parent.mkdir(parents=True)
            p.write_text("-cp\n.\nProbe\n")
        (d/"runtime.env").write_text(f"MINECRAFT_LOADER={loader}\nMINECRAFT_VERSION=1.21\nMIN_RAM=32M\nMAX_RAM=128M\n")
        args = d/"args"
        args.unlink(missing_ok=True)
        subprocess.run(["bash",root/"minecraft/start-server.sh"],env={"PATH":"/usr/bin:/bin","JAVA_BIN":str(java),"SERVER_DIR":tmp,"HOME":tmp},check=True,stdout=subprocess.DEVNULL)
        if args.read_text().splitlines().count("-Dfabric.log.disable-ansi=true") != int(loader in ("fabric","quilt")):
            raise RuntimeError("Flag incorreta para "+loader)
        print("PASS flag de log",loader)
