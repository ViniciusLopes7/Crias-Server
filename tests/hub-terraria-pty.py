"""Run the installed Hub against a local command recorder, without game assets."""
import os
from pathlib import Path
import socket
import subprocess
import sys
import tempfile
import time

import pexpect


def check(home, env):
    root = home / ".local/share/crias-hub"
    game = root / "terraria"
    game.mkdir(mode=0o700)
    worlds = game / "worlds"
    worlds.mkdir(mode=0o700)
    (game / "config").mkdir(mode=0o700)
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    (game / "config/serverconfig.txt").write_text(
        f"worldpath={worlds}\nworld={worlds}/lab.wld\nport={port}\n"
        "maxplayers=8\npassword=hidden-test-value\n")
    binary = game / "TerrariaServer.bin.x86_64"
    binary.write_text("""#!/bin/sh
while read -r line; do
    echo "$line" >> commands
    if [ "$line" = exit ]; then exit 0; fi
done
""")
    binary.chmod(0o700)
    record = game / "commands"
    with pexpect.spawn(str(home / ".local/bin/hub"), env=env, encoding="utf-8",
                       dimensions=(17, 64), timeout=8) as term:
        see = term.expect_exact

        def send(text):
            time.sleep(.15)
            term.send(text)
            time.sleep(.16)

        def click(x, y):
            pos = f"0;{x+1};{y+1}"
            send(f"\x1b[<{pos}M\x1b[<{pos}m")

        see("Amethyst Grafite")
        send("3\r")
        see("Terraria oficial")
        click(4, 2)
        see("lab.wld")
        assert "hidden-test-value" not in term.before
        see("Iniciar e controlar")
        click(3, 7)
        see("Digite iniciar")
        send("iniciar\r")
        see("Sessão local")
        send("\x1b")
        see("Salvar e parar o servidor?")
        send("\x1b")
        see("Ver console")
        assert not record.exists()
        click(3, 4)
        assert not record.exists()
        send("\r")
        see("Enter para voltar")
        assert record.read_text() == "save\n"
        send("\r")
        see("Sessão local")
        send("\x1b")
        see("Salvar e parar o servidor?")
        send("\r")
        see("Aguardando o encerramento")
        see("Enter para voltar")
        assert record.read_text() == "save\nexit\n"
        send("\r")
        see("Iniciar e controlar")
        send("\x1b")
        see("Enter para voltar")
        send("\r")
        see("Amethyst Grafite")
        send("\x1b")
        term.expect(pexpect.EOF)


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as tmp:
        env = dict(os.environ, HOME=tmp, TERM="xterm-256color", SHELL="/bin/bash",
                   NO_COLOR="1", HUB_MOUSE="1", HUB_UI="amethyst")
        subprocess.run([Path(sys.argv[1]).resolve(), "-no-open"], check=True, env=env)
        check(Path(tmp), env)
        print("PASS: Terraria fixture, cancel, save and confirmed exit")
