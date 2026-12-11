package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/goglue"
	"github.com/google/go-cmp/cmp"
)

// testCase is a case of the suite, read from its directory.
type testCase struct {
	name, dir string
	diagram   []byte
	checks    []byte
	args      []string
	report    string
}

func cases(t *testing.T) []testCase {
	t.Helper()
	dirs, err := filepath.Glob("testdata/*/report.json")
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no case: %v", err)
	}
	var out []testCase
	for _, r := range dirs {
		dir := filepath.Dir(r)
		c := testCase{name: filepath.Base(dir), dir: dir}
		read := func(name string) []byte {
			bs, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			return bs
		}
		c.diagram, c.checks, c.report = read("diagram.json"), read("checks.json"), string(read("report.json"))
		if err := json.Unmarshal(read("args.json"), &c.args); err != nil {
			t.Fatalf("%s/args.json: %v", dir, err)
		}
		out = append(out, c)
	}
	return out
}

// caseOf is the case of the directory testdata/name.
func caseOf(t *testing.T, name string) testCase {
	t.Helper()
	for _, c := range cases(t) {
		if c.name == name {
			return c
		}
	}
	t.Fatalf("no case %s", name)
	return testCase{}
}

// goCommand is the go on the PATH, skipping the test when there is none.
func goCommand(t *testing.T) string {
	t.Helper()
	goCmd, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go is not on the PATH")
	}
	return goCmd
}

// ran is the standard output of exe run on args, an exit of 0 or 1 being
// a report.
func ran(t *testing.T, dir, exe string, args ...string) string {
	t.Helper()
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
		t.Fatalf("%s: %v\n%s", exe, err, stderr.String())
	}
	return string(out)
}

// nativeBuilt is the executable csdfirbmc go builds of diagram, with c's DEFS and checks data.
func nativeBuilt(t *testing.T, goCmd string, c testCase, diagram []byte) string {
	t.Helper()
	b := compile.Builder{Go: goCmd, Cache: t.TempDir(), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath,
		Environ: os.Environ(), Target: compile.Native}
	exe, err := b.Build(t.Context(), compile.Inputs{Diagram: diagram, Defs: filepath.Join(c.dir, "go"), Module: filepath.Join(c.dir, "checks.json")})
	if err != nil {
		t.Fatal(err)
	}
	return exe
}

// refusedByWalk are the cases the walk of csdfirbmc go refuses, each with
// what the refusal says: a diagram of next-state functions, which the
// walk does not evaluate (docs/COMPILED_MODEL.md, Implementation order:
// S4 of #512 is built on the transitions written as code, not on the
// walk).
var refusedByWalk = map[string]string{
	"next_state": "the walk does not evaluate a next-state function",
	"breach":     "the walk does not evaluate a next-state function",
}

func TestTheReportsExpectedAreCsdfirbmcGos(t *testing.T) {
	goCmd := goCommand(t)
	for _, c := range cases(t) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if _, ok := refusedByWalk[c.name]; ok {
				t.Skip("the walk refuses the case (TestACaseRefusedStopsWithStatus2)")
			}
			// Setup
			exe := nativeBuilt(t, goCmd, c, c.diagram)

			// Execute
			got := ran(t, ".", exe, append([]string{filepath.Join(c.dir, "diagram.json"), "--json"}, c.args...)...)

			// Verify
			if diff := cmp.Diff(c.report, got); diff != "" {
				t.Errorf("csdfirbmc go (-expected +got):\n%s", diff)
			}
		})
	}
}

// ofConstructs are the cases whose diagram is of constructs and of atoms
// the checks data's environment declares, which need no DEFS, each with
// the checks module of its checks data; the others are compiled with
// their DEFS by the emitted model's test.
func ofConstructs(t *testing.T) map[string]struct {
	testCase
	module inprocess.Module
} {
	t.Helper()
	out := map[string]struct {
		testCase
		module inprocess.Module
	}{}
	for _, c := range cases(t) {
		d, err := checks.ReadData(bytes.NewReader(c.checks))
		if err != nil {
			t.Fatal(err)
		}
		atoms, err := compile.AtomsOf(bytes.NewReader(c.diagram))
		if err != nil {
			t.Fatal(err)
		}
		if slices.ContainsFunc(atoms, func(a compile.Atom) bool { _, ok := d.Environment[a.Function]; return !ok }) {
			continue
		}
		out[c.name] = struct {
			testCase
			module inprocess.Module
		}{c, inProcess(t, d, valuesOf(t, c))}
	}
	return out
}

