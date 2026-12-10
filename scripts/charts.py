#!/usr/bin/env python3
"""Render benchmark charts from bench/evidence/results.json (stdlib only)."""

from __future__ import annotations

import json
import math
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SOURCE = ROOT / "bench" / "evidence" / "results.json"
IMG = ROOT / "docs" / "img"

W = 720
LABEL_X = 24
LABEL_W = 168
PLOT_X = LABEL_X + LABEL_W
PLOT_W = 456
FONT = "-apple-system, &quot;Segoe UI&quot;, Roboto, Helvetica, Arial, sans-serif"
PRIMARY = "#191919"
SECONDARY = "#666666"
GRID = "#e8e8e8"
BLUE = "#257de0"
ORANGE = "#f47230"
REF = "#6b7280"


def fail(message: str, code: int = 2) -> None:
    print(f"charts: FAIL {message}", file=sys.stderr)
    raise SystemExit(code)


def number(value: object, name: str) -> float:
    if isinstance(value, bool) or not isinstance(value, (int, float)) or not math.isfinite(value):
        fail(f"evidence: invalid {name}")
    return float(value)


def load() -> dict:
    try:
        data = json.loads(SOURCE.read_text(encoding="utf-8"))
    except (OSError, ValueError) as exc:
        fail(f"evidence: cannot read bench/evidence/results.json: {exc}")
    if not isinstance(data, dict):
        fail("evidence: root is not an object")
    if data.get("ok") is not True:
        fail("evidence: ok is not true")
    rows = data.get("results")
    if not isinstance(rows, list) or not rows:
        fail("evidence: results is empty")
    runs = number(data.get("runs"), "runs")
    if runs <= 0 or not runs.is_integer():
        fail("evidence: invalid runs")
    floor = number(data.get("minimum_speedup"), "minimum_speedup")
    if floor <= 0:
        fail("evidence: minimum_speedup <= 0")
    warmup = data.get("warmup")
    if isinstance(warmup, bool) or not isinstance(warmup, int) or warmup < 0:
        fail("evidence: invalid warmup")
    metric = data.get("metric")
    if metric not in ("wall", "loop_ns"):
        fail("evidence: unsupported metric")
    clean = []
    for i, row in enumerate(rows):
        if not isinstance(row, dict):
            fail(f"evidence: results[{i}] is not an object")
        case = row.get("case")
        if not isinstance(case, str) or not case:
            fail(f"evidence: results[{i}].case missing")
        speedup = number(row.get("speedup"), f"results[{i}].speedup")
        source = number(row.get("source_median_s"), f"results[{i}].source_median_s")
        target = number(row.get("target_median_s"), f"results[{i}].target_median_s")
        if speedup <= 0 or source <= 0 or target <= 0:
            fail(f"evidence: results[{i}] has a non-positive value")
        clean.append({"case": case, "speedup": speedup, "source": source, "target": target})
    return {"rows": clean, "runs": int(runs), "floor": floor, "warmup": warmup, "metric": metric}


def esc(text: str) -> str:
    return text.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;").replace('"', "&quot;")


def m1(value: float) -> str:
    return f"{value:.1f}"


def truncate(text: str, size: int, width: float) -> str:
    limit = max(1, int(width / (0.6 * size)))
    return text if len(text) <= limit else text[: limit - 1] + "…"


def nice_ceil(value: float) -> float:
    if value <= 0:
        return 1.0
    exponent = math.floor(math.log10(value))
    for mult in (1, 2, 2.5, 5, 10):
        candidate = mult * 10**exponent
        if candidate >= value:
            return candidate
    return 10 * 10**exponent


def nice_step(scale: float) -> float:
    exponent = math.floor(math.log10(scale))
    candidates = []
    for offset in (-2, -1, 0):
        for mult in (1, 2, 5):
            candidate = mult * 10 ** (exponent + offset)
            if 0 < candidate <= scale and scale / candidate >= 2:
                candidates.append(candidate)
    return max(candidates) if candidates else scale / 2


def tick_label(value: float) -> str:
    return str(int(value)) if abs(value - round(value)) < 1e-9 else m1(value)


def bar(x: float, y: float, width: float, height: float, color: str, radius: float = 4) -> str:
    if width <= 0:
        return ""
    r = min(radius, width, height / 2)
    return (
        f'<path d="M{m1(x)} {m1(y)} H{m1(x + width - r)} '
        f'a{m1(r)} {m1(r)} 0 0 1 {m1(r)} {m1(r)} '
        f'v{m1(height - 2 * r)} a{m1(r)} {m1(r)} 0 0 1 -{m1(r)} {m1(r)} '
        f'H{m1(x)} Z" fill="{color}"/>'
    )


