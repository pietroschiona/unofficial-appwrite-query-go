# unofficial-appwrite-query-go

![license](https://img.shields.io/badge/license-BSD--3--Clause-blue.svg)
![Go](https://img.shields.io/badge/Go-1.25-blue.svg)
![verified](https://img.shields.io/badge/verified-97%2F97-brightgreen.svg)
[![CI](https://github.com/pietroschiona/unofficial-appwrite-query-go/actions/workflows/ci.yml/badge.svg)](https://github.com/pietroschiona/unofficial-appwrite-query-go/actions/workflows/ci.yml)

An independent Go port of the query builder in
[Appwrite's PHP SDK](https://github.com/appwrite/sdk-for-php), upstream
`appwrite/sdk-for-php` @ `2c62260`, BSD-3-Clause.

This repository is BSD-3-Clause; see [LICENSE](LICENSE) and [NOTICE](NOTICE).

## Not affiliated

This is an unofficial project. It is not affiliated with, endorsed by, or
sponsored by Appwrite. Appwrite is a trademark of its owner; see
[TRADEMARKS.md](TRADEMARKS.md). The ported file keeps its upstream copyright.

## Proof at a glance

| Corpus cases | Median | Floor | Claim | Date | Host |
| --- | --- | --- | --- | --- | --- |
| 97/97 | 1.40× (20 runs) | 1.2× | about 1.4x | 2026-11-24 | Linux 7.0.0-43-generic x86_64, Go 1.25.1 |

Corpus cases: `./verify.sh`. Median, claim, date and host: `bench/PUBLIC.json`.
Floor: `bench/evidence/results.json`.

## How verification works

```mermaid
flowchart LR
  A[input case] --> B[Go port]
  A --> C[upstream at pinned commit]
  B --> D[port output]
  C --> E[expected output]
  D --> F{byte compare}
  E --> F
  F -->|equal| G[PASS]
  F -->|different| H[FAIL]
```

Both sides receive the same input. The expected bytes were recorded by running
the upstream PHP code through the pinned image, and their hashes are in
`testdata/SHA256SUMS`, so a reader can re-derive them from the upstream
checkout. The comparison is byte for byte; the exit code is compared too when a
case records one in `testdata/expected/<case>.code` (no case here does: all 97
are valid requests and exit 0).

## Verify in five minutes

Go 1.25 or newer. The first command builds the port and records the toolchain
state in a cache under your home directory; it pulls the pinned PHP image when
Docker is available, and oracle mode requires Docker. It needs network access;
the other commands do not.

```sh
export PATH="$HOME/.local/go/bin:$PATH"
./verify.sh --setup
./verify.sh
# OK unofficial-appwrite-query-go: 97/97
```

With Docker available, reproduce the expected bytes from the upstream source:

```sh
git clone https://github.com/appwrite/sdk-for-php upstream-checkout
git -C upstream-checkout checkout 2c6226025a58c3d29c50a0def50a872abd693298
./verify.sh --oracle --upstream upstream-checkout
# OK unofficial-appwrite-query-go: 97/97 (oracle)
```

The oracle bind-mounts `upstream-checkout`, so keep it on a path Docker shares:
Docker Desktop shares your home directory but not `/tmp`.

Neither command changes a tracked file. `--setup` builds `port/bin/query` and
`port/bin/bench` (gitignored) and writes the toolchain state to
`${XDG_CACHE_HOME:-$HOME/.cache}/unofficial-appwrite-query-go`. The no-flag run
compiles and runs the Go tests, so it needs a Go toolchain too.
`testdata/SHA256SUMS` records every input, expected output and vendored file.

## Use it

```go
import "github.com/pietroschiona/unofficial-appwrite-query-go/port/query"
```

```go
req := query.Request{
    Method: "equal",
    Args:   []json.RawMessage{json.RawMessage(`"name"`), json.RawMessage(`"ann"`)},
}
line, err := query.Handle(req) // {"method":"equal","attribute":"name","values":["ann"]}
```

Build the CLI, which reads one JSON request per line and writes one canonical
JSON result per line:

```sh
cd port && go build -trimpath -o bin/query ./cmd/query
printf '%s\n' '{"m":"equal","args":["name","ann"]}' | ./bin/query
```

Errors exit 2 and write to stderr; there is no silent fallback.

## Performance

The benchmark compares the upstream PHP builder with this port on the same
machine, using an in-process loop metric (`loop_ns`) that excludes process and
container startup. The recorded run is a 20-run median taken on 2026-11-24;
treat the claim as **about 1.4×**, not a precise constant. The method and
per-case numbers are in [bench/REPORT.md](bench/REPORT.md);
`bench/evidence/results.json` holds that run's medians and p95, and a fresh
`./bench/run.sh` writes the per-run samples to `bench/results.json`. The margin
is modest because building a small expression is cheap on both sides.

![Measured speedup over upstream](docs/img/speedup.svg)
*Speedup per case against the acceptance floor; source: `bench/evidence/results.json`. One machine, one run — not a promise.*

![Latency per case](docs/img/latency.svg)
*Upstream and Go port medians in milliseconds; source: `bench/evidence/results.json`. One machine, one run — not a promise.*

## Limits

- Scope is `Appwrite\Query` and its public methods; the rest of the SDK is out
  of scope.
- The corpus is a behaviour sample, not the upstream test suite.
- The host PHP and Go runtimes differ; only the builder work is compared.
- The margin is modest (about 1.4×); see Performance.
- This is a demonstration, not a drop-in replacement for the whole SDK.

## Docs map

- [PROOF.md](PROOF.md) — every claim and the command that checks it.
- [UPSTREAM.md](UPSTREAM.md) — commit, files, what was ported and what was not.
- [REVIEW.md](REVIEW.md) — what was checked, by the author, and known limits.
- [bench/REPORT.md](bench/REPORT.md) — method, per-case numbers, caveats.
- [scripts/charts.py](scripts/charts.py) — regenerates the two SVGs from the evidence.
- [docs/CHARTS.md](docs/CHARTS.md) — chart inputs, drift check, what they do not prove.
- [HISTORY.md](HISTORY.md) — dated record of verification runs.
- [LICENSE](LICENSE), [NOTICE](NOTICE), [TRADEMARKS.md](TRADEMARKS.md).
