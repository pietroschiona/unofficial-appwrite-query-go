package query_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pietroschiona/unofficial-appwrite-query-go/query"
)

// TestFrozenCorpus compares the port with outputs produced by the upstream
// PHP implementation (sdk-for-php). Expected files are never regenerated here.
func TestFrozenCorpus(t *testing.T) {
	inputs, err := filepath.Glob("../../testdata/corpus/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(inputs) == 0 {
		t.Fatal("no frozen cases")
	}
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
