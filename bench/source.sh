#!/bin/sh
# Upstream PHP baseline for the bench. Requires Docker with the php:8.4-cli
# image; the repository is mounted read-only and nothing is written inside it.
set -eu
cd "$(dirname "$0")/.."
arg="${1:?input}"
[ $# -eq 0 ] || shift
case "$arg" in
  "$PWD"/*) arg="${arg#"$PWD"/}" ;;
esac
exec docker run --rm -v "$PWD:/work:ro" -w /work \
  'php:8.4-cli@sha256:6b13a8678b38ca38e4e3950be57b664ed8c8706131a0586111f68792aede4c58' \
  php bench/php/bench.php "$arg" "$@"
