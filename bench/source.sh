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
exec docker run --rm -v "$PWD:/work:ro" -w /work php:8.4-cli \
  php bench/php/bench.php "$arg" "$@"
