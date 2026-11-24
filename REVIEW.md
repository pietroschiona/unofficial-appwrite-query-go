# Review

## Status

Self-review by the author. No independent reviewer has signed this repository.
What follows is what was checked, not an endorsement by a third party.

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
- Error and edge behaviour outside the corpus is not pinned.
- No fuzzing or property-based testing was run.

## Re-check

`./verify.sh` and `./verify.sh --oracle --upstream DIR` are the commands a
reviewer runs first. If either fails, the claim in `PROOF.md` does not hold.
