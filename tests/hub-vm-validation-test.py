#!/usr/bin/env python3
"""Contract tests for VM report validation; no host changes."""
import copy
import runpy
from pathlib import Path

ns = runpy.run_path(str(Path(__file__).resolve().parents[1] / "tools/hub-vm-validation.py"))
summarize = ns["telemetry_summary"]
idle = {
    "seconds": 60.1, "cpu_sample_seconds": 60, "memory_sample_count": 2,
    "raw_samples": [[0, 0, 0, 8000, 8100, 7900], [60000000000, 25, 5, 8000, 8100, 7900]],
    "cpu_main_plus_waited_percent_one_core": 0.5,
    "rss_kib": ns["metric_summary"]([8000, 8000]),
    "rollup_rss_kib": ns["metric_summary"]([8100, 8100]),
    "pss_kib": ns["metric_summary"]([7900, 7900]),
    "rollup_rss_missing_samples": 0, "pss_missing_samples": 0, "rss_delta_kib": 0,
}
mode = {"idle": idle, "samples": [{"startup_ms": 20, "navigation_ms": [16, 17]}],
        "startup_ms": ns["metric_summary"]([20]), "navigation_ms": ns["metric_summary"]([16, 17])}
report = {"schema": 2, "mode": "hub-telemetry-comparison", "binary_sha256": "a" * 64,
          "binary_bytes": 6000000, "clock_ticks_per_second": 100,
          "modes": {name: copy.deepcopy(mode) for name in ns["MODES"]}}
assert summarize(report, "a" * 64, 1, 60)["balanced"]["cpu_reference_met"]
for field, value in (("schema", 1), ("binary_sha256", "b" * 64), ("clock_ticks_per_second", 0)):
    bad = copy.deepcopy(report)
    bad[field] = value
    try:
        summarize(bad, "a" * 64, 1, 60)
    except ValueError:
        pass
    else:
        raise AssertionError(field)
bad = copy.deepcopy(report)
bad["modes"]["balanced"]["idle"]["raw_samples"][1][1] = 50
try:
    summarize(bad, "a" * 64, 1, 60)
except ValueError:
    pass
else:
    raise AssertionError("unverified CPU summary accepted")
for column in (3, 4, 5):
    bad = copy.deepcopy(report)
    bad["modes"]["balanced"]["idle"]["raw_samples"][1][column] = 7000
    try:
        summarize(bad, "a" * 64, 1, 60)
    except ValueError:
        pass
    else:
        raise AssertionError("unverified memory summary accepted")
print("OK: VM validation report contracts")

# Standalone package verification uses only the standard library, not Git.
import hashlib
import tempfile

with tempfile.TemporaryDirectory() as tmp:
    package = Path(tmp)
    for name in ns["PACKAGE_REQUIRED"]:
        path = package / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(b"fixture")
    (package / "SOURCE_COMMIT").write_text("a" * 40 + "\n")
    (package / "WORKFLOW_RUN").write_text("123\n")

    def manifest():
        return "".join(f"{hashlib.sha256((package / name).read_bytes()).hexdigest()}  ./{name}\n"
                       for name in sorted(ns["PACKAGE_REQUIRED"]))

    sums = package / "SHA256SUMS"
    good = manifest()
    sums.write_text(good)
    verify = ns["verify_package"]
    assert verify(package)["source_sha"] == "a" * 40
    for bad in (good + good.splitlines()[0] + "\n", good + "a" * 64 + "  ./../escape\n",
                "\n".join(good.splitlines()[1:]) + "\n"):
        sums.write_text(bad)
        try:
            verify(package)
        except ValueError:
            pass
        else:
            raise AssertionError("invalid manifest accepted")
    sums.write_text(good)
    extra = package / "unlisted"
    extra.write_text("not in manifest")
    try:
        verify(package)
    except ValueError:
        pass
    else:
        raise AssertionError("unlisted file accepted")
    extra.unlink()
    binary = package / "bin/crias-tui-next"
    binary.write_bytes(b"modified")
    try:
        verify(package)
    except ValueError:
        pass
    else:
        raise AssertionError("modified binary accepted")
    binary.unlink()
    binary.symlink_to(package / "SOURCE_COMMIT")
    try:
        verify(package)
    except ValueError:
        pass
    else:
        raise AssertionError("symlink accepted")
