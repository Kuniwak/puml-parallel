package csdftracechkcmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// shared is the path of a file in the test data csdftracechk shares with
// csdffailurechk.
func shared(name string) string { return filepath.Join("..", "..", "tracechkcli", "testdata", name) }

func TestNewMainFunc(t *testing.T) {
	type testCase struct {
		Args          []string
		WantExit      int
		WantStdout    []string // substrings
		WantStderr    []string // substrings
		NotWantStderr []string // substrings
	}

	diagram := shared("a.puml")
	forked := shared("forked.puml")
	pq := filepath.Join("testdata", "pq.json")

	testCases := map[string]testCase{
		"-h states the usage with -require": {
			Args:       []string{"-h"},
			WantExit:   0,
			WantStderr: []string{"Usage: csdftracechk", "-require no-internal-refusal requires"},
		},
		"a trace stating refusals is refused, pointing to csdffailurechk": {
			Args:       []string{diagram, shared("ok.json"), shared("refused.json")},
			WantExit:   1,
			WantStderr: []string{shared("refused.json"), "csdffailurechk"},
		},
		"a trace converted from a TSV of an empty refuse column, of no refusal, is taken": {
			Args:     []string{diagram, filepath.Join("testdata", "emptyrefuse.json")},
			WantExit: 0,
		},
		"a trace one nondeterministic branch performs is accepted by default": {
			Args:       []string{forked, pq},
			WantExit:   0,
			WantStdout: []string{": ACCEPTED when every guard is true", "### Run 1"},
		},
		"a trace no run performs fails with a violation not mentioning refusals": {
			Args:          []string{diagram, shared("ng.json")},
			WantExit:      1,
			WantStderr:    []string{"some trace is not a trace of the diagram even with every guard true"},
			NotWantStderr: []string{"refus"},
		},
		"-require no-internal-refusal fails when a branch with no clause refuses the next event": {
			Args:       []string{"-require", "no-internal-refusal", forked, pq},
			WantExit:   1,
			WantStdout: []string{": REQUIREMENT FAILS", "by internal choice"},
			WantStderr: []string{"by internal choice", "no-internal-refusal fails"},
		},
		"-require no-internal-refusal exits 0 with the obligations when a refusal depends on the clauses": {
			Args:       []string{"-require", "no-internal-refusal", filepath.Join("testdata", "guardedfork.puml"), pq},
			WantExit:   0,
			WantStdout: []string{": REFUSAL POSSIBLE when every guard is true", `Obligation: ∀ n@0. ¬("$_0 = 0"(n@0) ∧ "$_0 = 0"(n@0))`, "## Prompt"},
		},
		"-require no-internal-refusal exits 0 with the obligations of an accepted trace": {
			Args:       []string{"-require", "no-internal-refusal", diagram, shared("ok.json")},
			WantExit:   0,
			WantStdout: []string{": ACCEPTED when every guard is true", "## Event 2: `reset` after `insert?coin`", "Obligation: ", "## Prompt"},
		},
		"-expect absent with -require no-internal-refusal is refused naming both": {
			Args:       []string{"-require", "no-internal-refusal", "-expect", "absent", forked, pq},
			WantExit:   1,
			WantStderr: []string{"-expect absent", "-require no-internal-refusal"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			spy := gluetest.Spy(glueEnv)

			// Act
			exitStatus := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(testCase.Args, spy.New(t.Context()))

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
			for _, notWant := range testCase.NotWantStderr {
				if strings.Contains(spy.Stderr.String(), notWant) {
					t.Errorf("stderr has %q\n%s", notWant, spy.Stderr.String())
				}
			}
		})
	}
}
