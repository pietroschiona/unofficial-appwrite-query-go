# Evidence

Every number below has one command and one artifact. The hash is the SHA-256
of the artifact, truncated to 16 hex characters; if the artifact changes
without the manifest being updated, `scripts/build-evidence.py --check` fails.

Host: Linux 7.0.0-43-generic x86_64, Go 1.25.1

| Claim | Command | Last run | Artifact | SHA-256 |
|---|---|---|---|---|
| about 1.4x | `./bench/run.sh` | 2026-11-24 | `bench/evidence/results.json` | `dfd3aac50cde2f01` |
| 97/97 corpus cases identical | `./verify.sh` | 2026-11-24 | `testdata/SHA256SUMS` | `acaf124bd72f09d0` |

Reproduce from a clean clone; no cache, no absolute path.