print("OK: standalone package manifest contracts")

# Legacy JSON must prove identity, count, and all latency aggregates.
legacy = {"schema": 1, "mode": "host", "hub_sha256": "a"*64,
          "samples": [{"startup_ms": 20, "navigation_ms": [16, 17],
                       "rss_at_first_prompt_kib": 8000, "cpu_seconds_whole_sample": 0.05}]}
for field, values in (("startup_ms", [20]), ("navigation_ms", [16, 17]),
                      ("rss_at_first_prompt_kib", [8000]), ("cpu_seconds_whole_sample", [0.05])):
    legacy[field] = ns["metric_summary"](values)
assert ns["legacy_report"](legacy, "a"*64, 1)["samples"] == 1
for field, value in (("schema", 2), ("hub_sha256", "b"*64), ("samples", []),
                     ("navigation_ms", {"count": 2, "median": 99})):
    bad = copy.deepcopy(legacy)
    bad[field] = value
    try:
        ns["legacy_report"](bad, "a"*64, 1)
    except ValueError:
        pass
    else:
        raise AssertionError("invalid legacy report accepted")
bad = copy.deepcopy(report)
short = bad["modes"]["balanced"]["idle"]
short["raw_samples"][1][0] = 1000000000
short["cpu_sample_seconds"] = 1
short["cpu_main_plus_waited_percent_one_core"] = 30
try:
    summarize(bad, "a"*64, 1, 60)
except ValueError:
    pass
else:
    raise AssertionError("short CPU interval accepted")
print("OK: legacy JSON and idle interval regression contracts")

# Cooperative cancellation of an isolated harness, including its detached
# disposable child. No host process is ever used as a target.
import os
import signal
import sys
import threading
import time
from types import SimpleNamespace

with tempfile.TemporaryDirectory() as tmp:
    out = Path(tmp)
    pidfile = out / "child.pid"
    harness = (
        "import subprocess,sys,time\n"
        "from pathlib import Path\n"
        "child=subprocess.Popen([sys.executable,'-c','import time; time.sleep(60)'],start_new_session=True)\n"
        "try:\n"
        " Path(sys.argv[1]).write_text(str(child.pid))\n"
        " time.sleep(60)\n"
        "finally:\n"
        " child.terminate(); child.wait(timeout=3)\n"
    )
    suite = ns["Suite"](out, SimpleNamespace(mode="quick"))
    def cancel():
        deadline = time.monotonic() + 5
        while not pidfile.exists() and time.monotonic() < deadline:
            time.sleep(0.01)
        os.kill(os.getpid(), signal.SIGINT)
    # Background shell jobs may inherit SIG_IGN. This fixture sends itself SIGINT.
    previous_handler = signal.signal(signal.SIGINT, signal.default_int_handler)
    worker = threading.Thread(target=cancel, daemon=True)
    worker.start()
    try:
        suite.step("cancel-fixture", [sys.executable, "-c", harness, pidfile], cwd=out, timeout=10)
    except KeyboardInterrupt:
        pass
    else:
        raise AssertionError("interrupted test was not cancelled")
    finally:
        signal.signal(signal.SIGINT, previous_handler)
    worker.join(timeout=1)
    assert pidfile.exists(), "fixture never started"
    child = int(pidfile.read_text())
    assert not Path(f"/proc/{child}").exists(), "detached fixture process survived"
    assert suite.report["steps"][-1]["status"] == "FAIL"
print("OK: cooperative cancellation cleans up detached fixture")
