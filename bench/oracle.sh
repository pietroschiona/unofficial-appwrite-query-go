#!/bin/sh
# Oracle for one corpus case: runs the vendored upstream Appwrite\Query in the
# pinned PHP image and prints one canonical JSON line per request.
# It never builds or pulls: run ./verify.sh --setup first.
set -eu
cd "$(dirname "$0")/.."
IMG='php:8.4-cli@sha256:6b13a8678b38ca38e4e3950be57b664ed8c8706131a0586111f68792aede4c58'
arg="${1:?input}"
shift
case "$arg" in
  "$PWD"/*) arg="${arg#"$PWD"/}" ;;
esac
if ! docker image inspect "$IMG" >/dev/null 2>&1; then
  echo "oracle: missing pinned image $IMG; run ./verify.sh --setup" >&2
  exit 2
fi
exec docker run --pull=never --rm -v "$PWD:/work:ro" -w /work "$IMG" \
  php bench/php/oracle.php "$arg" "$@"
