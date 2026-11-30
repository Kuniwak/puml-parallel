package compile

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// verdict is what csdfbmc --json says of the findings of a walk, as both
// the compiled executable and csdfbmc print it.
type verdict struct {
	States       int       `json:"states"`
	Truncated    bool      `json:"truncated"`
	Deadlocks    []finding `json:"deadlocks"`
	BoundReached []finding `json:"bound_reached"`
	Violations   []finding `json:"violations"`
}

type finding struct {
	Invariant string `json:"invariant"`
	Witness   string `json:"witness"`
	At        struct {
		State  string          `json:"state"`
		Values json.RawMessage `json:"values"`
		Ghosts json.RawMessage `json:"ghosts"`
	} `json:"at"`
	Trace []string `json:"trace"`
}

func verdictOf(t *testing.T, cmd *exec.Cmd) verdict {
	t.Helper()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, _ := cmd.Output() // a finding exits 1
	var v verdict
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatalf("%s printed no JSON: %v\n%s", cmd.Path, err, stderr.String())
	}
	return v
}

// compact is raw without the spaces between its tokens.
func compact(t *testing.T, raw json.RawMessage) string {
	var b bytes.Buffer
	if len(raw) > 0 {
		if err := json.Compact(&b, raw); err != nil {
			t.Fatal(err)
		}
	}
	return b.String()
}

func (v verdict) compacted(t *testing.T) verdict {
	for _, fs := range [][]finding{v.Deadlocks, v.BoundReached, v.Violations} {
		for i := range fs {
			fs[i].At.Values = json.RawMessage(compact(t, fs[i].At.Values))
			fs[i].At.Ghosts = json.RawMessage(compact(t, fs[i].At.Ghosts))
		}
	}
	return v
}

func TestTheExecutableFindsWhatCsdfbmcFindsOfTheExampleInPython(t *testing.T) {
	// Setup
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	exe, err := builder(t).Build(exampleInputs(t))
	if err != nil {
		t.Fatal(err)
	}
	checks := "examples/bmc/printer_retry_formal_checks.py"
	py := exec.Command(python, "-E", "-s", "-B", "-m", "csdfbmc", "examples/bmc/printer_retry_formal.json", checks,
		"--evaluator-module", "csdfbmc.python_glue "+checks, "--json")
	py.Dir = "../../.."
	want := verdictOf(t, py).compacted(t)

	// Execute
	got := verdictOf(t, exec.Command(exe, filepath.Join(example, "printer_retry_go.json"), "--json")).compacted(t)

	// Assert
	t.Logf("%d states, %d deadlocks, %d violations", got.States, len(got.Deadlocks), len(got.Violations))
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-csdfbmc +the executable):\n%s", d)
	}
}
