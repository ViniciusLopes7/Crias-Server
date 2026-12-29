"""Exercise the installed RC7 dashboard in an isolated home (requires pexpect)."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time

import pexpect


def check(home, env):
    program = str(home / ".local/bin/hub")

    beta_path = Path(subprocess.check_output([program, "path", "beta"], env=env, text=True).strip())

    def launch(rows, cols, **options):
        return pexpect.spawn(program, env={**env, **options}, encoding="utf-8",
                             dimensions=(rows, cols), timeout=12)

    def key(value):
        time.sleep(.18)
        term.send(value)
        time.sleep(.2)

    def click(x, y, button=0):
        pos = f"{button};{x+1};{y+1}"
        key(f"\x1b[<{pos}M\x1b[<{pos}m")

    with launch(17, 64) as term:
        see = term.expect_exact
        see("Amethyst Grafite")
        see("Abrir painel")
        click(48, 1)
        see("recursos detectados")
        click(26, 8)
        see("visíveis • PID")
        key("not-a-process-99999999999")
        see("Nenhum processo encontrado")
        click(30, 12)
        see("UID")
        key("\x1b")
        see("Amethyst Grafite")
        click(5, 1)
        see("Abrir painel")
        click(6, 2)
        see("instância local")
        click(3, 3)
        see("Amethyst Grafite")
        see("beta")
        registry = home / ".local/share/crias-hub/instances/registry.json"
        reserve = home / ".config/crias-hub/reserve-mib"
        before = json.loads(registry.read_text())
        key("r")
        see("Antes da alteração")
        key("1536")
        key("\t")
        key("768")
        key("\r")
        see("Confirmar alteração?")
        key("\x1b")
        see("Revisar")
        key("\x1b")
        see("Amethyst Grafite")
        assert before == json.loads(registry.read_text())
        click(30, 8)
        see("Antes da alteração")
        key("1536")
        key("\t")
        key("768")
        key("\r")
        see("Confirmar alteração?")
        key("\r")
        see("Amethyst Grafite")
        after = json.loads(registry.read_text())
        assert after["instances"]["alpha"] == before["instances"]["alpha"]
        beta = after["instances"]["beta"]["server"]
        assert (beta["Limit"], beta["Heap"]) == (1536, 768)
        key("r")
        see("Antes da alteração")
        key("1792")
        key("\r")
        see("Confirmar alteração?")
        # Simulate another client changing the catalog during review.
        beta["Name"] = "Updated"
        registry.write_text(json.dumps(after))
        key("\r")
        see("catálogo mudou")
        key("\r")
        see("Amethyst Grafite")
        assert json.loads(registry.read_text()) == after
        click(48, 1)
        see("recursos detectados")
        key("r")
        see("Antes da alteração")
        key("1152")
        key("\r")
        see("Confirmar alteração?")
        key("\r")
        see("Amethyst Grafite")
        assert reserve.read_text().strip() == "1152"
        key("r")
        see("Atual  1152 MiB")
        key("0")
        key("\r")
        see("Confirmar alteração?")
        key("\r")
        see("Amethyst Grafite")
        assert not reserve.exists()
        click(5, 1)
        see("Abrir painel")
        beta_backups = after["instances"]["beta"].get("backups") or {}
        key("\r")
        see("2/2  beta")
        see("Enter Iniciar")
        click(8, 7)
        see("Iniciar beta?")
        click(8, 7)
        click(8, 7, 2)
        see("Enter Iniciar")
        click(51, 1)
        see("Buscar")
        click(5, 6)
        see("Criar backup de beta?")
        key("\x1b")
        see("Enter Iniciar")
        click(5, 8)
        see("Perfil local")
        click(5, 3)
        click(5, 9)
        key("999999")
        key("\r")
        see("RAM acima do orçamento")
        click(2, 2, 2)
        see("Enter Iniciar")
        click(5, 10)
        see("Jogo · server.properties")
        for i, value in enumerate(("12", "8", "6")):
            click(3, i + 1)
            key("\x15" + value)
        click(53, 5)
        click(30, 8)
        see("Enter cria backup")
        click(30, 8)
        assert json.loads(registry.read_text()) == after
        key("\r")
        see("Jogo salvo. Backup")
        updated = json.loads(registry.read_text())["instances"]
        assert len(updated["beta"]["backups"]) == len(beta_backups) + 1
        assert updated["alpha"] == before["instances"]["alpha"]
        assert updated["beta"]["server"]["Limit"] == 1536
        props = (beta_path / "server.properties").read_text()
        assert "difficulty=hard" in props and "max-players=12" in props
        assert "view-distance=8" in props and "simulation-distance=6" in props
        click(53, 10)
        see("Backup 1/")
        click(34, 5)
        see("Publicar nova geração?")
        click(34, 5)
        click(1, 1, 2)
        see("Revisar")
        click(1, 1, 2)
        see("Enter Iniciar")
        click(53, 8)
        see("End Seguir")
        click(1, 1, 2)
        see("Enter Iniciar")
        click(30, 10)
        see("AGENDAMENTO LOCAL")
        click(28, 2)
        key("\r")
        see("Enter confirma")
        key("\x1b")
        see("Enter Iniciar")
        stable = registry.read_bytes()
        click(51, 1)
        see("Buscar")
        key("versoes")
        see("Versões do modpack")
        click(5, 3)
        see("VERSÕES | beta")
        click(6, 7)
        see("Atualizar modpack")
        key("\x1b[200~/tmp/pacote com espaço.mrpack\x1b[201~")
        see("pacote com espaço.mrpack")
        click(2, 1, 2)
        see("Enter Iniciar")
        key("i")
        see("Identificação")
        key("gamma")
        click(5, 7)
        see("Nova instância   /   gamma")
        click(50, 1)
        see("Versão do Minecraft")
        key("1.21.1")
        click(6, 7)
        see("Porta e consulta")
        click(45, 1)
        see("256 MiB")
        click(45, 2)
        click(4, 7)
        see("1.21.1")
        click(3, 1)
        see("Arquivo .mrpack")
        click(48, 7)
        see("sim")
        click(2, 2, 2)
        see("Enter Iniciar")
        key("f")
        see("Diagnóstico · beta")
        see("RAM e CPU")
        click(2, 1, 2)
        see("Enter Iniciar")
        assert registry.read_bytes() == stable
        term.setwinsize(10, 38)
        see("Amplie")
        click(8, 7)
        term.setwinsize(24, 80)
        see("Enter Iniciar")
        key("q")
        see("Amethyst Grafite")
        key("\x1b")
        term.expect(pexpect.EOF)

    with launch(24, 80, HUB_UI="classic") as term:
        term.expect_exact("Início")
        key("instancias\r")
        term.expect_exact("Instâncias locais")
        key("q")
        term.expect_exact("Início")
        key("\x1b")
        term.expect(pexpect.EOF)


if __name__ == "__main__":
    installer = Path(sys.argv[1]).resolve()
    smoke = Path(__file__).parent / "qemu/hub-cli.sh"
    with tempfile.TemporaryDirectory() as tmp:
        home = Path(tmp)
        env = dict(os.environ, HOME=tmp, TERM="xterm-256color", SHELL="/bin/bash",
                   NO_COLOR="1", HUB_MOUSE="1", HUB_UI="amethyst")
        subprocess.run([installer, "-no-open"], check=True, env=env)
        subprocess.run(["bash", smoke, "seed"], check=True, env=env)
        check(home, env)
        subprocess.run(["bash", smoke, "verify"], check=True, env=env)
        print("PASS: Amethyst, PTY mouse, focus, cancellation, resize and classic")