def value_label(text: str, tip: float, center: float, color: str, width: float, size: int) -> str:
    text_width = len(text) * 0.6 * size
    if tip + 6 + text_width <= PLOT_X + PLOT_W:
        return (
            f'<text x="{m1(tip + 6)}" y="{m1(center + 4)}" '
            f'font-size="{size}" fill="{PRIMARY}">{esc(text)}</text>'
        )
    if color == BLUE and width - 8 >= text_width:
        return (
            f'<text x="{m1(tip - 6)}" y="{m1(center + 4)}" text-anchor="end" '
            f'font-size="{size}" fill="#ffffff">{esc(text)}</text>'
        )
    x = max(LABEL_X, min(tip + 6, PLOT_X + PLOT_W - text_width))
    return f'<text x="{m1(x)}" y="{m1(center + 4)}" font-size="{size}" fill="{PRIMARY}">{esc(text)}</text>'


def grid(scale: float, step: float, top: float, bottom: float) -> list[str]:
    lines = []
    count = int(round(scale / step))
    for i in range(count + 1):
        value = i * step
        x = PLOT_X + value / scale * PLOT_W
        lines.append(
            f'<line x1="{m1(x)}" y1="{m1(top)}" x2="{m1(x)}" y2="{m1(bottom)}" '
            f'stroke="{GRID}" stroke-width="1"/>'
        )
        lines.append(
            f'<text x="{m1(x)}" y="{m1(top - 8)}" font-size="11" fill="{SECONDARY}" '
            f'text-anchor="middle">{esc(tick_label(value))}</text>'
        )
    return lines


def render_speedup(data: dict) -> str:
    rows = data["rows"]
    header, row, footer = 118, 56, 40
    height = header + row * len(rows) + footer
    top, bottom = 100, header + row * len(rows)
    scale = max(math.ceil(max(r["speedup"] for r in rows) * 1.15), data["floor"] * 1.25)
    step = nice_step(scale)
    method = (
        "wall clock per process run, startup included"
        if data["metric"] == "wall"
        else "in-process loop, nanoseconds per iteration"
    )
    subtitle = f"{method} · median of {data['runs']} runs"
    detail = "; ".join(f"{r['case']} {m1(r['speedup'])}×" for r in rows)
    desc = (
        f"Speedup per case: {detail}. Acceptance floor {m1(data['floor'])}×, "
        f"{data['metric']} metric, median of {data['runs']} runs."
    )
    out = [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{height}" '
        f'viewBox="0 0 {W} {height}" role="img" aria-labelledby="t d">',
        '  <title id="t">Measured speedup over upstream</title>',
        f'  <desc id="d">{esc(desc)}</desc>',
        f'  <rect width="{W}" height="{height}" fill="#ffffff"/>',
        f'  <g font-family="{FONT}">',
        f'  <text x="{LABEL_X}" y="34" font-size="18" font-weight="700" fill="{PRIMARY}">'
        'Measured speedup over upstream</text>',
        f'  <text x="{LABEL_X}" y="56" font-size="12" fill="{SECONDARY}">{esc(subtitle)}</text>',
    ]
    out.extend("  " + line for line in grid(scale, step, top, bottom))
    for i, item in enumerate(rows):
        center = header + row * i + row / 2
        label = truncate(item["case"], 12, LABEL_W - 8)
        out.append(
            f'  <text x="{LABEL_X}" y="{m1(center + 4)}" font-size="12" '
            f'fill="{PRIMARY}">{esc(label)}</text>'
        )
        width = item["speedup"] / scale * PLOT_W
        tip = PLOT_X + width
        out.append("  " + bar(PLOT_X, center - 10, width, 20, BLUE))
        out.append("  " + value_label(f"{m1(item['speedup'])}×", tip, center, BLUE, width, 12))
    floor_x = PLOT_X + data["floor"] / scale * PLOT_W
    floor_text = f"acceptance floor {m1(data['floor'])}×"
    floor_width = len(floor_text) * 0.6 * 10.5
    out.append(
        f'  <line x1="{m1(floor_x)}" y1="{m1(top)}" x2="{m1(floor_x)}" y2="{m1(bottom)}" '
        f'stroke="{REF}" stroke-width="1"/>'
    )
    if floor_x + 5 + floor_width <= PLOT_X + PLOT_W:
        out.append(
            f'  <text x="{m1(floor_x + 5)}" y="{m1(top + 13)}" font-size="10.5" '
            f'fill="{SECONDARY}">{esc(floor_text)}</text>'
        )
    else:
        out.append(
            f'  <text x="{m1(floor_x - 5)}" y="{m1(top + 13)}" text-anchor="end" '
            f'font-size="10.5" fill="{SECONDARY}">{esc(floor_text)}</text>'
        )
    out.append(
        f'  <text x="{LABEL_X}" y="{m1(bottom + 22)}" font-size="10.5" fill="{SECONDARY}">'
        f'Median of {data["runs"]} runs after {data["warmup"]} warmup runs · '
        'source: bench/evidence/results.json</text>'
    )
    out.append("  </g>")
    out.append("</svg>")
    return "\n".join(out) + "\n"


