"""Teste isolado do index.html da gh-pages. Uso: python3 rc7-bootstrap-test.py index.html (requer pexpect)."""
from hashlib import sha256
import os
from pathlib import Path
import subprocess
import sys
import tempfile

import pexpect

source = Path(sys.argv[1]).read_text()
tools = "uname sha256sum mktemp chmod rm readlink curl".split()
assert os.geteuid() != 0, "Execute como usuário comum"


def check(name, absent, response, expected, mode="sudo", interactive=True):
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        commands = root / "bin"
        commands.mkdir()
        admin = root / "admin"
        admin.mkdir()
        # Nunca usar os caminhos administrativos do host durante o teste.
        script = source.replace("/usr/bin/", str(admin) + "/").replace(
            "/etc/arch-release", str(root / "arch")).replace("/etc/ssl/", str(root / "ssl") + "/")
        # Recalcular os metadados apenas para os caminhos simulados deste teste.
        marker = "# Crias Hub C03 RC7"
        old = source[source.index(marker):].encode()
        new = script[script.index(marker):].encode()
        script = script.replace(sha256(old).hexdigest(), sha256(new).hexdigest())
        script = script.replace(f"-n {len(old)+1} ", f"-n {len(new)+1} ")
        script = script.replace(f"== {len(old)} ", f"== {len(new)} ")
        (root / "arch").touch()
        if "tls" not in absent:
            (root / "ssl").mkdir()
            (root / "ssl/cert.pem").write_text("test")
        (root / "input").write_text(script)
        for tool in tools:
            if tool not in absent and tool != "curl":
                (commands / tool).symlink_to("/usr/bin/" + tool)
        fake = root / "fake"
        fake.write_text('#!/bin/bash\necho download >> "$HOME/trace"\nexit 55\n')
        fake.chmod(0o700)
        if "curl" not in absent:
            (commands / "curl").symlink_to(fake)
        stub = """#!/bin/bash
echo "${0##*/} $*" >> "$HOME/trace"
case ${0##*/} in
sudo) shift; exec "$@";;
su) exec /bin/bash -c "$4";;
esac
case $MODE in
failure) exit 1;;
incomplete) exit 0;;
esac
for pkg in "$@"; do
 case $pkg in
 coreutils) for tool in uname sha256sum mktemp chmod rm readlink; do
  [[ -x "$HOME/bin/$tool" ]] || /bin/ln -s "/usr/bin/$tool" "$HOME/bin/$tool"
 done;;
 curl) /bin/ln -s "$HOME/fake" "$HOME/bin/curl";;
 ca-certificates) /bin/mkdir "$HOME/ssl"; echo test > "$HOME/ssl/cert.pem";;
 esac
done
exit 0
"""
        for cmd in ("pacman", "sudo", "su"):
            if mode == "none" and cmd != "pacman" or mode == "su" and cmd == "sudo" or mode == "nopac" and cmd == "pacman":
                continue
            (admin / cmd).write_text(stub)
            (admin / cmd).chmod(0o700)
        env = dict(HOME=tmp, PATH=str(commands), MODE=mode, LANG="C.UTF-8")
        command = '/bin/cat "$HOME/input" | /bin/bash'
        if interactive:
            with pexpect.spawn("/bin/bash", ["-c", command], env=env, timeout=6, encoding="utf8") as child:
                if response is not None:
                    child.expect_exact("Digite instalar")
                    assert not (root / "trace").exists()
                    child.sendline(response)
                child.expect_exact(expected)
                child.expect(pexpect.EOF)
                child.close()
                assert child.exitstatus != 0
        else:
            r = subprocess.run(["/bin/bash", "-c", command], env=env, capture_output=True, text=True)
            assert r.returncode and expected in r.stderr
        trace = (root / "trace").read_text() if (root / "trace").exists() else ""
        if response == "instalar":
            packages = []
            if set(absent).intersection(tools[:-1]):
                packages.append("coreutils")
            if "curl" in absent:
                packages.append("curl")
            if "tls" in absent:
                packages.extend(["ca-certificates", "ca-certificates-mozilla"])
            assert trace.splitlines()[1] == "pacman -S " + " ".join(packages), trace
            assert ("download" in trace) == (mode not in ("failure", "incomplete"))
        elif absent:
            assert not trace
        else:
            assert trace == "download\n"
        assert not list(root.glob(".crias-rc7.*"))
        print("PASS", name)


for tool in tools + ["tls"]:
    check(tool, [tool], "instalar", "Baixando")
check("conjunto", tools + ["tls"], "instalar", "Baixando")
check("sem sudo", ["sha256sum"], "instalar", "Baixando", "su")
check("recusa", tools, "", "cancelada")
check("resposta inválida", tools, "sim", "cancelada")
check("sem terminal", tools, None, "Sem terminal", interactive=False)
check("sem administrador", tools, None, "Sem sudo ou su", "none")
check("sem pacman", tools, None, "requer Arch", "nopac")
check("falha", tools, "instalar", "Falha", "failure")
check("incompleto", tools, "instalar", "Ainda faltam", "incomplete")
check("sem pendências", [], None, "Baixando")
