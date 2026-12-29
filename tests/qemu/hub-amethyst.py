"""Read-only PTY check for the installed Arch fixture, before and after reboot."""
import os
from pathlib import Path
import subprocess
import time

import pexpect


def main():
    home = Path.home()
    hub = home / ".local/bin/hub"
    if os.geteuid() == 0 or not hub.is_file():
        raise RuntimeError("expected the unprivileged account with the installed hub")
    env = dict(os.environ, TERM="xterm-256color", NO_COLOR="1", HUB_MOUSE="1")
    env.pop("HUB_UI", None)  # exercise the default
    root = Path(subprocess.check_output([hub, "path", "alpha"], text=True, env=env).strip())
    config = root / "config/test.toml"
    original = config.read_bytes()
    with pexpect.spawn(str(hub), env=env, encoding="utf-8",
                       dimensions=(17, 64), timeout=45) as term:
        def step(key, expected):
            time.sleep(.35)
            term.send(key)
            term.expect_exact(expected)

        term.expect_exact("Amethyst Grafite")
        term.expect_exact("Abrir painel")
        step("\x1b[<0;49;2M\x1b[<0;49;2m", "recursos detectados")
        step("p", "visíveis • PID")
        step("\x1b", "recursos detectados")
        step("4\r", "Perfil de CPU")
        step("2\r", "CPU · perfil temporário")
        step("\x1b", "Perfil de CPU")
        step("\x1b", "recursos detectados")
        step("9\r", "Escolha uma categoria")
        step("10\r", "Catálogo detalhado")
        step("10\r", "Selecione uma opção")
        step("alpha\r", "Configuração de mods")
        step("\r", "Revisar e salvar")
        step("1\r", "Editar linha 1")
        step("Z", "Z")
        step("\x1b", "Revisar e salvar")
        step("\x1b", "Escolha uma categoria")
        step("\x1b", "Amethyst Grafite")
        step("\x1b", pexpect.EOF)
        term.close()
        if term.exitstatus != 0:
            raise RuntimeError("hub did not exit normally")
    if config.read_bytes() != original:
        raise RuntimeError("canceled edit changed a mod file")
    print("PASS: installed Amethyst, mouse, processes, CPU and canceled mod edit")


if __name__ == "__main__":
    main()
