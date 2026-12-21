#!/bin/bash
# Local/CI short Python Hub contracts. No package install, no service writes.
set -euo pipefail
cd "$(dirname "$0")/.."
if [ "$(id -u)" -eq 0 ]; then
    echo 'Hub contracts require a normal user' >&2
    exit 2
fi
command -v python3 >/dev/null
export PYTHONDONTWRITEBYTECODE=1
python3 tests/hub-baseline-test.py
python3 tests/hub-gum-negative-test.py
python3 tests/hub-c03-evidence-test.py
python3 tests/hub-vm-validation-test.py
python3 tests/hub-launch-contract.py
