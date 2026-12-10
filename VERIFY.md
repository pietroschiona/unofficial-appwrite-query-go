# Verify this port in 30 minutes

You need: Go 1.25 or newer, and Docker. The reference image is pinned, so the
PHP side does not drift.

1. Get the repository and enter it:
   `git clone https://github.com/pietroschiona/unofficial-appwrite-query-go`.
2. Build the port and pull the reference image once: `./verify.sh --setup`.
   `go` is not on the PATH of a stock machine; put it there with
   `export PATH="$HOME/.local/go/bin:$PATH"`.
3. Run the check: `./verify.sh`.
   Expected: `OK unofficial-appwrite-query-go: 97/97`, then `elapsed_s:`.
4. Check that the committed charts match the evidence:
   `python3 scripts/charts.py --check`. Expected: `charts: ok`.
5. Check the corpus checksums: `sha256sum -c testdata/SHA256SUMS`.
   Expected: every line ends with `OK`.
6. Reproduce the recorded bytes from upstream (claim 4 in `PROOF.md`):
   `./verify.sh --oracle --upstream DIR`, where `DIR` is a checkout of
   https://github.com/appwrite/sdk-for-php at the commit in `UPSTREAM.md`.
   Expected: `OK unofficial-appwrite-query-go: 97/97 (oracle)`.
   The oracle bind-mounts `DIR`, so it must sit on a path Docker shares:
   Docker Desktop shares your home directory but not `/tmp`, and a checkout
   under `/tmp` stops with "mounts denied".
7. Read `EVIDENCE.md`: every published number has its command and the hash of the artifact it came from.

## What the check proves

The port and the pinned PHP reference produce the same JSON bytes on 97
documented inputs. The speed gain here is small and the repository says so: the
claim is in `bench/PUBLIC.json`, with the run data in
`bench/evidence/results.json`.

## If it fails

The check is fail-closed: a missing tool, a missing image or one wrong byte
stops it with a non-zero exit. Nothing falls back silently.
