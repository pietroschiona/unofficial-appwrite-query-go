// SPDX-License-Identifier: BSD-3-Clause
// SPDX-FileCopyrightText: 2026 Pietro Schiona

// Command bench measures the in-process cost of building every query in a
// JSONL corpus. It exists so the benchmark compares the builder, not process
// startup: the loop is timed with time.Since and reported as loop_ns.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/pietroschiona/unofficial-appwrite-query-go/port/query"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: bench <requests.jsonl> <repeat>")
		os.Exit(2)
	}
	var repeat int
	if _, err := fmt.Sscanf(os.Args[2], "%d", &repeat); err != nil || repeat < 1 {
		fmt.Fprintln(os.Stderr, "repeat must be a positive integer")
		os.Exit(2)
	}
	var requests []query.Request
	files := []string{os.Args[1]}
	if info, err := os.Stat(os.Args[1]); err == nil && info.IsDir() {
		files, err = filepath.Glob(filepath.Join(os.Args[1], "*.json"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		sort.Strings(files)
		if len(files) == 0 {
			fmt.Fprintln(os.Stderr, "no corpus files")
			os.Exit(2)
		}
	}
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
		for sc.Scan() {
			line := sc.Bytes()
			if len(line) == 0 {
				continue
			}
			var req query.Request
			if err := json.Unmarshal(line, &req); err != nil {
				fmt.Fprintln(os.Stderr, err)
				f.Close()
				os.Exit(2)
			}
			requests = append(requests, req)
		}
		if err := sc.Err(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			f.Close()
			os.Exit(2)
		}
		f.Close()
	}
	if len(requests) == 0 {
		fmt.Fprintln(os.Stderr, "empty corpus")
		os.Exit(2)
	}

	checksum := 0
	start := time.Now()
	for round := 0; round < repeat; round++ {
		for _, req := range requests {
			out, err := query.Handle(req)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			checksum += len(out)
		}
	}
	elapsed := time.Since(start)

	payload := map[string]any{
		"impl":     "go-unofficial-appwrite-query",
		"requests": len(requests),
		"repeat":   repeat,
		"loop_ns":  elapsed.Nanoseconds(),
		"checksum": checksum,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
