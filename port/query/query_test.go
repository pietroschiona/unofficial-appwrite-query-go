// SPDX-License-Identifier: BSD-3-Clause
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package query_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pietroschiona/unofficial-appwrite-query-go/port/query"
)

// TestCorpusParity compares the port with outputs recorded from the upstream
// PHP implementation (sdk-for-php). Expected files are never regenerated here.
func TestCorpusParity(t *testing.T) {
	inputs, err := filepath.Glob("../../testdata/corpus/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(inputs) == 0 {
		t.Fatal("no cases")
	}
	t.Logf("cases: %d", len(inputs))
	for _, in := range inputs {
		name := filepath.Base(in)
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(in)
			if err != nil {
				t.Fatal(err)
			}
			var req query.Request
			if err := json.Unmarshal(raw, &req); err != nil {
				t.Fatal(err)
			}
			got, err := query.Handle(req)
			if err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join("../../testdata/expected", name[:len(name)-5]+".out"))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != strings.TrimSuffix(string(want), "\n") {
				t.Fatalf("output mismatch\n got: %s\nwant: %s", got, want)
			}
		})
	}
}

// TestCanonicalization pins the PHP-compatible encoding choices at the public
// seam: escapes are decoded, unicode stays raw, integral floats lose ".0".
func TestCanonicalization(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "escaped-ampersand",
			in:   `{"m":"equal","args":["attr","a&b"]}`,
			want: `{"method":"equal","attribute":"attr","values":["a&b"]}`,
		},
		{
			name: "unicode-escape",
			in:   `{"m":"equal","args":["attr","città"]}`,
			want: `{"method":"equal","attribute":"attr","values":["città"]}`,
		},
		{
			name: "integral-float",
			in:   `{"m":"equal","args":["attr",1.0]}`,
			want: `{"method":"equal","attribute":"attr","values":[1]}`,
		},
		{
			name: "large-integral-float",
			in:   `{"m":"equal","args":["attr",1e19]}`,
			want: `{"method":"equal","attribute":"attr","values":[1.0e+19]}`,
		},
		{
			name: "small-float",
			in:   `{"m":"equal","args":["attr",1e-7]}`,
			want: `{"method":"equal","attribute":"attr","values":[1.0e-7]}`,
		},
		{
			name: "negative-zero",
			in:   `{"m":"equal","args":["attr",-0.0]}`,
			want: `{"method":"equal","attribute":"attr","values":[-0]}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var req query.Request
			if err := json.Unmarshal([]byte(tc.in), &req); err != nil {
				t.Fatal(err)
			}
			got, err := query.Handle(req)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}

// TestFailsClosed pins the promise README and VERIFY make: a request that is
// missing a required argument is an error, never a payload with a hole in it.
func TestFailsClosed(t *testing.T) {
	cases := []struct{ name, in string }{
		{"between-without-upper", `{"m":"between","args":["a",1]}`},
		{"distance-without-radius", `{"m":"distanceEqual","args":["p",[1,2]]}`},
		{"sum-without-attribute", `{"m":"sum","args":[]}`},
		{"containsAny-without-values", `{"m":"containsAny","args":["a"]}`},
		{"select-without-queries", `{"m":"select","args":["a"]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var req query.Request
			if err := json.Unmarshal([]byte(tc.in), &req); err != nil {
				t.Fatal(err)
			}
			got, err := query.Handle(req)
			if err == nil {
				t.Fatalf("missing argument accepted, got %s", got)
			}
		})
	}
}
