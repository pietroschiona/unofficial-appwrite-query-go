#!/bin/sh
# Independent verification for unofficial-appwrite-query-go.
#
#   ./verify.sh --setup                  one-time build, harness and image setup
#   ./verify.sh                          unit tests + checksums + 97 corpus cases
#   ./verify.sh --oracle --upstream DIR  regenerate every case from the upstream
#                                        checkout at the pinned commit and compare
#
# Only --setup needs the network and a Go toolchain. Everything else works from
# the files in this repository.
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT"

REPO=unofficial-appwrite-query-go
BIN=port/bin/query
CASES_GLOB='testdata/corpus/*.json'
EXPECTED_CASES=97
IMG='php:8.4-cli@sha256:6b13a8678b38ca38e4e3950be57b664ed8c8706131a0586111f68792aede4c58'
CACHE="${XDG_CACHE_HOME:-$HOME/.cache}/$REPO"

die() { echo "FAIL: $*" >&2; exit 1; }

usage() {
  cat >&2 <<'EOF'
usage: ./verify.sh [--setup | --oracle --upstream DIR]
  (no flag)                    unit tests, checksums and corpus parity
  --setup                      build the port, record hashes, fetch the image
  --oracle --upstream DIR      run the cases through the upstream checkout
EOF
}

pin() {
  grep -oE '`[0-9a-f]{40}`' UPSTREAM.md | head -n 1 | tr -d '`'
}

source_hash() {
  git ls-files -- port go.mod | grep -E '\.go$|^go\.mod$' \
    | sort | xargs sha256sum | sha256sum | awk '{print $1}'
}

setup() {
  start=$(date +%s)
  command -v go >/dev/null 2>&1 || die "go not found in PATH"
  mkdir -p "$CACHE"
  (cd port && go build -trimpath -o bin/query ./cmd/query)
  (cd port && go build -trimpath -o bin/bench ./cmd/bench)
  sha256sum "$BIN" | awk '{print $1}' > "$CACHE/binary.sha256"
  source_hash > "$CACHE/source.sha256"
  git rev-parse HEAD > "$CACHE/head"
  if command -v docker >/dev/null 2>&1; then
    if ! docker image inspect "$IMG" >/dev/null 2>&1; then
      docker pull "$IMG"
    fi
  fi
  echo "setup_elapsed_s: $(( $(date +%s) - start ))"
}

check_cache() {
  [ -f "$CACHE/binary.sha256" ] && [ -f "$CACHE/head" ] && [ -f "$CACHE/source.sha256" ] \
    || die "no setup in $CACHE; run ./verify.sh --setup first"
  [ "$(git rev-parse HEAD)" = "$(cat "$CACHE/head")" ] \
    || die "HEAD differs from setup; run ./verify.sh --setup"
  [ "$(source_hash)" = "$(cat "$CACHE/source.sha256")" ] \
    || die "source differs from setup; run ./verify.sh --setup"
  [ "$(sha256sum "$BIN" | awk '{print $1}')" = "$(cat "$CACHE/binary.sha256")" ] \
    || die "binary differs from setup; run ./verify.sh --setup"
}

compare_cases() {
  # $1 = command prefix that reads one case file and writes its output.
  # Runs every case, compares bytes with testdata/expected and checks the exit
  # code against <case>.code when that file exists.
  prefix=$1
  n=0
  for case in $CASES_GLOB; do
    name=$(basename "$case")
    name=${name%.*}
    out="$CACHE/case.out"
    set +e
    # shellcheck disable=SC2086
    $prefix "$case" > "$out"
    code=$?
    set -e
    want_code=0
    if [ -f "testdata/expected/$name.code" ]; then
      want_code=$(cat "testdata/expected/$name.code")
    fi
    [ "$code" -eq "$want_code" ] \
      || die "exit code mismatch: $case (got $code, want $want_code)"
    cmp -s "$out" "testdata/expected/$name.out" \
      || die "expected mismatch: $case"
    n=$((n + 1))
  done
  [ "$n" -eq "$EXPECTED_CASES" ] \
    || die "case count $n, expected $EXPECTED_CASES"
  echo "OK $REPO: $n/$n${2:-}"
}

run() {
  check_cache
  start=$(date +%s)
  (cd port && go test ./...)
  sha256sum -c testdata/SHA256SUMS >/dev/null
  compare_cases "$BIN"
  echo "elapsed_s: $(( $(date +%s) - start ))"
}

oracle() {
  upstream=
  while [ $# -gt 0 ]; do
    case $1 in
      --upstream) shift; upstream=${1:-}; shift ;;
      *) usage; exit 2 ;;
    esac
  done
  [ -n "$upstream" ] || { echo "oracle mode requires --upstream DIR" >&2; exit 2; }
  [ -d "$upstream" ] || die "upstream directory not found: $upstream"
  command -v docker >/dev/null 2>&1 \
    || die "docker not found; oracle mode needs Docker"
  if ! docker image inspect "$IMG" >/dev/null 2>&1; then
    docker pull "$IMG"
  fi

  check_cache
  start=$(date +%s)
  (cd port && go test ./...)
  sha256sum -c testdata/SHA256SUMS >/dev/null

  pin_value=$(pin)
  [ -n "$pin_value" ] || die "no commit pin found in UPSTREAM.md"
  head=$(git -C "$upstream" rev-parse HEAD)
  [ "$head" = "$pin_value" ] \
    || die "upstream HEAD $head is not the pinned commit $pin_value"

  (cd "$upstream" && sha256sum -c "$ROOT/bench/evidence/upstream-files.sha256") \
    >/dev/null || die "upstream mismatch"

  while IFS="$(printf '\t')" read -r local_file upstream_file; do
    [ -f "$local_file" ] || die "missing vendored file: $local_file"
    [ -f "$upstream/$upstream_file" ] || die "missing upstream file: $upstream_file"
    [ "$(sha256sum "$local_file" | awk '{print $1}')" = \
      "$(sha256sum "$upstream/$upstream_file" | awk '{print $1}')" ] \
      || die "upstream mismatch: $upstream_file"
  done < bench/evidence/vendor-files.tsv

  count_local=$(find bench/php/upstream -type f | wc -l)
  count_map=$(wc -l < bench/evidence/vendor-files.tsv)
  [ "$count_local" -eq "$count_map" ] \
    || die "set equality: $count_local vendored files, $count_map mapped"

  compare_cases "sh bench/oracle.sh" " (oracle)"
  echo "oracle elapsed_s: $(( $(date +%s) - start ))"
}

case "${1:-}" in
  --setup) setup ;;
  --oracle) shift; oracle "$@" ;;
  --help|-h) usage ;;
  "") check_cache; timeout 120 "$0" __run ;;
  __run) run ;;
  *) usage; exit 2 ;;
esac
