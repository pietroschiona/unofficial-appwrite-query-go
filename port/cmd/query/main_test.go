// SPDX-License-Identifier: BSD-3-Clause
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package main

import (
	"errors"
	"strings"
	"testing"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// TestFlushErrorIsReported pins the fail-closed promise: a write that fails at
// flush time must reach the caller, not be swallowed by a deferred Flush.
func TestFlushErrorIsReported(t *testing.T) {
	line := `{"method":"isNull","attribute":"a"}` + "\n"
	if err := run(strings.NewReader(line), failingWriter{}); err == nil {
		t.Fatal("failing stdout must produce an error")
	}
}
