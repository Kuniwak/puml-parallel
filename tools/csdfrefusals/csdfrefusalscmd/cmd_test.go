package csdfrefusalscmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

// failure is a trace JSON stating refusals written: its name, its events and its refusals.
type failure struct {
	Name     string
	Events   []string
	Refusals []tracechk.Refusal
}

// written are the trace JSONs the trace list stdout lists, read back.
func written(t *testing.T, stdout string) []failure {
	t.Helper()
	traces, err := tracechk.ReadTraceFiles(strings.NewReader(stdout))
	if err != nil {
		t.Fatal(err)
	}
	got := []failure{}
	for _, tr := range traces {
		got = append(got, failure{Name: filepath.Base(tr.Name), Events: tr.Events, Refusals: tr.Refusals})
	}
	return got
}

func TestNewMainFuncWritesATraceJSONPerRefusal(t *testing.T) {
	choice := filepath.Join("testdata", "choice.puml")
	empty := filepath.Join("testdata", "empty.json")
	a := filepath.Join("testdata", "a.json")
	testCases := map[string]struct {
		Args []string
		Want []failure
	}{
		"a maximal refusal a file": {
			Args: []string{choice, empty},
			Want: []failure{
				{"t000001.json", []string{}, []tracechk.Refusal{{After: 0, Events: []string{"a", "✓"}}}},
				{"t000002.json", []string{}, []tracechk.Refusal{{After: 0, Events: []string{"b", "✓"}}}},
			},
		},
		"the files of the traces in order, named on": {
			Args: []string{choice, empty, a},
			Want: []failure{
				{"t000001.json", []string{}, []tracechk.Refusal{{After: 0, Events: []string{"a", "✓"}}}},
				{"t000002.json", []string{}, []tracechk.Refusal{{After: 0, Events: []string{"b", "✓"}}}},
				{"t000003.json", []string{"a"}, []tracechk.Refusal{{After: 1, Events: []string{"a", "b", "✓"}}}},
			},
		},
		"the minimal non-refusals": {
			Args: []string{"-complement", choice, empty},
			Want: []failure{
				{"t000001.json", []string{}, []tracechk.Refusal{{After: 0, Events: []string{"a", "b"}}}},
			},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			out := filepath.Join(t.TempDir(), "new", "out")

			// Execute
			exit, spy := cli.RunSpied(t.Context(), command(), nil, "", append([]string{"-o", out}, tc.Args...)...)

			// Assert
			if exit != 0 {
				t.Fatalf("want exit 0, got %d (stderr: %s)", exit, spy.Stderr.String())
			}
			if diff := cmp.Diff(tc.Want, written(t, spy.Stdout.String())); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncSaysWhyATraceHasNothingToWrite(t *testing.T) {
	choice := filepath.Join("testdata", "choice.puml")
	diverge := filepath.Join("testdata", "diverge.puml")
	shapes := filepath.Join("testdata", "shapes.puml")
	empty := filepath.Join("testdata", "empty.json")
	x := filepath.Join("testdata", "x.json")
	testCases := map[string]struct {
		Args   []string
		Stderr string
		// Listed are the files standard output lists.
		Listed []failure
	}{
		"no stable state, no failure": {
			Args:   []string{diverge, x},
			Stderr: x + ": no state after the trace is stable, so it has no failure\n",
			Listed: []failure{},
		},
		"the whole alphabet accepted, only the empty refusal": {
			Args:   []string{"-alphabet", "c?k", shapes, empty},
			Stderr: empty + ": every stable state after the trace accepts the whole alphabet, and the empty refusal cannot be written\n",
			Listed: []failure{},
		},
		"no stable state, every refusal a non-failure": {
			Args:   []string{"-complement", diverge, x},
			Stderr: x + ": no state after the trace is stable, so every refusal is a non-failure, and the least, the empty one, cannot be written\n",
			Listed: []failure{},
		},
		"a state refusing the whole alphabet, no non-failure": {
			Args:   []string{"-complement", "-alphabet", "b", choice, empty},
			Stderr: empty + ": a stable state after the trace refuses the whole alphabet, so no refusal is a non-failure\n",
			Listed: []failure{},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			out := filepath.Join(t.TempDir(), "out")

			// Execute
			exit, spy := cli.RunSpied(t.Context(), command(), nil, "", append([]string{"-o", out}, tc.Args...)...)

			// Assert
			if exit != 0 {
				t.Fatalf("want exit 0, got %d (stderr: %s)", exit, spy.Stderr.String())
			}
			if diff := cmp.Diff(tc.Stderr, spy.Stderr.String()); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(tc.Listed, written(t, spy.Stdout.String())); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncWritesAtMostCountFilesATrace(t *testing.T) {
	// Setup
	choice := filepath.Join("testdata", "choice.puml")
	empty := filepath.Join("testdata", "empty.json")

	// Execute
	exit, spy := cli.RunSpied(t.Context(), command(), nil, "", "-o", filepath.Join(t.TempDir(), "out"), "-count", "1", choice, empty, empty)

	// Assert
	if exit != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exit, spy.Stderr.String())
	}
	want := []failure{
		{"t000001.json", []string{}, []tracechk.Refusal{{After: 0, Events: []string{"a", "✓"}}}},
		{"t000002.json", []string{}, []tracechk.Refusal{{After: 0, Events: []string{"a", "✓"}}}},
	}
	if diff := cmp.Diff(want, written(t, spy.Stdout.String())); diff != "" {
		t.Error(diff)
	}
	says := empty + ": the bound of 1 cut short the sets after the trace\n"
	if diff := cmp.Diff(says+says, spy.Stderr.String()); diff != "" {
		t.Error(diff)
	}
}

func TestNewMainFuncRefusesATraceItCannotTake(t *testing.T) {
	choice := filepath.Join("testdata", "choice.puml")
	testCases := map[string]struct {
		Trace string
		Says  string
	}{
		"a trace stating refusals": {
			Trace: filepath.Join("testdata", "refused.json"),
			Says:  "states refusals",
		},
		"no trace even with every guard true": {
			Trace: filepath.Join("testdata", "ab.json"),
			Says:  "not a trace even with every guard true",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			out := filepath.Join(t.TempDir(), "out")

			// Execute
			exit, spy := cli.RunSpied(t.Context(), command(), nil, "", "-o", out, choice, filepath.Join("testdata", "empty.json"), tc.Trace)

			// Assert
			if exit != 1 || !strings.Contains(spy.Stderr.String(), tc.Trace) || !strings.Contains(spy.Stderr.String(), tc.Says) {
				t.Errorf("want exit 1 naming %s and saying %q, got %d (stderr: %s)", tc.Trace, tc.Says, exit, spy.Stderr.String())
			}
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Errorf("want nothing written, got %v", err)
			}
		})
	}
}

func TestNewMainFuncRefusesADirectoryNotEmpty(t *testing.T) {
	// Setup
	out := t.TempDir()
	if err := os.WriteFile(filepath.Join(out, "x"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	exit, spy := cli.RunSpied(t.Context(), command(), nil, "", "-o", out, filepath.Join("testdata", "choice.puml"), filepath.Join("testdata", "empty.json"))

	// Assert
	if exit != 1 || !strings.Contains(spy.Stderr.String(), "not empty") {
		t.Errorf("want exit 1 saying the directory is not empty, got %d (stderr: %s)", exit, spy.Stderr.String())
	}
}

func TestNewMainFuncStopsQuietlyWhenStdoutIsClosed(t *testing.T) {
	// Setup
	out := t.TempDir()
	spy := cli.SpyProcInout()
	inout := spy.New(t.Context())
	inout.Stdout = cli.StubStdout(&cli.ClosedAfter{N: 1})

	// Execute
	exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())([]string{"-o", out, filepath.Join("testdata", "choice.puml"), filepath.Join("testdata", "empty.json")}, inout)

	// Assert
	if exit != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exit, spy.Stderr.String())
	}
	if entries, _ := os.ReadDir(out); len(entries) != 1 {
		t.Errorf("want the writing stopped at the file it could not list, got %d files", len(entries))
	}
}

func TestNewMainFuncVersion(t *testing.T) {
	// Execute
	exit, spy := cli.RunSpied(t.Context(), command(), nil, "", "-v")

	// Assert
	if exit != 0 {
		t.Errorf("want 0, got %d", exit)
	}
	if diff := cmp.Diff(version.Version+"\n", spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}

// command is the command under test.
func command() cli.CommandFunc { return tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc()) }
