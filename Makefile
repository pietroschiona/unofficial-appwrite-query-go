GO ?= go
BIN := port/bin/query

.PHONY: all build test corpus bench clean

all: build test

build:
	cd port && $(GO) build -trimpath -o bin/query ./cmd/query
	cd port && $(GO) build -trimpath -o bin/bench ./cmd/bench

test:
	cd port && $(GO) test ./...

corpus:
	cd port && $(GO) test -run TestFrozenCorpus -v

bench: build
	./bench/run.sh

clean:
	rm -f port/bin/query port/bin/bench
	rm -rf bench/results.json
