package compile

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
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

// symmetryArgs are the reductions with symmetry the agreement tests take
// of an example that declares SYMMETRIC, by name.
var symmetryArgs = map[string][]string{
	"unreduced":         nil,
	"symmetry":          {"--symmetry"},
	"cone por symmetry": {"--cone", "--por", "--symmetry"},
}

// members is the executable of testdata/members, built once for every
// test that runs it.
var members struct {
	once sync.Once
	exe  string
	err  error
}

func membersExecutable(t testing.TB) string {
	t.Helper()
	b := builder(t, filepath.Join(cacheRoot, "members"))
	members.once.Do(func() {
		members.exe, members.err = b.Build(inputs(t, "testdata/members/diagram.json", "testdata/members/module"))
	})
	if members.err != nil {
		t.Fatal(members.err)
	}
	return members.exe
}

func TestTheExecutableFindsWhatCsdfbmcFindsWithSymmetry(t *testing.T) {
	for name, flags := range symmetryArgs {
		for shown, all := range map[string][]string{"by shape": nil, "every finding": {"--all"}} {
			t.Run(name+" "+shown, func(t *testing.T) {
				// Setup
				python, err := exec.LookPath("python3")
				if err != nil {
					t.Skip("python3 is not on the PATH")
				}
				exe := membersExecutable(t)
				checks := "examples/bmc/promote/members_checks.py"
				args := slices.Concat(flags, all)
				csdfbmc := func(more ...string) *exec.Cmd {
					cmd := exec.Command(python, slices.Concat([]string{"-E", "-s", "-B", "-m", "csdfbmc", "csdf/bmc/explore/testdata/MEMBERS.json", checks,
						"--evaluator-module", "csdfbmc.python_glue " + checks}, args, more)...)
					cmd.Dir = "../../.."
					return cmd
				}
				want := verdictOf(t, csdfbmc("--json")).compacted(t)
				wantText, _ := csdfbmc().Output() // a finding exits 1

				// Execute
				got := verdictOf(t, exec.Command(exe, slices.Concat([]string{"testdata/members/diagram.json", "--json"}, args)...)).compacted(t)
				gotText, _ := exec.Command(exe, slices.Concat([]string{"testdata/members/diagram.json"}, args)...).Output()

				// Assert
				t.Logf("%d states, %d deadlocks, %d violations", got.States, len(got.Deadlocks), len(got.Violations))
				if d := cmp.Diff(want, got); d != "" {
					t.Errorf("(-csdfbmc +the executable):\n%s", d)
				}
				if d := cmp.Diff(supportedLines(string(wantText)), string(gotText)); d != "" {
					t.Errorf("text (-csdfbmc +the executable):\n%s", d)
				}
			})
		}
	}
}

// spareDir is a diagram whose atom takes the min of a count a definition
// computes of an ID, and whose function of the environment, given by a
// body, reads the whole map of instances, in Go (diagram.json, defs/, module/) and in Python
// (diagram_python.json, defs.py, checks.py).
const spareDir = "testdata/spare"

func TestSymmetryFindsWhatTheUnreducedWalkFindsOfACountADefinitionComputes(t *testing.T) {
	// Setup
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	diagram := filepath.Join(spareDir, "diagram.json")
	data, err := os.ReadFile(diagram)
	if err != nil {
		t.Fatal(err)
	}
	exe, err := builder(t, filepath.Join(cacheRoot, "spare")).Build(Inputs{Diagram: data, File: diagram,
		Defs: filepath.Join(spareDir, "defs"), Module: filepath.Join(spareDir, "module")})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("csdf/bmc/compile", spareDir)
	csdfbmc := func(more ...string) *exec.Cmd {
		cmd := exec.Command(python, slices.Concat([]string{"-E", "-s", "-B", "-m", "csdfbmc", filepath.Join(dir, "diagram_python.json"),
			filepath.Join(dir, "checks.py"), "--evaluator-module", "csdfbmc.python_glue " + filepath.Join(dir, "defs.py"), "--json"}, more)...)
		cmd.Dir = "../../.."
		return cmd
	}
	findings := func(v verdict) verdict {
		v.States, v.Reductions = 0, nil
		return v.compacted(t)
	}

	// Execute
	walks := map[string]verdict{
		"Go unreduced":     verdictOf(t, exec.Command(exe, diagram, "--json")),
		"Go symmetry":      verdictOf(t, exec.Command(exe, diagram, "--json", "--symmetry")),
		"Python unreduced": verdictOf(t, csdfbmc()),
		"Python symmetry":  verdictOf(t, csdfbmc("--symmetry")),
	}

	// Assert
	want := findings(walks["Go unreduced"])
	for name, v := range walks {
		if strings.HasSuffix(name, "symmetry") && !slices.Equal(v.Reductions, []string{"symmetry"}) {
			t.Errorf("%s was reduced by %v", name, v.Reductions)
		}
		if d := cmp.Diff(want, findings(v)); d != "" {
			t.Errorf("(-Go unreduced +%s):\n%s", name, d)
		}
	}
}
