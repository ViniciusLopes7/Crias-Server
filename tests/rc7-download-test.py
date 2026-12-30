"""Uso: python3 tests/rc7-download-test.py /caminho/gh-pages/index.html

Usa pexpect, Bash, curl e wget reais com um servidor HTTP local. Nenhum pacote é instalado.
"""
from html import unescape
from http.server import BaseHTTPRequestHandler, HTTPServer
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
from threading import Thread

URL = "https://viniciuslopes7.github.io/Crias-Server/"
page = Path(sys.argv[1])
script = page.read_bytes()
assert script.rstrip().endswith(b"FIM_RC7")
site = unescape((page.parent / "hub/index.html").read_text()).replace("<wbr>", "")
readme = (Path(__file__).resolve().parents[1] / "README.md").read_text()
assert os.geteuid() != 0, "Execute como usuário comum"

standalone = page.parent / "hub/hub.sh"
assert 'href="hub.sh" download="hub.sh"' in site
assert 'bash hub.sh' in readme and '<code>bash hub.sh</code>' in site
# A versão para download e a página devem executar o mesmo instalador.
def body(data):
    return data[data.index(b"crias_rc7() ("):].replace(b"# </script>\n", b"")


assert body(standalone.read_bytes()) == body(script)
with tempfile.TemporaryDirectory() as directory:
    partial = Path(directory) / "hub.sh"
    partial.write_bytes(standalone.read_bytes()[:-5])
    result = subprocess.run(["bash", partial], env=dict(HOME=directory, PATH="/bin"),
                            timeout=3, capture_output=True)
    assert result.returncode == 1 and b"Arquivo incompleto" in result.stderr
    print("PASS hub.sh incompleto")


# Até um retorno vazio do servidor é um erro, mesmo com HTTP 200.
class Response(BaseHTTPRequestHandler):
    def do_GET(self):
        code, payload, size = self.server.reply
        self.send_response(code)
        self.send_header("Content-Length", str(size))
        self.end_headers()
        self.wfile.write(payload)

    def log_message(self, *args):
        pass


def test(server, tool):
    flags = "-qf" if tool == "curl" else "-nv -t1 -O-"
    cmd = f'(s=$({tool} {flags} {URL})&&\n[[ $s = *FIM_RC7 ]]&&bash<<<$s)'
    assert cmd in readme and cmd + "</code>" in site
    assert max(map(len, cmd.splitlines())) <= 72
    assert len(cmd) <= (95 if tool == "curl" else 104)
    assert not re.search(r"Crias-Server/?\s*\|\s*bash", readme + site)

    with tempfile.TemporaryDirectory() as directory:
        root = Path(directory)
        env = dict(HOME=directory, PATH=directory + ":/usr/bin:/bin", LC_ALL="C")
        # Só a primeira chamada vai à rede local. A segunda simula falha no binário.
        for name in ("curl", "wget"):
            binary = shutil.which(name)
            assert binary, name
            wrapper = root / name
            wrapper.write_text(f'''#!/bin/bash
if [[ "$1" == "-q" ]]; then
    echo binary >> "$HOME/trace"
    exit 28
fi
exec "{binary}" "$@"
''')
            wrapper.chmod(0o700)

        local = "http://127.0.0.1:%d/" % server.server_port
        command = cmd.replace(URL, local)
        # Um comando válido logo no início detecta execução prematura por pipe.
        probe = b'echo early >> "$HOME/trace"\n'
        cases = [
            ("HTTP 500 com corpo", 500, probe, 0, 22 if tool == "curl" else 8),
            ("HTTP 404", 404, b"", 0, 22 if tool == "curl" else 8),
            ("HTTP 204", 204, b"", 0, 1),
            ("HTTP 200 vazio", 200, b"", 0, 1),
            ("HTML", 200, b"<html>erro</html>", 0, 1),
            ("corte sem erro HTTP", 200, probe, 0, 1),
            ("corte após a chamada", 200, script[:-5], 0, 1),
            ("apenas parte da marca", 200, probe+b"# FIM_RC", 0, 1),
            ("marcador fora do final", 200, probe+b"# FIM_RC7 extra", 0, 1),
            ("corte no início", 200, script[:35], 100, 18 if tool == "curl" else 4),
            ("corte no meio", 200, script[:len(script)//2], 100, 18 if tool == "curl" else 4),
            ("corte no fim", 200, script[:-3], 3, 18 if tool == "curl" else 4),
            ("falha mesmo com marcador", 200, script, 1, 18 if tool == "curl" else 4),
            ("falha do binário", 200, script, 0, 28),
        ]
        for title, code, payload, extra, status in cases:
            server.reply = code, payload, len(payload) + extra
            result = subprocess.run(["bash", "-c", command], env=env, timeout=8,
                                    capture_output=True, text=True)
            trace = root / "trace"
            assert result.returncode == status, (tool, title, result)
            assert (trace.read_text() if trace.exists() else "") == ("binary\n" if status == 28 else "")
            assert not list(root.glob(".crias-rc7.*"))
            assert not (root / ".local").exists()
            print("PASS", tool, title, status)

        # O primeiro Enter não deve disparar o download antes da segunda linha.
        import pexpect
        env.update(PS1="start> ", PS2="next> ", TERM="dumb")
        trace.unlink()
        with pexpect.spawn("/bin/bash", ["--norc", "-i"], env=env, timeout=6, encoding="utf8") as term:
            term.expect_exact("start> ")
            first, second = command.splitlines()
            term.sendline(first)
            term.expect_exact("next> ")
            assert not trace.exists()
            term.sendline(second)
            term.expect_exact("start> ")
            term.sendline('echo rc=$?')
            term.expect_exact("rc=28")
            assert trace.read_text() == "binary\n"
            term.sendline("exit")
            term.expect(pexpect.EOF)
        print("PASS", tool, "entrada manual em terminal")

        # Mesmo que o download do binário termine com sucesso, o SHA deve conferir.
        (root / "curl").write_text("""#!/bin/bash
if [[ "$1" == "-q" ]]; then
    while [[ $# -gt 0 && $1 != -o ]]; do shift; done
    echo 'touch "$HOME/ran"' > "$2"
    exit 0
fi
exec "{curl_path}" "$@"
""".replace("{curl_path}", shutil.which("curl")))
        result = subprocess.run(["bash", "-c", command], env=env, timeout=8, capture_output=True)
        assert result.returncode == 1 and b"Arquivo inv" in result.stderr
        assert not (root / "ran").exists() and not list(root.glob(".crias-rc7.*"))
        print("PASS", tool, "binário adulterado")


with HTTPServer(("127.0.0.1", 0), Response) as http:
    worker = Thread(target=http.serve_forever, daemon=True)
    worker.start()
    try:
        for client in ("curl", "wget"):
            test(http, client)
    finally:
        http.shutdown()
        worker.join()
