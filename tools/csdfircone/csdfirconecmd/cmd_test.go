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
	status := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(args, spy.New())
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

func TestCsdfirconeWritesTheConedDiagramKeepingWhatItDoesNotRead(t *testing.T) {
	// Execute
	status, stdout, stderr := run(t, diagram(t), checksFile(t, `{"csdf-checks": 1, "types": {}}`))

	// Verify
	if status != 0 {
		t.Fatalf("status %d: %s", status, stderr)
	}
	for _, want := range []string{`"csdfircone":{"removed":["k"]}`, `"origins":[{"file":"local/A.puml","line":17}]`} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %s:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, `"name":"k"`) {
		t.Errorf("k is left:\n%s", stdout)
	}
}

func TestCsdfirconeRefusesPropertiesWithoutTheirGlue(t *testing.T) {
	// Execute
	status, _, stderr := run(t, diagram(t), checksFile(t, `{"csdf-checks": 1, "types": {}, "invariants": [{"name": "small", "holds": "Small"}]}`))

	// Verify
	if status != 2 || !strings.Contains(stderr, "give it by -evaluator CMD") {
		t.Errorf("status %d, stderr %q", status, stderr)
	}
}
