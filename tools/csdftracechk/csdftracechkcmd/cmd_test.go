package csdftracechkcmd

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
	ok := filepath.Join("testdata", "ok.tsv")
	ng := filepath.Join("testdata", "ng.tsv")
	stripped := filepath.Join("testdata", "stripped.tsv")
	refused := filepath.Join("testdata", "refused.tsv")
	unrefused := filepath.Join("testdata", "unrefused.tsv")

	testCases := map[string]testCase{
		"an accepted trace exits 0 with the obligations": {
			Args:     []string{diagram, ok},
			WantExit: 0,
			WantStdout: []string{
				"# " + ok + ": ACCEPTED",
				"$coins' holds only $coin",
				`Obligation: ∃ coin coins'. "$_0 holds only $_1"(coins', coin)`,
				"## Prompt",
			},
		},
		"a rejected trace exits 1 and says where": {
			Args:     []string{diagram, ng},
			WantExit: 1,
			WantStdout: []string{
				": REJECTED",
				"After the empty prefix (0 of 1 events) the diagram may be in a.",
				"a is stable and has no edge for `reset`",
				"visible events enabled at the refusing states: `insert?coin`",
			},
		},
		"every trace is reported and any rejection fails the run": {
			Args:       []string{diagram, ok, ng},
			WantExit:   1,
			WantStdout: []string{": ACCEPTED", ": REJECTED"},
		},
		"a trace whose refusals the diagram makes exits 0 with an obligation for each": {
			Args:     []string{diagram, refused},
			WantExit: 0,
			WantStdout: []string{
				": ACCEPTED",
				"## Refusal 1: `reset` after the empty prefix",
				"## Refusal 2: `insert?coin` after `insert?coin`",
			},
		},
		"a refusal the diagram cannot make with every guard true exits 1 and says where": {
			Args:     []string{diagram, unrefused},
			WantExit: 1,
			WantStdout: []string{
				": REJECTED",
				"Each has a `tau` edge or an edge for some of `reset` with no guard",
			},
			WantStderr: []string{"refusal"},
		},
		"a refusal only guarded edges block is not shown, and exits 0": {
			Args:       []string{filepath.Join("testdata", "guarded.puml"), filepath.Join("testdata", "notshown.tsv")},
			WantExit:   0,
			WantStdout: []string{": REFUSAL NOT SHOWN when every guard is true", "## Refusal 1: `go` after the empty prefix: NOT SHOWN"},
		},
		"-match prefix accepts a trace stripped of its parameters": {
			Args:     []string{"-match", "prefix", diagram, stripped},
			WantExit: 0,
		},
		"-match exact rejects a trace stripped of its parameters": {
			Args:     []string{diagram, stripped},
			WantExit: 1,
		},
		"-reading may accepts a trace one nondeterministic branch performs": {
			Args:       []string{"-reading", "may", filepath.Join("testdata", "forked.puml"), filepath.Join("testdata", "pq.tsv")},
			WantExit:   0,
			WantStdout: []string{": ACCEPTED when every guard is true", "### Run 1"},
		},
		"-reading must rejects a trace one nondeterministic branch refuses": {
			Args:     []string{filepath.Join("testdata", "forked.puml"), filepath.Join("testdata", "pq.tsv")},
			WantExit: 1,
		},
		"-reading may rejects a trace no run performs": {
			Args:       []string{"-reading", "may", filepath.Join("testdata", "forked.puml"), filepath.Join("testdata", "q.tsv")},
			WantExit:   1,
			WantStdout: []string{": REJECTED", "so no run of the diagram performs the trace"},
		},
		"-expect absent exits 0 when no run performs the trace": {
			Args:       []string{"-reading", "may", "-expect", "absent", filepath.Join("testdata", "forked.puml"), filepath.Join("testdata", "q.tsv")},
			WantExit:   0,
			WantStdout: []string{": ABSENT"},
		},
		"-expect absent exits 1 when some trace is present whatever the clauses": {
			Args:       []string{"-reading", "may", "-expect", "absent", filepath.Join("testdata", "forked.puml"), filepath.Join("testdata", "q.tsv"), filepath.Join("testdata", "pq.tsv")},
			WantExit:   1,
			WantStdout: []string{": ABSENT", ": PRESENT\n", "every obligation above holds whatever the clauses"},
			WantStderr: []string{"present"},
		},
		"-expect absent exits 0 when a trace is present only if its clauses hold": {
			Args:       []string{"-reading", "may", "-expect", "absent", filepath.Join("testdata", "guarded.puml"), filepath.Join("testdata", "go.tsv")},
			WantExit:   0,
			WantStdout: []string{": PRESENT when every guard is true", "Absent iff: "},
		},
		"-expect absent exits 0 when a refusal is not shown": {
			Args:       []string{"-reading", "may", "-expect", "absent", filepath.Join("testdata", "guarded.puml"), filepath.Join("testdata", "notshown.tsv")},
			WantExit:   0,
			WantStdout: []string{": REFUSAL NOT SHOWN when every guard is true", "## Absence"},
		},
		"-expect absent under the must reading is refused": {
			Args:       []string{"-expect", "absent", filepath.Join("testdata", "forked.puml"), filepath.Join("testdata", "q.tsv")},
			WantExit:   1,
			WantStderr: []string{"-reading may"},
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
