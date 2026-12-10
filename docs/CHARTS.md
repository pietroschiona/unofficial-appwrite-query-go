# Charts

The two images in `docs/img/` are generated, not drawn by hand.

## Input and output

- Input: `bench/evidence/results.json` (the recorded measurement) and
  `bench/PUBLIC.json` (the published claim, cross-checked against the evidence
  on metric, runs and median; checked, not plotted).
- Output: `docs/img/latency.svg` (upstream vs Go port medians, in ms) and
  `docs/img/speedup.svg` (measured speedup and acceptance floor).

`scripts/charts.py` reads the evidence file relative to its own location, so it
works from any directory. It rejects missing or non-positive values with exit
2: there is no fallback and no guessed number.

## No hand-written numbers

No number in an SVG is typed by a person. Bar lengths, tick positions, formatted
values, titles and descriptions all come from `bench/evidence/results.json`.
Case order follows the `results` array. Values use one decimal, there are no
timestamps, no environment variables and no absolute paths in the output, so
the same evidence always produces byte-identical files.

## Regenerate and check

```sh
python3 scripts/charts.py          # writes docs/img/latency.svg, docs/img/speedup.svg
python3 scripts/charts.py --check  # charts: ok, or exit 3 on drift
make charts                        # same as the first command
make charts-check                  # same as the second command
```

`--check` renders into a temporary directory and compares bytes with the
committed files. A mismatch prints
`charts: FAIL docs/img/<name>.svg (run: python3 scripts/charts.py)` and exits 3.

## After a new measurement

Run `./bench/run.sh`, promote the new evidence into `bench/evidence/results.json`
and `bench/PUBLIC.json` if the claim changes, then `make charts`, review the two
SVGs and commit them together with the evidence. CI runs `charts-check`: a
committed image that does not match the evidence fails the build.

## Why the surface is fixed and light

There is no dark-mode query in the SVGs. GitHub renders images in a context
that does not reliably follow the viewer's theme, so a fixed light card with
high contrast is the robust choice.

## What the charts do not prove

They show one machine, one recorded run and its median — not a promise of
speedup, not a cross-platform benchmark, and not the upstream project's
position. The published claim stays in `README.md` and `bench/PUBLIC.json`;
the charts display measurements, not promises.

## Unit tests

`make charts-test` runs `tests/test_charts.py`: fractional tick labels, the
fail-closed axis, and byte-identical output across two builds. CI runs it.
