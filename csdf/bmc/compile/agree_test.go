package compile

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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
	LeftOut      []string  `json:"left_out"`
	Reductions   []string  `json:"reductions"`
}

// reductionArgs are the reductions the agreement tests take, by name.
var reductionArgs = map[string][]string{
	"unreduced": nil,
	"cone":      {"--cone"},
	"por":       {"--por"},
	"cone por":  {"--cone", "--por"},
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
	for name, flags := range reductionArgs {
		t.Run(name, func(t *testing.T) {
			// Setup
			python, err := exec.LookPath("python3")
			if err != nil {
				t.Skip("python3 is not on the PATH")
			}
			exe := exampleExecutable(t)
			checks := "examples/bmc/printer_retry_formal_checks.py"
			py := exec.Command(python, append([]string{"-E", "-s", "-B", "-m", "csdfbmc", "examples/bmc/printer_retry_formal.json", checks,
				"--evaluator-module", "csdfbmc.python_glue " + checks, "--json"}, flags...)...)
			py.Dir = "../../.."
			want := verdictOf(t, py).compacted(t)

			// Execute
			got := verdictOf(t, exec.Command(exe, append([]string{exampleDiagram, "--json"}, flags...)...)).compacted(t)

			// Assert
			t.Logf("%d states, %d deadlocks, %d violations", got.States, len(got.Deadlocks), len(got.Violations))
			if d := cmp.Diff(want, got); d != "" {
				t.Errorf("(-csdfbmc +the executable):\n%s", d)
			}
		})
	}
}

func TestTheExecutableFindsWhatCsdfbmcFindsOfAnInputFunctionInPython(t *testing.T) {
	// Each of testdata is an example of csdf/bmc/explore/testdata in the
	// Go glue: its source, and the example's diagram and checks module.
	examples := map[string]struct{ source, diagram, checks string }{
		"lanes":      {"LANES.puml", "csdf/bmc/explore/testdata/LANES.json", "csdf/bmc/explore/testdata/lanes/lanes_checks.py"},
		"promoted":   {"INPUTS.puml", "csdf/bmc/explore/testdata/INPUTS.json", "examples/bmc/inputs/checks.py"},
		"candidates": {"CANDIDATES.puml", "csdf/bmc/explore/testdata/CANDIDATES.json", "examples/bmc/candidates/checks.py"},
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	for example, ex := range examples {
		dir := filepath.Join("testdata", example)
		in := Inputs{File: filepath.Join(dir, ex.source), Defs: filepath.Join(dir, "defs"), Module: filepath.Join(dir, "module")}
		if in.Diagram, err = os.ReadFile(filepath.Join(dir, "diagram.json")); err != nil {
			t.Fatal(err)
		}
		exe, err := builder(t, filepath.Join(cacheRoot, example)).Build(in)
		if err != nil {
			t.Fatal(err)
		}
		for name, flags := range reductionArgs {
			t.Run(example+" "+name, func(t *testing.T) {
				py := exec.Command(python, append([]string{"-E", "-s", "-B", "-m", "csdfbmc", ex.diagram, ex.checks,
					"--evaluator-module", "csdfbmc.python_glue " + ex.checks, "--json"}, flags...)...)
				py.Dir = "../../.."
				want := verdictOf(t, py).compacted(t)

				// Execute
				got := verdictOf(t, exec.Command(exe, append([]string{filepath.Join(dir, "diagram.json"), "--json"}, flags...)...)).compacted(t)

				// Assert
				t.Logf("%d states, %d deadlocks, %d violations", got.States, len(got.Deadlocks), len(got.Violations))
				if d := cmp.Diff(want, got); d != "" {
					t.Errorf("(-csdfbmc +the executable):\n%s", d)
				}
			})
		}
	}
}

// supportedLines are the lines of csdfbmc's text the executable prints:
// every line but those saying why a deadlock is stuck.
func supportedLines(text string) string {
	var out []string
	for _, l := range strings.SplitAfter(text, "\n") {
		if !strings.HasPrefix(l, "  stuck: ") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "")
}

func TestTheExecutablePrintsWhatCsdfbmcPrintsOfTheExampleInPython(t *testing.T) {
	for name, shown := range map[string][]string{"by shape": nil, "every finding": {"--all"}} {
		for reduced, flags := range reductionArgs {
			args := append(slices.Clone(shown), flags...)
			t.Run(name+" "+reduced, func(t *testing.T) {
				// Setup
				python, err := exec.LookPath("python3")
				if err != nil {
					t.Skip("python3 is not on the PATH")
				}
				exe := exampleExecutable(t)
				checks := "examples/bmc/printer_retry_formal_checks.py"
				py := exec.Command(python, append([]string{"-E", "-s", "-B", "-m", "csdfbmc", "examples/bmc/printer_retry_formal.json", checks,
					"--evaluator-module", "csdfbmc.python_glue " + checks}, args...)...)
				py.Dir = "../../.."
				want, _ := py.Output() // a finding exits 1

				// Execute
				got, _ := exec.Command(exe, append([]string{exampleDiagram}, args...)...).Output()

				// Assert
				if d := cmp.Diff(supportedLines(string(want)), string(got)); d != "" {
					t.Errorf("(-csdfbmc +the executable):\n%s", d)
				}
			})
		}
	}
}
