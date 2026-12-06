package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gocheck"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/godriver"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/goglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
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

// modelOfConstructs is the model of the case c, of constructs alone, in
// process, and the parts its checks data needs.
func modelOfConstructs(t *testing.T, c testCase) (model.Model, model.Needs) {
	t.Helper()
	d, err := checks.ReadData(c.checks)
	if err != nil {
		t.Fatal(err)
	}
	module, err := d.Module(checks.Functions{})
	if err != nil {
		t.Fatal(err)
	}
	m, needs, err := inprocess.Model(c.diagram, inprocess.Atoms{}, module)
	if err != nil {
		t.Fatal(err)
	}
	return m, needs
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

// goCommand is the go on the PATH; a test under -short, which builds
// nothing, is skipped.
func goCommand(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("go build is slow; skipped under -short")
	}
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

func TestTheReportsExpectedAreCsdfirbmcGos(t *testing.T) {
	goCmd := goCommand(t)
	for _, c := range cases(t) {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			b := compile.Builder{Go: goCmd, Cache: t.TempDir(), Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath,
				Environ: os.Environ(), Target: compile.Native}
			exe, err := b.Build(compile.Inputs{Diagram: c.diagram, File: filepath.Join(c.dir, "diagram.json"),
				Defs: filepath.Join(c.dir, "go"), Module: filepath.Join(c.dir, "checks.json")})
			if err != nil {
				t.Fatal(err)
			}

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
	module checks.Module
} {
	t.Helper()
	out := map[string]struct {
		testCase
		module checks.Module
	}{}
	for _, c := range cases(t) {
		d, err := checks.ReadData(c.checks)
		if err != nil {
			t.Fatal(err)
		}
		atoms, err := compile.AtomsOf(c.diagram, filepath.Join(c.dir, "diagram.json"))
		if err != nil {
			t.Fatal(err)
		}
		if slices.ContainsFunc(atoms, func(a compile.Atom) bool { _, ok := d.Environment[a.Function]; return !ok }) {
			continue
		}
		module, err := d.Module(checks.Functions{})
		if err != nil {
			t.Fatal(err)
		}
		out[c.name] = struct {
			testCase
			module checks.Module
		}{c, module}
	}
	return out
}

// driven is the Go driver's exit status, report and error over the model
// of c's diagram with module, in this process, given c's arguments after
// extra.
func driven(t *testing.T, c testCase, module checks.Module, extra ...string) (int, string, string) {
	t.Helper()
	m, needs, err := inprocess.Model(c.diagram, inprocess.Atoms{}, module)
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	status := godriver.Main(slices.Concat(extra, c.args), &stdout, &stderr, m, needs)
	return status, stdout.String(), stderr.String()
}

// childCase names, in a process of this test's binary run by alone, the
// test it runs; empty in the process go test runs.
const childCase = "CSDF_CONFORMANCE_CHILD"

// alone runs the test t in a process of its own, as a process walks one
// checks module (inprocess.ErrAnotherModule), and says whether this
// process is that one, which runs t's body; the process go test runs
// fails t as the other fails it.
func alone(t *testing.T) bool {
	t.Helper()
	if os.Getenv(childCase) == t.Name() {
		return true
	}
	parts := strings.Split(t.Name(), "/")
	for i, p := range parts {
		parts[i] = "^" + regexp.QuoteMeta(p) + "$"
	}
	cmd := exec.Command(os.Args[0], "-test.run="+strings.Join(parts, "/"), "-test.v")
	cmd.Env = append(os.Environ(), childCase+"="+t.Name())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	return false
}

func TestTheGoDriverReportsWhatIsExpectedOfAModelOfConstructs(t *testing.T) {
	for name, c := range ofConstructs(t) {
		t.Run(name, func(t *testing.T) {
			if !alone(t) {
				return
			}

			// Execute: with jobs, the parts the visitor calls are asked
			// from several goroutines at once, which go test -race checks.
			status, got, stderr := driven(t, c.testCase, c.module)
			jobsStatus, jobs, jobsErr := driven(t, c.testCase, c.module, "--jobs", "4")

			// Verify
			if status == 2 || jobsStatus == 2 {
				t.Fatalf("status 2: %s%s", stderr, jobsErr)
			}
			if diff := cmp.Diff(c.report, got); diff != "" {
				t.Errorf("the Go driver (-expected +got):\n%s", diff)
			}
			if diff := cmp.Diff(c.report, jobs); diff != "" {
				t.Errorf("the Go driver with --jobs 4 (-expected +got):\n%s", diff)
			}
		})
	}
}

func TestTheGoDriverReportsAsTheWalkOfCsdfirbmcGoDoes(t *testing.T) {
	for name, c := range ofConstructs(t) {
		t.Run(name, func(t *testing.T) {
			if !alone(t) {
				return
			}

			// Setup: csdfirbmc go's walk, explore.Run, in this process.
			var walked, stderr bytes.Buffer
			args := append([]string{filepath.Join(c.dir, "diagram.json"), "--json"}, c.args...)
			if status := gocheck.Main(args, &walked, &stderr, inprocess.Atoms{}, inprocess.Module{Checks: c.module}); status == 2 {
				t.Fatalf("csdfirbmc go: status 2: %s", stderr.String())
			}

			// Execute
			status, got, driverErr := driven(t, c.testCase, c.module)

			// Verify
			if status == 2 {
				t.Fatalf("status 2: %s", driverErr)
			}
			if diff := cmp.Diff(walked.String(), got); diff != "" {
				t.Errorf("the Go driver (-csdfirbmc go +driver):\n%s", diff)
			}
		})
	}
}

func TestTheModelsCsdfglueGoEmitsReportWhatIsExpected(t *testing.T) {
	goCmd := goCommand(t)
	for _, c := range cases(t) {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			b := compile.Builder{Go: goCmd, Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Environ: os.Environ()}
			defs, err := filepath.Glob(filepath.Join(c.dir, "go", "*.go"))
			if err != nil {
				t.Fatal(err)
			}
			request, err := json.Marshal(map[string]json.RawMessage{"op": json.RawMessage(`"emit"`), "diagram": c.diagram, "checks": c.checks})
			if err != nil {
				t.Fatal(err)
			}
			var answer struct {
				Files map[string]string `json:"files"`
				Error string            `json:"error"`
			}
			if err := json.Unmarshal(goglue.NewEmitting(defs, nil, b.Emit).Answer(request), &answer); err != nil || answer.Error != "" {
				t.Fatalf("emit: %v %s", err, answer.Error)
			}
			dir := t.TempDir()
			files := map[string][]byte{}
			for p, text := range answer.Files {
				files[p] = []byte(text)
			}
			if err := compile.WriteFiles(dir, files); err != nil {
				t.Fatal(err)
			}
			// Built as a user builds it, but with no module proxy: the
			// module needs nothing it does not carry.
			build := exec.Command(goCmd, "build", "-o", "check", ".")
			build.Dir = dir
			build.Env = append(os.Environ(), "GOFLAGS=", "GOPROXY=off")
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, out)
			}

			// Execute
			got := ran(t, dir, filepath.Join(dir, "check"), c.args...)
			jobs := ran(t, dir, filepath.Join(dir, "check"), append([]string{"--jobs", "4"}, c.args...)...)

			// Verify
			if diff := cmp.Diff(c.report, got); diff != "" {
				t.Errorf("the emitted model (-expected +got):\n%s", diff)
			}
			if diff := cmp.Diff(c.report, jobs); diff != "" {
				t.Errorf("the emitted model with --jobs 4 (-expected +got):\n%s", diff)
			}
		})
	}
}
