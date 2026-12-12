package csdftracesampcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracechk/csdftracechkcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

// fixedSeed is the seed drawn when -seed is absent.
func fixedSeed() int64 { return 42 }

// sample is a trace JSON written: its name and its events.
type sample struct {
	Name   string
	Events []string
}

// written are the trace JSONs the trace list stdout lists, read back.
func written(t *testing.T, stdout string) []sample {
	t.Helper()
	traces, err := tracechk.ReadTraceFiles(strings.NewReader(stdout))
	if err != nil {
		t.Fatal(err)
	}
	got := []sample{}
	for _, tr := range traces {
		got = append(got, sample{Name: filepath.Base(tr.Name), Events: tr.Events})
	}
	return got
}

func TestNewMainFuncWritesASampleATraceJSON(t *testing.T) {
	puml := filepath.Join("testdata", "a.puml")
	testCases := map[string]struct {
		Args []string
		Want []sample
	}{
		"every trace up to the depth, the empty one first": {
			Args: []string{"-depth", "2", puml},
			Want: []sample{{"t000001.json", []string{}}, {"t000002.json", []string{"insert?coin"}}, {"t000003.json", []string{"insert?coin", "reset"}}},
		},
		"at most -count samples": {
			Args: []string{"-depth", "2", "-count", "2", puml},
			Want: []sample{{"t000001.json", []string{}}, {"t000002.json", []string{"insert?coin"}}},
		},
		"a random walk's trace once however often it is walked": {
			Args: []string{"-strategy", "random", "-depth", "3", "-count", "5", "-seed", "1", puml},
			Want: []sample{{"t000001.json", []string{"insert?coin", "reset", "insert?coin"}}},
		},
		"the minimal non-traces after the samples": {
			Args: []string{"-depth", "2", "-complement", "-alphabet", "reset", puml},
			Want: []sample{{"t000001.json", []string{"reset"}}, {"t000002.json", []string{"insert?coin", "reset", "reset"}}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			out := filepath.Join(t.TempDir(), "new", "out")

			// Execute
			exit, spy := cli.RunSpied(t.Context(), command(), glueEnv, "", append([]string{"-o", out}, tc.Args...)...)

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

func TestNewMainFuncRefusesADirectoryNotEmpty(t *testing.T) {
	// Setup
	out := t.TempDir()
	if err := os.WriteFile(filepath.Join(out, "x"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	exit, spy := cli.RunSpied(t.Context(), command(), glueEnv, "", "-o", out, filepath.Join("testdata", "a.puml"))

	// Assert
	if exit != 1 || !strings.Contains(spy.Stderr.String(), "not empty") {
		t.Errorf("want exit 1 saying the directory is not empty, got %d (stderr: %s)", exit, spy.Stderr.String())
	}
}

func TestNewMainFuncSaysTheSeedItDraws(t *testing.T) {
	// Execute
	exit, spy := cli.RunSpied(t.Context(), command(), glueEnv, "", "-o", t.TempDir(), "-strategy", "random", filepath.Join("testdata", "a.puml"))

	// Assert
	if exit != 0 || spy.Stderr.String() != "seed: 42\n" {
		t.Errorf("want exit 0 saying the seed, got %d (stderr: %q)", exit, spy.Stderr.String())
	}
}

func TestNewMainFuncStopsQuietlyWhenStdoutIsClosed(t *testing.T) {
	// Setup
	out := t.TempDir()
	spy := gluetest.Spy(glueEnv)
	inout := spy.New(t.Context())
	inout.Stdout = cli.StubStdout(&cli.ClosedAfter{N: 2})

	// Execute
	exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc(fixedSeed))([]string{"-o", out, filepath.Join("testdata", "a.puml")}, inout)

	// Assert
	if exit != 0 {
		t.Fatalf("want exit 0, got %d (stderr: %s)", exit, spy.Stderr.String())
	}
	if entries, _ := os.ReadDir(out); len(entries) != 2 {
		t.Errorf("want the walk stopped at the sample it could not list, got %d files", len(entries))
	}
}

func TestNewMainFuncWritesWhatCsdftracechkReads(t *testing.T) {
	// Setup
	puml := filepath.Join("testdata", "a.puml")
	_, samp := cli.RunSpied(t.Context(), command(), glueEnv, "", "-o", filepath.Join(t.TempDir(), "t"), "-depth", "4", puml)
	chk := gluetest.Spy(glueEnv)
	chk.Stdin = strings.NewReader(samp.Stdout.String())

	// Execute
	exit := tools.NewCommandFunc(csdftracechkcmd.NewParseOptionsFunc(), csdftracechkcmd.NewMainFunc())([]string{"-traces", "-", puml}, chk.New(t.Context()))

	// Assert
	if exit != 0 {
		t.Errorf("want every sample accepted, got exit %d\n%s%s", exit, chk.Stdout.String(), chk.Stderr.String())
	}
}

func TestNewMainFuncVersion(t *testing.T) {
	// Execute
	exit, spy := cli.RunSpied(t.Context(), command(), glueEnv, "", "-v")

	// Assert
	if exit != 0 {
		t.Errorf("want 0, got %d", exit)
	}
	if diff := cmp.Diff(version.Version+"\n", spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}

// command is the command under test.
func command() cli.CommandFunc {
	return tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc(fixedSeed))
}