def render_latency(data: dict) -> str:
    rows = data["rows"]
    header, row, footer = 134, 56, 40
    height = header + row * len(rows) + footer
    top, bottom = 116, header + row * len(rows)
    max_ms = max(max(r["source"], r["target"]) * 1000 for r in rows)
    scale = nice_ceil(max_ms * 1.15)
    step = nice_step(scale)
    subtitle = f"median of {data['runs']} runs after {data['warmup']} warmup; lower is better"
    detail = "; ".join(
        f"{r['case']}: upstream {m1(r['source'] * 1000)} ms, Go port {m1(r['target'] * 1000)} ms"
        for r in rows
    )
    desc = f"Latency per case: {detail}. Median of {data['runs']} runs; lower is better."
    out = [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{height}" '
        f'viewBox="0 0 {W} {height}" role="img" aria-labelledby="t d">',
        '  <title id="t">Latency per case: upstream vs Go port</title>',
        f'  <desc id="d">{esc(desc)}</desc>',
        f'  <rect width="{W}" height="{height}" fill="#ffffff"/>',
        f'  <g font-family="{FONT}">',
        f'  <text x="{LABEL_X}" y="34" font-size="18" font-weight="700" fill="{PRIMARY}">'
        'Latency per case: upstream vs Go port</text>',
        f'  <text x="{LABEL_X}" y="56" font-size="12" fill="{SECONDARY}">{esc(subtitle)}</text>',
        f'  <rect x="{LABEL_X}" y="80" width="10" height="10" fill="{ORANGE}"/>',
        f'  <text x="{LABEL_X + 16}" y="89" font-size="11" fill="{PRIMARY}">upstream</text>',
        '  <rect x="140" y="80" width="10" height="10" fill="' + BLUE + '"/>',
        f'  <text x="156" y="89" font-size="11" fill="{PRIMARY}">Go port</text>',
    ]
    out.extend("  " + line for line in grid(scale, step, top, bottom))
    for i, item in enumerate(rows):
        start = header + row * i
        label = truncate(item["case"], 11, LABEL_W - 8)
        out.append(
            f'  <text x="{LABEL_X}" y="{m1(start + 32)}" font-size="11" '
            f'fill="{PRIMARY}">{esc(label)}</text>'
        )
        for key, color, offset in (("source", ORANGE, 8), ("target", BLUE, 22)):
            value = item[key] * 1000
            width = value / scale * PLOT_W
            tip = PLOT_X + width
            center = start + offset + 6
            out.append("  " + bar(PLOT_X, start + offset, width, 12, color, radius=3))
            out.append("  " + value_label(f"{m1(value)}ms", tip, center, color, width, 11))
    out.append(
        f'  <text x="{LABEL_X}" y="{m1(bottom + 22)}" font-size="10.5" fill="{SECONDARY}">'
        f'Median of {data["runs"]} runs after {data["warmup"]} warmup runs · values in ms · '
        'source: bench/evidence/results.json</text>'
    )
    out.append("  </g>")
    out.append("</svg>")
    return "\n".join(out) + "\n"


def render(data: dict) -> dict[str, str]:
    return {"latency.svg": render_latency(data), "speedup.svg": render_speedup(data)}


def check(charts: dict[str, str]) -> None:
    with tempfile.TemporaryDirectory() as directory:
        for name, svg in charts.items():
            generated = Path(directory) / name
            with generated.open("w", encoding="utf-8", newline="\n") as handle:
                handle.write(svg)
            target = IMG / name
            relative = f"docs/img/{name}"
            if not target.is_file() or generated.read_bytes() != target.read_bytes():
                print(
                    f"charts: FAIL {relative} (run: python3 scripts/charts.py)",
                    file=sys.stderr,
                )
                raise SystemExit(3)
    print("charts: ok")


def main() -> None:
    args = sys.argv[1:]
    if args not in ([], ["--check"]):
        fail("usage: python3 scripts/charts.py [--check]")
    charts = render(load())
    if args == ["--check"]:
        check(charts)
        return
    IMG.mkdir(parents=True, exist_ok=True)
    for name, svg in charts.items():
        with (IMG / name).open("w", encoding="utf-8", newline="\n") as handle:
            handle.write(svg)
        print(f"charts: wrote docs/img/{name}")


if __name__ == "__main__":
    main()
