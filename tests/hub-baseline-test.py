#!/usr/bin/env python3
"""Smoke test the numeric benchmark using actual legacy Hub with fixtures."""
import json
import subprocess
import sys
from pathlib import Path

root = Path(__file__).resolve().parents[1]
tool = root / "tools/hub-baseline.py"
for stack in ("minecraft", "terraria"):
    result = subprocess.run(
        [sys.executable, str(tool), "--stack", stack, "--samples", "2"],
        check=True, capture_output=True, text=True, timeout=45,
    )
    report = json.loads(result.stdout)
    assert report["mode"] == "fixture"
    assert report["stack"] == stack
    assert report["startup_ms"]["count"] == 2
    assert report["navigation_ms"]["count"] == 4
    assert len(report["hub_sha256"]) == 64
    assert len(report["samples"]) == 2
    for row in report["samples"]:
        assert row["startup_ms"] >= 0
        assert len(row["navigation_ms"]) == 2
        assert all(value >= 0 for value in row["navigation_ms"])
bad = subprocess.run(
    [sys.executable, str(tool), "--samples", "0"],
    capture_output=True, text=True, timeout=10,
)
assert bad.returncode != 0 and not bad.stdout
print("OK: benchmark PTY fixture, both stacks, JSON and invalid argument")

# Regression: a correct prompt alone cannot establish the destination.
import os
import tempfile

assert os.geteuid() != 0
with tempfile.TemporaryDirectory() as tmp:
    fixture = Path(tmp) / "hub.sh"
    prompt = "Escolha (numero ou nome, Enter para voltar): "
    good = (
        "main() {\n"
        "printf 'Menu principal — Minecraft\\nSair\\n%s' '" + prompt + "'; read -r _\n"
        "printf 'Servidor — Minecraft\\nVoltar\\n%s' '" + prompt + "'; read -r _\n"
        "printf 'Menu principal — Minecraft\\nSair\\n%s' '" + prompt + "'; read -r _\n"
        "printf 'Crias-Server Hub encerrado.\\n'\n}\n"
    )
    for body, marker in (
        (good.replace("Servidor — Minecraft", "WRONG SCREEN"), "unexpected numeric menu frame"),
        (good.replace("main() {", "main() {\n(sudo echo intercepted) || :"),
         "unexpected administrative operation"),
        (good.replace("printf 'Crias-Server Hub encerrado.", "(sudo echo intercepted) || :\nprintf 'Crias-Server Hub encerrado."),
         "unexpected administrative operation"),
    ):
        fixture.write_text(body)
        bad = subprocess.run([sys.executable, str(tool), "--hub", str(fixture),
                              "--samples", "1", "--timeout", "2"],
                             capture_output=True, text=True, timeout=10)
        assert bad.returncode == 1 and not bad.stdout, bad
        assert marker in bad.stderr, bad.stderr
print("OK: numeric menu identity and forbidden output regressions")

