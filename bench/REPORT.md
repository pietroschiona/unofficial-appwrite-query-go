# Benchmark report

Command: `make bench` (or the factory gate `s3-appwrite`).
Evidence: [`evidence/results.json`](evidence/results.json).

## What is measured

Both implementations build every query in the 97-case corpus 200 times. Each
side reports its own in-process loop time (`loop_ns`, measured with
`hrtime()` in PHP and `time.Since` in Go). Process and container startup are
excluded on purpose: the question is builder throughput, not CLI latency.

| Side | Implementation | Path |
|---|---|---|
| source | upstream `Appwrite\Query` (PHP 8.4) | `bench/php/bench.php` + `bench/php/upstream/Query.php` |
| target | this Go port | `port/cmd/bench` + `port/query` |

## Result

| Metric | Value |
|---|---|
| Requests per run | 97 × 200 = 19,400 |
| PHP median loop | 0.0354 s |
| Go median loop | 0.0250 s |
| Speedup (median of 9 runs, 2 warm-up) | **1.42×** |
| Gate threshold | 1.20× |

Machine: Linux 7.0.0-43-generic x86_64, PHP 8.4.28 in `php:8.4-cli`,
Go 1.25.1. Numbers are local to this machine and this run.

This is the thinnest margin in the set. Earlier 5-run measurements on the same
machine swung between 1.21× and 1.45×; the gate now takes 9 interleaved runs
with 2 warm-up runs per side, which narrowed repeated measurements to
1.35×–1.42×. Treat the claim as "about 1.4×", not a precise constant.

## Caveats

- The corpus is small and dominated by scalar comparisons; aggregation, joins
  and nested queries are exercised but are a minority of the loop.
- The PHP baseline returns its JSON string already encoded (`__toString`); the
  Go target returns the canonical bytes. Both include their JSON encoding in
  the measured loop.
- The PHP side requires Docker. Without the `php:8.4-cli` image the source
  command fails; it does not fall back silently.
- A 1.4× number is not a headline. The showcase claim is byte-identical
  behaviour on a frozen corpus, plus an honest, reproducible measurement.
