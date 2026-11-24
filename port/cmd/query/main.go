// SPDX-License-Identifier: BSD-3-Clause
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"

	"github.com/pietroschiona/unofficial-appwrite-query-go/port/query"
)

func main() {
	in := os.Stdin
	if len(os.Args) == 2 {
		f, err := os.Open(os.Args[1])
		if err != nil {
			os.Stderr.WriteString(err.Error())
			os.Exit(2)
		}
		defer f.Close()
		in = f
	}
	if err := run(in, os.Stdout); err != nil {
		os.Stderr.WriteString(err.Error())
		os.Exit(2)
	}
}

// run is the whole CLI behaviour, with stdout injected so a flush error is
// testable. It returns nil only after the buffered output reached the writer.
func run(in io.Reader, stdout io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	out := bufio.NewWriter(stdout)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var req query.Request
		if err := json.Unmarshal(line, &req); err != nil {
			return err
		}
		res, err := query.Handle(req)
		if err != nil {
			return err
		}
		if _, err := out.Write(res); err != nil {
			return err
		}
		if err := out.WriteByte('\n'); err != nil {
			return err
		}
	}
	if err := sc.Err(); err != nil && err != io.EOF {
		return err
	}
	return out.Flush()
}
