"""Quick Hub checks and native distribution boundary."""
from pathlib import Path
import subprocess
import sys

root = Path(__file__).resolve().parents[1]
for folder in ("crias-hub", "minecraft", "terraria", "shared", "."):
    base = root / folder
    scripts = base.glob("*.sh") if folder == "." else base.rglob("*.sh")
    for script in scripts:
        raise SystemExit(f"Runtime shell script: {script}")
for game in ("minecraft", "terraria"):
    unit = (root / game / f"{game}.service").read_text()
    expected = f"ExecStart=/usr/local/bin/crias-hubctl {game}-launch -dir /opt/{game}-server -exec"
    if [line for line in unit.splitlines() if line.startswith("ExecStart=")] != [expected]:
        raise SystemExit(f"Unexpected launcher for {game}")
for name in ("hub-gum-negative-test", "hub-c03-evidence-test", "hub-vm-validation-test"):
    subprocess.run([sys.executable, "-B", f"tests/{name}.py"], cwd=root, check=True)
