package csdffailurechkcmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

// shared is the path of a file in the test data csdffailurechk shares with
// csdftracechk.
func shared(name string) string { return filepath.Join("..", "..", "tracechkcli", "testdata", name) }

func TestNewMainFunc(t *testing.T) {
	type testCase struct {
		Args       []string
		WantExit   int
		WantStdout []string // substrings
		WantStderr []string // substrings
	}

	diagram := shared("a.puml")
	forked := shared("forked.puml")
	guarded := shared("guarded.puml")
	refused := shared("refused.tsv")
	ok := shared("ok.tsv")

	testCases := map[string]testCase{
		"-h states the usage": {
			Args:       []string{"-h"},
			WantExit:   0,
			WantStderr: []string{"Usage: csdffailurechk"},
		},
		"failures the diagram has exit 0 with an obligation for each": {
			Args:     []string{diagram, refused},
			WantExit: 0,
			WantStdout: []string{
				": ACCEPTED",
				"## Refusal 1: `reset` after the empty prefix",
				"## Refusal 2: `insert?coin` after `insert?coin`",
			},
		},
		"each refusal is a failure of its own, made along any run": {
			Args:       []string{forked, filepath.Join("testdata", "pq.tsv")},
			WantExit:   0,
			WantStdout: []string{": ACCEPTED", "## Refusal 1: `q` after `p`", "## Refusal 2: `p`, `q` after `p`, `q`"},
		},
		"a refusal the diagram cannot make whatever its guards exits 1 and says where": {
			Args:       []string{diagram, filepath.Join("testdata", "unrefused.tsv")},
			WantExit:   1,
			WantStdout: []string{": REJECTED", "Each has a `tau` edge or an edge for some of `reset` with no guard"},
			WantStderr: []string{"states a refusal the diagram cannot make"},
		},
		"a trace no run performs exits 1": {
			Args:       []string{forked, filepath.Join("testdata", "unperformed.tsv")},
			WantExit:   1,
			WantStdout: []string{": REJECTED", "so no run of the diagram performs the trace"},
		},
		"a refusal only guarded edges block is not shown, and exits 0": {
			Args:       []string{guarded, filepath.Join("testdata", "notshown.tsv")},
			WantExit:   0,
			WantStdout: []string{": REFUSAL NOT SHOWN when every guard is true", "## Refusal 1: `go` after the empty prefix: NOT SHOWN"},
		},
		"-expect absent exits 1 when the failures are present whatever the clauses": {
			Args:       []string{"-expect", "absent", forked, filepath.Join("testdata", "pq.tsv")},
			WantExit:   1,
			WantStdout: []string{": PRESENT\n"},
			WantStderr: []string{"with its refusals, is present in the diagram whatever its clauses"},
		},
		"-expect absent exits 0 when a refusal is not shown": {
			Args:       []string{"-expect", "absent", guarded, filepath.Join("testdata", "notshown.tsv")},
			WantExit:   0,
			WantStdout: []string{": REFUSAL NOT SHOWN when every guard is true", "Absent iff: "},
		},
		"-expect absent exits 0 when a refusal cannot be made": {
			Args:       []string{"-expect", "absent", diagram, filepath.Join("testdata", "unrefused.tsv")},
			WantExit:   0,
			WantStdout: []string{": ABSENT"},
		},
		"a trace stating no refusal is refused, pointing to csdftracechk": {
			Args:       []string{diagram, refused, ok},
			WantExit:   1,
			WantStderr: []string{ok, "csdftracechk"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			spy := cli.SpyProcInout()

			// Act
			exitStatus := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(testCase.Args, spy.New())

			// Assert
			if exitStatus != testCase.WantExit {
				t.Fatalf("want exit %d, got %d (stdout: %s; stderr: %s)", testCase.WantExit, exitStatus, spy.Stdout.String(), spy.Stderr.String())
			}
			for _, want := range testCase.WantStdout {
				if !strings.Contains(spy.Stdout.String(), want) {
					t.Errorf("stdout missing %q\n%s", want, spy.Stdout.String())
				}
			}
			for _, want := range testCase.WantStderr {
				if !strings.Contains(spy.Stderr.String(), want) {
					t.Errorf("stderr missing %q\n%s", want, spy.Stderr.String())
				}
			}
		})
	}
}

func TestNewParseOptionsFuncMode(t *testing.T) {
	testCases := map[string]struct {
		Flags []string
		Want  tracechk.Mode
	}{
		"present by default, under the may reading": {
			Want: newMode(t, tracechk.ReadingMay, tracechk.ExpectPresent),
		},
		"-expect absent": {
			Flags: []string{"-expect", "absent"},
			Want:  newMode(t, tracechk.ReadingMay, tracechk.ExpectAbsent),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			spy := cli.SpyProcInout()

			// Act
			opts, err := NewParseOptionsFunc()(append(tc.Flags, shared("a.puml"), shared("refused.tsv")), spy.New())

			// Assert
			if err != nil {
				t.Fatalf("want nil, got %#v (stderr: %s)", err, spy.Stderr.String())
			}
			if diff := cmp.Diff(tc.Want, opts.Mode); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewParseOptionsFuncNG(t *testing.T) {
	testCases := map[string][]string{
		"-require, which is csdftracechk's": {"-require", "no-internal-refusal", shared("a.puml"), shared("refused.tsv")},
	}
	for name, args := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			spy := cli.SpyProcInout()

			// Act
			opts, err := NewParseOptionsFunc()(args, spy.New())

			// Assert
			if err == nil {
				t.Errorf("want an error, got %#v", opts)
			}
		})
	}
}

func newMode(t *testing.T, r tracechk.Reading, e tracechk.Expect) tracechk.Mode {
	t.Helper()
	m, err := tracechk.NewMode(r, e)
	if err != nil {
		t.Fatal(err)
	}
	return m
}
