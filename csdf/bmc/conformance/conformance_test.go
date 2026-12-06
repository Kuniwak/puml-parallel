package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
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

func TestTheGoDriverReportsWhatIsExpectedOfAModelOfConstructs(t *testing.T) {
	for _, c := range cases(t) {
		atoms, err := compile.AtomsOf(c.diagram, filepath.Join(c.dir, "diagram.json"))
		if err != nil {
			t.Fatal(err)
		}
		if len(atoms) > 0 {
			continue // compiled with its DEFS by the emitted model's test
		}
		t.Run(c.name, func(t *testing.T) {
			// Setup
			m, needs := modelOfConstructs(t, c)
			var stdout, stderr bytes.Buffer

			// Execute
			status := godriver.Main(c.args, &stdout, &stderr, m, needs)

			// Verify
			if status == 2 {
				t.Fatalf("status 2: %s", stderr.String())
			}
			if diff := cmp.Diff(c.report, stdout.String()); diff != "" {
				t.Errorf("the Go driver (-expected +got):\n%s", diff)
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
			if err := json.Unmarshal(goglue.New(defs, nil, b.Emit).Answer(request), &answer); err != nil || answer.Error != "" {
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
