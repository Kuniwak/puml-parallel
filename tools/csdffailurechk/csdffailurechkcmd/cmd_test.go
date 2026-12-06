package csdffailurechkcmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFunc(t *testing.T) {
	type testCase struct {
		Args       []string
		WantExit   int
		WantStdout []string // substrings
		WantStderr []string // substrings
	}

	diagram := filepath.Join("testdata", "a.puml")
	forked := filepath.Join("testdata", "forked.puml")
	guarded := filepath.Join("testdata", "guarded.puml")
	refused := filepath.Join("testdata", "refused.tsv")
	ok := filepath.Join("testdata", "ok.tsv")

	testCases := map[string]testCase{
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
			WantStderr: []string{"refusal"},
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
			WantStderr: []string{"present"},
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
		"a malformed trace is an error naming the file": {
			Args:       []string{diagram, diagram},
			WantExit:   1,
			WantStderr: []string{"a.puml"},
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

func TestNewParseOptionsFuncNG(t *testing.T) {
	puml := filepath.Join("testdata", "a.puml")
	refused := filepath.Join("testdata", "refused.tsv")
	testCases := map[string][]string{
		"no arguments":                      {},
		"diagram without trace":             {puml},
		"unknown expectation":               {"-expect", "bogus", puml, refused},
		"-require, which is csdftracechk's": {"-require", "no-internal-refusal", puml, refused},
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

func TestNewMainFuncVersion(t *testing.T) {
	// Arrange
	spy := cli.SpyProcInout()

	// Act
	exitStatus := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())([]string{"-v"}, spy.New())

	// Assert
	if exitStatus != 0 {
		t.Errorf("want 0, got %d", exitStatus)
	}
	if diff := cmp.Diff(version.Version+"\n", spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}
