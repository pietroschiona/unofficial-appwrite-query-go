// SPDX-License-Identifier: BSD-3-Clause
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"

	"github.com/pietroschiona/unofficial-appwrite-query-go/query"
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
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var req query.Request
		if err := json.Unmarshal(line, &req); err != nil {
			os.Stderr.WriteString(err.Error())
			os.Exit(2)
		}
		res, err := query.Handle(req)
		if err != nil {
			os.Stderr.WriteString(err.Error())
			os.Exit(2)
		}
		if _, err := out.Write(res); err != nil {
			os.Stderr.WriteString(err.Error())
			os.Exit(2)
		}
		if err := out.WriteByte('\n'); err != nil {
			os.Stderr.WriteString(err.Error())
			os.Exit(2)
		}
	}
	if err := sc.Err(); err != nil && err != io.EOF {
		os.Stderr.WriteString(err.Error())
		os.Exit(2)
	}
}
