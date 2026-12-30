"""Shared observational benchmark contracts. Standard library only."""
import math
import statistics
import re

ESCAPES = re.compile(rb"\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b\[[0-?]*[ -/]*[@-~]")


def metric_summary(values):
    values = sorted(values)
    if not values:
        return None
    if any(type(v) not in (int, float) or not math.isfinite(v) or v < 0 for v in values):
        raise ValueError("invalid benchmark value")
    return {"count": len(values), "median": statistics.median(values),
            "p95_nearest_rank": values[math.ceil(len(values) * 0.95) - 1], "max": values[-1]}


class OutputGuard:
    """Latch forbidden output across reads, including split markers."""
    def __init__(self, gum=False):
        self.tail = b""
        self.gum = gum

    def inspect(self, chunk):
        plain = ESCAPES.sub(b"", self.tail + chunk)
        if b"BENCHMARK: forbidden" in plain or (self.gum and b"forbidden" in plain):
            raise RuntimeError("unexpected administrative operation")
        if self.gum and b"modo numerado" in plain:
            raise RuntimeError("Gum route fell back to numeric menu")
        self.tail = plain[-256:]


def legacy_report(data, expected_hash, count, *, gum=False, idle=0):
    if (data.get("schema") != 1 or data.get("mode") != "host"
            or data.get("hub_sha256") != expected_hash
            or len(data["samples"]) != count):
        raise ValueError("legacy report identity or sample count mismatch")
    samples = data["samples"]
    if any(len(row["navigation_ms"]) != 2 for row in samples):
        raise ValueError("legacy navigation count mismatch")
    fields = {"startup_ms": [row["startup_ms"] for row in samples],
              "navigation_ms": [n for row in samples for n in row["navigation_ms"]]}
    if gum:
        if (not isinstance(data["gum_version"], str) or not data["gum_version"].strip()
                or not re.fullmatch(r"[0-9a-f]{64}", data["gum_sha256"])
                or data.get("no_color") is not True):
            raise ValueError("invalid Gum identity or terminal options")
        fields["session_rss_sum_kib"] = [row["session_rss_sum_kib"] for row in samples]
        for index, row in enumerate(samples):
            if index == 0 and idle:
                window = row["idle"]
                seconds = window["seconds"]
                if (not math.isfinite(seconds) or seconds < idle
                        or type(window["stable_membership"]) is not bool
                        or type(window["bytes"]) is not int or window["bytes"] < 0):
                    raise ValueError("invalid Gum idle window")
                cpu = window["cpu_percent_one_core"]
                if cpu is not None and (not window["stable_membership"]
                                        or not math.isfinite(cpu) or cpu < 0):
                    raise ValueError("invalid Gum idle CPU")
            elif row["idle"] is not None:
                raise ValueError("unexpected idle window")
    else:
        fields["rss_at_first_prompt_kib"] = [row["rss_at_first_prompt_kib"] for row in samples
                                           if row["rss_at_first_prompt_kib"] is not None]
        fields["cpu_seconds_whole_sample"] = [row["cpu_seconds_whole_sample"] for row in samples]
    for field, values in fields.items():
        if metric_summary(values) != data[field]:
            raise ValueError("legacy summary mismatch: " + field)
    return {"samples": count, "hub_sha256": expected_hash,
            "gum_sha256": data["gum_sha256"] if gum else None}