// valuesOf are the functions of c's DEFS giving values, its types and
// ghosts' initial values, as csdfglue-go answers checks of c's checks
// data: what a model of constructs alone asks of the DEFS.
func valuesOf(t *testing.T, c testCase) checks.Functions {
	t.Helper()
	defs, err := filepath.Glob(filepath.Join(c.dir, "go", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := checks.ReadData(bytes.NewReader(c.checks))
	if err != nil {
		t.Fatal(err)
	}
	b := compile.Builder{Go: goCommand(t), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Environ: os.Environ(), Cache: t.TempDir(), Target: compile.Evaluator}
	g := goglue.New(defs, goglue.Process(t.Context(), b, os.Stderr))
	defer g.Close()
	request, err := json.Marshal(map[string]json.RawMessage{"op": json.RawMessage(`"checks"`), "data": c.checks})
	if err != nil {
		t.Fatal(err)
	}
	var answer struct {
		glue.DataChecks
		Error string `json:"error"`
	}
	if err := json.Unmarshal(g.Answer(request), &answer); err != nil || answer.Error != "" {
		t.Fatalf("checks: %v %s", err, answer.Error)
	}
	fs, err := d.Values(answer.DataChecks)
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

// inProcess is the checks module of d, its values given by fs, in this
// process: its tables, and its file as the compiler writes it, which
// symmetry reduction reads (inprocess.Module).
func inProcess(t *testing.T, d *checks.Data, fs checks.Functions) inprocess.Module {
	t.Helper()
	module, err := d.Module(fs)
	if err != nil {
		t.Fatal(err)
	}
	written, err := d.WriteModule(fs, func(name string, args []string) string {
		return "defs." + name + "(" + strings.Join(args, ", ") + ")"
	})
	if err != nil {
		t.Fatal(err)
	}
	return inprocess.Module{Checks: module, Sources: []inprocess.Source{{Path: "module/checks_data.go", Text: "package module\n\n" + written.Source}}}
}

// runs are the runs of a model each case is checked by: plain, and with
// jobs, the parts the visitor calls then asked from several goroutines at
// once, which the emitted model, built with the race detector when the
// tests run under go test -race (emittingBuilder), checks.
var runs = []struct {
	name  string
	extra []string
}{
	{"plain", nil},
	{"with --jobs 4", []string{"--jobs", "4"}},
}

// statsShaped is the JSON report with its stats only as their shape: each
// edge by its name and index, its counts dropped. A model reports the work
// it does, which an emitted model and the walk of csdfirbmc go, whose
// reports are expected, do differently.
func statsShaped(t *testing.T, report string) map[string]any {
	t.Helper()
	var r map[string]any
	if err := json.Unmarshal([]byte(report), &r); err != nil {
		t.Fatalf("%v: %s", err, report)
	}
	stats, ok := r["stats"].([]any)
	if !ok {
		return r
	}
	var shaped []map[string]any
	for _, s := range stats {
		e := s.(map[string]any)
		shaped = append(shaped, map[string]any{"edge": e["edge"], "index": e["index"]})
	}
	slices.SortFunc(shaped, func(a, b map[string]any) int { return int(a["index"].(float64) - b["index"].(float64)) })
	r["stats"] = shaped
	return r
}

// defsOf are the files of c's DEFS in Go.
func defsOf(t *testing.T, c testCase) []string {
	t.Helper()
	defs, err := filepath.Glob(filepath.Join(c.dir, "go", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	return defs
}

// emittingBuilder is the builder of the models csdfglue-go emits, of the
// go command goCmd, building them with the race detector when the tests
// run with it.
func emittingBuilder(goCmd string) compile.Builder {
	return compile.Builder{Go: goCmd, Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Environ: os.Environ(), Race: raceDetected}
}

// emittedBuilt is the directory and the executable of the model
// csdfglue-go emits of c, built by b.
func emittedBuilt(t *testing.T, b compile.Builder, c testCase) (string, string) {
	t.Helper()
	request, err := json.Marshal(map[string]json.RawMessage{"op": json.RawMessage(`"emit"`), "diagram": c.diagram, "checks": c.checks})
	if err != nil {
		t.Fatal(err)
	}
	var answer struct {
		Files map[string]string `json:"files"`
		Error string            `json:"error"`
	}
	if err := json.Unmarshal(goglue.NewEmitting(defsOf(t, c), nil, func(in compile.EmitInputs) (map[string][]byte, error) { return b.Emit(t.Context(), in) }).Answer(request), &answer); err != nil || answer.Error != "" {
		t.Fatalf("emit: %v %s", err, answer.Error)
	}
	files := map[string][]byte{}
	for p, text := range answer.Files {
		files[p] = []byte(text)
	}
	dir := t.TempDir()
	exe, err := b.BuildEmitted(t.Context(), dir, files)
	if err != nil {
		t.Fatal(err)
	}
	return dir, exe
}

// refusedByDriver are the cases the driver of an emitted model stops at
// with exit 2, each with what it says: a precondition of a next-state
// function broken (docs/COMPILED_MODEL.md, Preconditions), whose
// report.json is {}, no report being expected.
var refusedByDriver = map[string]string{
	"breach": "the edge 0, from counting, breaks the precondition keys of its next-state function at the key n, after the trace inc",
}

// walkRun is csdfirbmc go's walk run on c: its output and error.
func walkRun(t *testing.T, goCmd string, c testCase) ([]byte, error) {
	t.Helper()
	exe := nativeBuilt(t, goCmd, c, c.diagram)
	return exec.Command(exe, append([]string{filepath.Join(c.dir, "diagram.json"), "--json"}, c.args...)...).CombinedOutput()
}

// emittedRun is the model csdfglue-go emits of c run: its output and
// error.
func emittedRun(t *testing.T, goCmd string, c testCase) ([]byte, error) {
	t.Helper()
	dir, exe := emittedBuilt(t, emittingBuilder(goCmd), c)
	cmd := exec.Command(exe, c.args...)
	cmd.Dir = dir
	return cmd.CombinedOutput()
}

func TestACaseRefusedStopsWithStatus2(t *testing.T) {
	goCmd := goCommand(t)
	type refused struct {
		name string
		run  func(t *testing.T, goCmd string, c testCase) ([]byte, error)
		want string
	}
	tests := map[string]refused{}
	for name, want := range refusedByWalk {
		tests["the walk of "+name] = refused{name, walkRun, want}
	}
	for name, want := range refusedByDriver {
		tests["the emitted model of "+name] = refused{name, emittedRun, want}
	}
	for label, tc := range tests {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			// Setup
			c := caseOf(t, tc.name)

			// Execute
			out, err := tc.run(t, goCmd, c)

			// Verify
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 2 || !strings.Contains(string(out), tc.want) {
				t.Errorf("%v %s, want status 2 saying %q", err, out, tc.want)
			}
		})
	}
}

func TestTheModelsCsdfglueGoEmitsReportWhatIsExpected(t *testing.T) {
	goCmd := goCommand(t)
	for _, c := range cases(t) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if _, ok := refusedByDriver[c.name]; ok {
				t.Skip("the emitted model stops at the case (TestACaseRefusedStopsWithStatus2)")
			}
			// Setup
			b := emittingBuilder(goCmd)
			dir, exe := emittedBuilt(t, b, c)
			for _, run := range runs {
				t.Run(run.name, func(t *testing.T) {
					// Execute
					got := ran(t, dir, exe, append(slices.Clone(run.extra), c.args...)...)

					// Verify
					if diff := cmp.Diff(statsShaped(t, c.report), statsShaped(t, got)); diff != "" {
						t.Errorf("the emitted model (-expected +got):\n%s", diff)
					}
				})
			}
		})
	}
}

func TestEveryDeclarationOfSymmetricOfACaseHolds(t *testing.T) {
	for name, c := range ofConstructs(t) {
		t.Run(name, func(t *testing.T) {
			// Setup: what csdflint -checks asks the glue, answered in this
			// process, of a case declaring SYMMETRIC.
			d, err := checks.ReadData(bytes.NewReader(c.checks))
			if err != nil {
				t.Fatal(err)
			}
			if len(d.Symmetric) == 0 {
				t.Skip("the case declares no SYMMETRIC")
			}
			diagram, err := core.ReadDiagram(bytes.NewReader(c.diagram))
			if err != nil {
				t.Fatal(err)
			}
			declared, err := c.module.Checks.Glue()
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := c.module.Parse()
			if err != nil {
				t.Fatal(err)
			}
			side, err := inprocess.Prepared(inprocess.Atoms{}, c.module.Checks)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			found, err := explore.JudgeSymmetry(diagram, declared, side, *parsed.Symmetry())

			// Assert: the declaration --symmetry relies on is judged to hold.
			if err != nil {
				t.Fatal(err)
			}
			if len(found) != 0 {
				t.Errorf("the declaration of SYMMETRIC is found wanting: %+v", found)
			}
		})
	}
}
