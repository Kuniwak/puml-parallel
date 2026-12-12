package csdfirbmcliftcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cli/clitest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// lampsGlue is the directory of a csdfglue-go answering checks with the
// lamps of the type L, and refusing anything else.
func lampsGlue(t *testing.T) string {
	t.Helper()
	return clitest.ChecksGlue(t, "go", `{"types":{"L":{"values":["l0","l1","l2"]}},"ghosts":[],"invariants":[],"environment":{}}`)
}

func TestCsdfirbmclift(t *testing.T) {
	const noProperty = `{"csdf-checks": 2, "types": {}}`
	const symmetricLamps = `{"csdf-checks": 2, "types": {"L": "Lamps"}, "symmetric": ["L"]}`
	tests := map[string]struct {
		diagram    string
		args       []string
		checks     string
		wantStatus int
		want       []string
		notWant    []string
	}{
		"the cone, keeping what it does not read": {
			diagram: "../../../csdf/bmc/explore/testdata/cone/cone.json", args: []string{"-cone"}, checks: noProperty,
			want:    []string{`"csdf-bmcir":1`, `"csdfirbmcshrink":{"removed":["k"]}`},
			notWant: []string{`"name":"k"`, `"independent"`},
		},
		"the cone of properties without their glue": {
			diagram: "../../../csdf/bmc/explore/testdata/cone/cone.json", args: []string{"-cone", "-evaluator", "go=/nonexistent/csdfglue-go"},
			checks: `{"csdf-checks": 2, "types": {}, "invariants": [{"name": "small", "holds": "Small"}]}`, wantStatus: 2,
			want: []string{"/nonexistent/csdfglue-go"},
		},
		"the independence of the instances": {
			diagram: "../../../csdf/bmc/explore/testdata/TICKETS.json", args: []string{"-por"}, checks: noProperty,
			want:    []string{`"csdfirbmcshrink":{"independent":{"open":{"tickets":{"0":"id","1":"id","3":"id"}}}}`},
			notWant: []string{`"removed"`},
		},
		"the symmetry": {
			diagram: "../../../csdf/bmc/shrink/testdata/lamps.json", args: []string{"-symmetry"}, checks: symmetricLamps,
			want: []string{`"csdfirbmcshrink":{"symmetry":{"groups":[["l0","l1","l2"]],"names":["l","lamps"],"fields":[],"maps":["lamps"]}}`},
		},
		"every reduction at once, the cone first": {
			diagram: "../../../csdf/bmc/shrink/testdata/lamps.json", args: []string{"-cone", "-por", "-symmetry"}, checks: symmetricLamps,
			want: []string{`"csdfirbmcshrink":{"independent":`, `"removed":`, `"symmetry":`},
		},
		"the symmetry, asking the glue only the types": {
			diagram: "../../../csdf/bmc/shrink/testdata/holders/holders.json", args: []string{"-symmetry"},
			checks: `{"csdf-checks": 2, "types": {"L": "Lamps"}, "symmetric": ["L"], "invariants": [{"name": "i", "holds": "First"}]}`,
			want:   []string{`"csdfirbmcshrink":{"symmetry":{"groups":[["l0","l1","l2"]],"names":["h","l"],"fields":[],"maps":[]}}`},
		},
		"a diagram holding a clause but recording no language": {
			diagram: "../../csdfiremit/csdfiremitcmd/testdata/nolanguage.json", args: []string{"-cone"}, checks: noProperty, wantStatus: 2,
			want: []string{"the diagram holds a clause but records no language"},
		},
		"no reduction, the diagram as it is": {
			diagram: "../../../csdf/bmc/explore/testdata/TICKETS.json", checks: noProperty,
			want: []string{`{"csdf-bmcir":1,"diagram":{`, `"checks":{"csdf-checks":2,"types":{}}}`}, notWant: []string{`"csdfirbmcshrink"`},
		},
		"checks of another signature": {
			diagram: "../../../csdf/bmc/explore/testdata/TICKETS.json", wantStatus: 2,
			checks: `{"csdf-checks": 2, "types": {}, "ghosts": [{"name": "g", "initial": "Z", "updates": {"nowhere": "F"}}]}`,
			want:   []string{"no channel nowhere"},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			raw, err := os.ReadFile(tc.diagram)
			if err != nil {
				t.Fatal(err)
			}
			checks := filepath.Join(t.TempDir(), "checks.json")
			if err := os.WriteFile(checks, []byte(tc.checks), 0o600); err != nil {
				t.Fatal(err)
			}
			args := append(append([]string{}, tc.args...), checks)

			// Execute
			status, spy := cli.RunSpied(t.Context(), tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()), map[string]string{"PATH": lampsGlue(t)}, string(raw), args...)

			// Assert
			out := spy.Stdout.String() + spy.Stderr.String()
			if status != tc.wantStatus {
				t.Fatalf("status %d, want %d:\n%s", status, tc.wantStatus, out)
			}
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
