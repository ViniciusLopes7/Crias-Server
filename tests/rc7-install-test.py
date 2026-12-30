"""Uso: python3 tests/rc7-install-test.py gh-pages/hub/hub.sh rc7/crias-install [rc6/crias-install]
Requer pexpect, conta comum e instaladores oficiais. Sem acesso à rede ou ao pacman.
"""
from hashlib import sha256
import os
from pathlib import Path
import subprocess
import sys
import tempfile

import pexpect

script, installer, *old = [Path(p).resolve() for p in sys.argv[1:]]
assert os.geteuid() != 0
assert sha256(installer.read_bytes()).hexdigest() == "5b9521aa1b7ae3e7a748bb4119c85396c2fc600353728a3b23ee06ef5b4b1596"
if old:
    assert sha256(old[0].read_bytes()).hexdigest() == "c2ec4a1a7d948b5f207a77de15b9dc793148145ed82cd98c1060e6bc736f1d7a"


def prepare(home):
    curl = home / "curl"
    curl.write_text("""#!/bin/bash
echo download >> "$HOME/trace"
while [[ $# -gt 0 && $1 != -o ]]; do shift; done
cp "$PAYLOAD" "$2"
""")
    curl.chmod(0o700)
    return dict(HOME=str(home), PATH=f"{home}:/usr/bin:/bin", SHELL="/bin/bash",
                TERM="xterm-256color", PAYLOAD=str(installer), LANG="C.UTF-8")


def run(status, message):
    result = subprocess.run(["bash", script], env=env, capture_output=True, text=True, timeout=30)
    assert result.returncode == status and message in result.stdout + result.stderr, result
    assert not list(home.glob(".crias-rc7.*"))
    print("PASS", message, status)


def confirm(word, reply, expected):
    with pexpect.spawn("/bin/bash", [str(script)], env=env, timeout=20, encoding="utf8") as child:
        child.expect_exact("Digite " + word)
        child.sendline(reply)
        child.expect_exact(expected)
        child.expect(pexpect.EOF)
        child.close()
        assert child.exitstatus == 0
    print("PASS", word, reply or "cancelar")


with tempfile.TemporaryDirectory(prefix="hub rc7 ") as tmp:
    home = Path(tmp)
    env = prepare(home)
    hub = home / ".local/bin/hub"
    rc = home / ".bashrc"
    target = home / "custom"
    target.write_text("# pessoal")
    rc.symlink_to(target)
    run(1, "Integração do terminal incompleta")
    run(1, "Integração do terminal incompleta")
    assert rc.is_symlink() and target.read_text() == "# pessoal"
    rc.unlink()
    rc.write_text("# perfil original")
    run(0, "já instalada")
    run(0, "já instalada")
    assert rc.read_text().startswith("# perfil original")
    assert rc.read_text().count(">>> Crias Hub") == 1
    hub.unlink()
    run(1, "Atalho ausente")
    confirm("registrar", "", "preservada")
    assert not hub.is_symlink()
    confirm("registrar", "registrar", "já instalada")
    assert hub.is_symlink()
    tui = home / ".local/share/crias-hub/native/bin/crias-tui-next"
    with tui.open("ab") as output:
        output.write(b"corrupt")
    run(1, "incompleta ou alterada")
    tui.unlink()
    run(1, "incompleta ou alterada")
    assert (home / "trace").read_text() == "download\n"
    hub.unlink()
    hub.write_text("outro")
    run(1, "outro hub")
    assert hub.read_text() == "outro"

if old:
    with tempfile.TemporaryDirectory() as tmp:
        home = Path(tmp)
        env = prepare(home)
        subprocess.run([old[0], "-no-open"], env=env, check=True, capture_output=True)
        hub = home / ".local/bin/hub"
        world = home / ".local/share/crias-hub/instances/example/world/level.dat"
        world.parent.mkdir(parents=True, exist_ok=True)
        world.write_bytes(b"preserve")
        confirm("atualizar", "", "preservada")
        assert "RC6" in subprocess.check_output([hub, "version"], env=env, text=True)
        assert not (home / "trace").exists()
        confirm("atualizar", "atualizar", "RC7 instalada")
        assert "RC7" in subprocess.check_output([hub, "version"], env=env, text=True)
        assert world.read_bytes() == b"preserve"
        assert not list(home.glob(".crias-rc7.*"))
