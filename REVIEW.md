# Review

## Automated review — 2026-11-24

Reviewer: **Codex CLI 0.172.0**, run as `codex exec --sandbox read-only`,
model `opencode-go/deepseek-v4.1-flash`. This is an **automated** reviewer, not
a human: no person has signed this repository, and nothing here should be read
as a human endorsement. The agent could read and run commands but not modify
the tree.

Command, for anyone re-running it: `scripts/independent-review.sh <repo> <out>`
in the private factory, or directly
`codex exec -s read-only -C . "<the review prompt>"`. Reproducing the *checks*
needs only `./verify.sh`.

Scope: the working tree at the commit named below — corpus and gate, the
canonicalizer's number and error handling, the benchmark evidence, the
documentation claims, and the CI configuration.

Limits: the agent could not run `./verify.sh` (Go was not on its `PATH` and the
sandbox blocked the build cache), could not reach the Docker daemon, and could
not clone the upstream commit. Its byte-identity finding rests on reading the
vendored `Query.php`, not on an executed oracle. The benchmark was not re-run.

### What the reviewer found, and what was done

1. `1e19` overflowed `int64` and came out as `-9223372036854775808`; `1e21`,
   `1e-7` and `-0.0` were formatted unlike PHP. **Fixed** in
   `port/query/query.go` (`phpFloat`), pinned by
   `TestCanonicalization/large-integral-float`, `small-float`,
   `negative-zero`.
2. Required arguments were dropped instead of rejected: `between` with one
   argument emitted `[,]`, `sum` with none invented `"*"`. This contradicted
   "there is no silent fallback" in `README.md`. **Fixed**: missing arguments
   are errors, pinned by `TestFailsClosed` (five cases). `equal(attr, null)`
   still emits no `values`, because that is what upstream does.
3. `EVIDENCE.md` promised `scripts/build-evidence.py --check`, which was never
   committed. **Fixed**: the file now says the hash is recomputed by hand.
4. `README.md` said `--setup` writes only to the cache, and pointed at "raw
   samples" that `bench/evidence/results.json` does not contain. **Fixed.**
5. Untracked files were presented as part of the repository. **Fixed by the
   commit that ships this file** (`LEGAL.md`, `bench/HOST.md`,
   `bench-smoke.yml` are now tracked).
6. The corpus expecteds and the oracle both come from the vendored upstream
   class, so `--oracle` is self-consistent rather than byte-identity proof
   against a fresh upstream checkout. **Open, and now stated here.**

## Checked

- Every public method of `Appwrite\Query` that the corpus reaches is exercised
  by at least one case, and every case is byte-compared.
- The oracle runs the vendored upstream class unchanged; the vendored file's
  SHA-256 matches the pinned commit (`bench/evidence/upstream-check.log`).
- The port uses only the Go standard library.
- Expected outputs are never produced by the Go code (`UPSTREAM.md`).
- The benchmark compares in-process loops on both sides and reports the
  variance in `bench/REPORT.md`.

## Known limits

- The corpus is a behaviour sample, not the upstream test suite.
- The benchmark number is local to one machine and one corpus.
- Error and edge behaviour outside the corpus is now fail-closed but not
  byte-compared against upstream (there are no recorded error outputs).
- No fuzzing or property-based testing was run.

## Re-check

`./verify.sh` and `./verify.sh --oracle --upstream DIR` are the commands a
reviewer runs first. If either fails, the claim in `PROOF.md` does not hold.
