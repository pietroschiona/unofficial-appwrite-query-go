# unofficial-appwrite-query-go

An **unofficial, independent Go port** of the query builder shipped in
[Appwrite's PHP SDK](https://github.com/appwrite/sdk-for-php). Not affiliated
with or endorsed by Appwrite.

- Upstream: `appwrite/sdk-for-php`, commit
  `2c6226025a58c3d29c50a0def50a872abd693298`, file `src/Appwrite/Query.php`,
  BSD-3-Clause.
- This repository: BSD-3-Clause, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
- Scope: every public method of `Appwrite\Query` — comparison, search, array,
  pagination, geospatial, vector, aggregation, join and `page()`.
- Method: a frozen corpus of 97 upstream-derived cases; expected bytes come
  from the upstream PHP code, not from this port.

## Why it exists

The showcase demonstrates a repeatable port method: a narrow, deterministic
stdio seam, a corpus frozen before the port, and byte-for-byte comparison
against the upstream implementation. It is a demonstration, not a drop-in
replacement for the whole SDK.

## Build and test

Go 1.25 or newer, no third-party dependencies.

```bash
export PATH="$HOME/.local/go/bin:$PATH"
cd port
go build -trimpath -o bin/query ./cmd/query
go test ./...
```

The corpus test runs all 97 frozen cases:

```bash
cd port && go test -run TestFrozenCorpus -v
```

## Command

The seam is JSONL: one request per line, one canonical JSON result per line.

```bash
printf '%s\n' '{"m":"equal","args":["name","ann"]}' | ./port/bin/query
# {"method":"equal","attribute":"name","values":["ann"]}

./port/bin/query testdata/corpus/044-or.json
```

Errors exit 2 and write to stderr; there is no silent fallback.

## Oracle

`bench/php/oracle.php` regenerates the expected bytes from the vendored
upstream class. It is documented for provenance, not used by the tests:

```bash
docker run --rm -v "$PWD:/work:ro" -w /work php:8.4-cli \
  php bench/php/oracle.php testdata/corpus/044-or.json
```

## Benchmark

`bench/` compares the upstream PHP class with this port. Both are timed with
an in-process loop (`loop_ns`), so process startup and container startup are
excluded; the comparison is builder throughput, not CLI latency. The claim is
local to this machine and this run.

```bash
make bench
```

## License and provenance

This is a derivative work of Appwrite's SDK. Appwrite's SDK is BSD-3-Clause;
the port keeps the same license and preserves the upstream copyright notice
in [NOTICE](NOTICE). Upstream commit, file hash and method are recorded in
[UPSTREAM.md](UPSTREAM.md). The name "Appwrite" belongs to its owner; see
[TRADEMARKS.md](TRADEMARKS.md).

## Status

Private preview. No release, no package publication, no network access at
runtime. The port is deterministic and writes only to stdout/stderr.
