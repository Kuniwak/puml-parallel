package compile

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"regexp"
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
	Stats        []stat    `json:"stats"`
}

// stat is what a walk took at an edge, as csdfbmc --stats --json prints it.
type stat struct {
	Edge           string   `json:"edge"`
	Tried          int      `json:"tried"`
	Pruned         int      `json:"pruned"`
	GuardEvaluated int      `json:"guard_evaluated"`
	GuardHeld      int      `json:"guard_held"`
	Checked        int      `json:"checked"`
	Successors     int      `json:"successors"`
	Ranged         []string `json:"ranged"`
}

// lineOfAnEdge is where the stats name an edge in the source of the
// diagram. The example is written apart in Python and in Go, its edges
// on other lines of each, so the stats are compared without them.
var lineOfAnEdge = regexp.MustCompile(` \(line \d+\):`)

// withoutLines is text with its lines of stats, those that begin with two
// spaces and name an edge, not saying where the edge is.
func withoutLines(text string) string {
	lines := strings.SplitAfter(text, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "  ") {
			lines[i] = lineOfAnEdge.ReplaceAllString(l, ":")
		}
	}
	return strings.Join(lines, "")
}

// reductionArgs are the reductions the agreement tests take, by name,
// some with the counts of what each edge took.
var reductionArgs = map[string][]string{
	"unreduced":      nil,
	"cone":           {"--cone"},
	"por":            {"--por"},
	"cone por":       {"--cone", "--por"},
	"stats":          {"--stats"},
	"stats cone por": {"--stats", "--cone", "--por"},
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
	for i := range v.Stats {
		v.Stats[i].Edge = strings.TrimSuffix(lineOfAnEdge.ReplaceAllString(v.Stats[i].Edge+":", ":"), ":")
	}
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
				if d := cmp.Diff(withoutLines(supportedLines(string(want))), withoutLines(string(got))); d != "" {
					t.Errorf("(-csdfbmc +the executable):\n%s", d)
				}
			})
		}
	}
}
