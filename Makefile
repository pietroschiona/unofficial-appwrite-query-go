GO ?= go
PY ?= python3
BIN := port/bin/query

.PHONY: all build test corpus bench clean charts charts-check verify

all: build test

build:
	cd port && $(GO) build -trimpath -o bin/query ./cmd/query
	cd port && $(GO) build -trimpath -o bin/bench ./cmd/bench

test:
	cd port && $(GO) test ./...

corpus:
	cd port && $(GO) test -run TestCorpusParity -v

bench: build
	./bench/run.sh

clean:
	rm -f port/bin/query port/bin/bench
	rm -rf bench/results.json

charts:
	$(PY) scripts/charts.py

charts-check:
	$(PY) scripts/charts.py --check

verify: charts-check
	./verify.sh
