package csdfirconecmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// run runs the command with args on stdin, returning its exit status,
// stdout and stderr.
func run(t *testing.T, stdin []byte, args ...string) (int, string, string) {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = bytes.NewReader(stdin)
	status := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(args, spy.New(t.Context()))
	return status, spy.Stdout.String(), spy.Stderr.String()
}

// checksFile writes the checks data text and returns its path.
func checksFile(t *testing.T, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "checks.json")
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// diagram is the counter n and the unread k, its first edge carrying a key
// this release does not read.
func diagram(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../../csdf/bmc/explore/testdata/cone/cone.json")
	if err != nil {
		t.Fatal(err)
	}
	var tree map[string]any
	if err := json.Unmarshal(raw, &tree); err != nil {
		t.Fatal(err)
	}
	tree["edges"].([]any)[0].(map[string]any)["origins"] = []any{map[string]any{"file": "local/A.puml", "line": 17}}
	out, err := json.Marshal(tree)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCsdfircone(t *testing.T) {
	tests := map[string]struct {
		checks     string
		wantStatus int
		want       []string
		notWant    []string
	}{
		"the coned diagram, keeping what it does not read": {
			checks:  `{"csdf-checks": 1, "types": {}}`,
			want:    []string{`"csdfircone":{"removed":["k"]}`, `"origins":[{"file":"local/A.puml","line":17}]`},
			notWant: []string{`"name":"k"`},
		},
		"properties without their glue": {
			checks:     `{"csdf-checks": 1, "types": {}, "invariants": [{"name": "small", "holds": "Small"}]}`,
			wantStatus: 2,
			want:       []string{"csdfglue-go is not on the PATH"},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			stdin, checks := diagram(t), checksFile(t, tc.checks)

			// Execute
			status, stdout, stderr := run(t, stdin, checks)

			// Verify
			if status != tc.wantStatus {
				t.Fatalf("status %d, want %d: %s", status, tc.wantStatus, stderr)
			}
			out := stdout + stderr
			for _, w := range tc.want {
				if !strings.Contains(out, w) {
					t.Errorf("the output lacks %s:\n%s", w, out)
				}
			}
			for _, w := range tc.notWant {
				if strings.Contains(out, w) {
					t.Errorf("the output has %s:\n%s", w, out)
				}
			}
		})
	}
}
