#!/usr/bin/env bash
# Serialized local benchmark: upstream PHP Appwrite\Query vs the Go port.
# Both sides report an in-process loop time (loop_ns), so neither interpreter
# nor container startup is counted. The claim is valid only for this machine.
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="${HOME}/.local/go/bin:${PATH}"
make -s build
python3 - <<'PY'
import json, platform, statistics, subprocess
from pathlib import Path

REPEAT = 200
RUNS = 20
WARMUP = 2
CASES = ["testdata/corpus"]
SOURCE = ["sh", "./bench/source.sh", "{case}", str(REPEAT)]
TARGET = ["./port/bin/bench", "{case}", str(REPEAT)]

def measure(cmd):
    proc = subprocess.run(cmd, capture_output=True, text=True, timeout=300)
    if proc.returncode != 0:
        raise SystemExit(f"failed: {cmd}\n{proc.stderr}")
    for line in reversed(proc.stdout.splitlines()):
        line = line.strip()
        if line.startswith("{"):
            value = json.loads(line).get("loop_ns")
            if isinstance(value, (int, float)) and value > 0:
                return value / 1e9
    raise SystemExit(f"no loop_ns in output: {cmd}")

results = []
for case in CASES:
    source = [c.replace("{case}", case) for c in SOURCE]
    target = [c.replace("{case}", case) for c in TARGET]
    for _ in range(WARMUP):
        measure(source); measure(target)
    src, tgt = [], []
    for i in range(RUNS):
        if i % 2 == 0:
            src.append(measure(source)); tgt.append(measure(target))
        else:
            tgt.append(measure(target)); src.append(measure(source))
    s_med, t_med = statistics.median(src), statistics.median(tgt)
    results.append({
        "case": case,
        "metric": "loop_ns",
        "requests": 97,
        "repeat": REPEAT,
        "source_median_s": s_med,
        "target_median_s": t_med,
        "speedup": s_med / t_med if t_med else float("inf"),
    })

overall = statistics.median(r["speedup"] for r in results)
payload = {
    "runs": RUNS,
    "warmup": WARMUP,
    "metric": "loop_ns",
    "overall_speedup": overall,
    "machine": {"platform": platform.platform(), "python": platform.python_version()},
    "results": results,
}
Path("bench/results.json").write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
print(json.dumps(payload, indent=2))
PY
