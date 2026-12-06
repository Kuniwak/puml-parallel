package godriver

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
	"github.com/google/go-cmp/cmp"
)

func run(args []string, m model.Model, needs model.Needs) (int, string, string) {
	var stdout, stderr bytes.Buffer
	status := Main(args, &stdout, &stderr, m, needs)
	return status, stdout.String(), stderr.String()
}

// reportOf is csdfirbmc's JSON report of the findings given, of no ghost.
func reportOf(states int, truncated bool, bound int, deadlocks, boundReached, violations string) string {
	return fmt.Sprintf(`{"states": %d, "truncated": %t, "bound": %d, "deadlocks": [%s], "bound_reached": [%s], "violations": [%s], "left_out": [], "reductions": []}`+"\n",
		states, truncated, bound, deadlocks, boundReached, violations)
}

func TestMainSelectsTheWitnessSearchByWitnessInAnyFormBeforeTheEndOfTheOptions(t *testing.T) {
	tests := map[string]struct {
		args []string
		want bool
	}{
		"--witness DIR":           {args: []string{"--jobs", "2", "--witness", "w"}, want: true},
		"-witness=DIR":            {args: []string{"-witness=w"}, want: true},
		"no --witness":            {args: []string{"--max-states", "9"}, want: false},
		"--witness after the end": {args: []string{"--", "--witness", "w"}, want: false},
		"an option named alike":   {args: []string{"--witnesses"}, want: false},
		"three dashes":            {args: []string{"---witness", "w"}, want: false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := givesWitness(tc.args)

			// Verify
			if got != tc.want {
				t.Errorf("givesWitness(%q) = %t, want %t", tc.args, got, tc.want)
			}
		})
	}
}

func TestMainReportsWhatTheDriverItsOptionsSelectFindsOrRefusesWhatItCannotDo(t *testing.T) {
	// Setup: a directory not empty, the paths of new ones, and the leaves
	// of a tree as the report writes them.
	full := t.TempDir()
	if err := os.WriteFile(filepath.Join(full, "x"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	fresh := func() string { return filepath.Join(t.TempDir(), "w") }
	chain := modeltest.Chain(2)
	labelled := modeltest.Labelled{Graph: modeltest.Chain(1)}
	witnessed := fresh()
	leaf := func(state, e0, e1 string) string {
		return fmt.Sprintf(`{"at": {"state": %q, "values": []}, "trace": [%q, %q]}`, state, e0, e1)
	}
	leaves := leaf("r.0.0", "e0", "e0") + ", " + leaf("r.0.1", "e0", "e1") + ", " + leaf("r.1.0", "e1", "e0") + ", " + leaf("r.1.1", "e1", "e1")
	tests := map[string]struct {
		args       []string
		model      model.Model
		needs      model.Needs
		wantStatus int
		wantStdout string
		wantStderr string
	}{
		"a deadlock": {model: modeltest.Chain(2), wantStatus: 1,
			wantStdout: reportOf(2, false, 100000, `{"at": {"state": "s1", "values": []}, "trace": ["e0"]}`, "", "")},
		"a state with ✓, no deadlock": {model: modeltest.Chain(2).EndingAt("s1"), wantStatus: 0,
			wantStdout: reportOf(2, false, 100000, "", "", "")},
		"the states up to the bound": {args: []string{"--max-states", "2"}, model: modeltest.Chain(2).EndingAt("s1"), wantStatus: 0,
			wantStdout: reportOf(2, false, 2, "", "", "")},
		"the states beyond the bound left out": {args: []string{"--max-states", "3"}, model: modeltest.Chain(10), wantStatus: 0,
			wantStdout: reportOf(3, true, 3, "", "", "")},
		"an invariant broken": {model: modeltest.Checked{Graph: modeltest.Chain(2).EndingAt("s1"), ByControl: map[string][]string{"s0": {"p"}}}, needs: model.Needs{Invariants: true}, wantStatus: 1,
			wantStdout: reportOf(2, false, 100000, "", "", `{"invariant": "p", "at": {"state": "s0", "values": []}, "trace": []}`)},
		"a bound told from a deadlock by a value beyond the sample": {model: modeltest.Sampled{Graph: modeltest.Chain(2), ByControl: map[string]string{"s1": "e(x=9)"}}, needs: model.Needs{BeyondSample: true}, wantStatus: 0,
			wantStdout: reportOf(2, false, 100000, "", `{"witness": "e(x=9)", "at": {"state": "s1", "values": []}, "trace": ["e0"]}`, "")},
		"the model in which the environment has the values --env gives": {args: []string{"--env", "open=true"},
			model: modeltest.Gated{Graph: modeltest.Chain(1), Open: map[bool]*modeltest.Graph{false: modeltest.Chain(2).EndingAt("s1"), true: modeltest.Chain(2)}},
			needs: model.Needs{Declared: []string{"open"}, LeftToEnv: []string{"open"}}, wantStatus: 1,
			wantStdout: reportOf(2, false, 100000, `{"at": {"state": "s1", "values": []}, "trace": ["e0"]}`, "", "")},
		"a tree, one job": {model: modeltest.Tree(2, 2), wantStatus: 1,
			wantStdout: reportOf(7, false, 100000, leaves, "", "")},
		"a tree, alike with four jobs": {args: []string{"--jobs", "4"}, model: modeltest.Tree(2, 2), wantStatus: 1,
			wantStdout: reportOf(7, false, 100000, leaves, "", "")},
		"what a pass removed": {model: modeltest.Reduced{Graph: modeltest.Chain(2).EndingAt("s1"), ByPass: map[string][]string{"csdfircone": {"k"}}}, wantStatus: 0,
			wantStdout: strings.Replace(reportOf(2, false, 100000, "", "", ""), `"left_out": []`, `"left_out": [], "removed": {"csdfircone": ["k"]}`, 1)},
		"--cone":                              {args: []string{"--cone"}, model: chain, wantStatus: 2, wantStderr: "--cone: the driver takes no cone of influence; remove the variables outside it from the diagram first with csdfircone CHECKS < DIAGRAM.json\n"},
		"--por":                               {args: []string{"--por"}, model: chain, wantStatus: 2, wantStderr: "--por: the driver does not support it yet\n"},
		"--symmetry":                          {args: []string{"--symmetry"}, model: chain, wantStatus: 2, wantStderr: "--symmetry: the driver does not support it yet\n"},
		"--stats":                             {args: []string{"--stats"}, model: chain, wantStatus: 2, wantStderr: "--stats: the driver does not support it yet\n"},
		"--all":                               {args: []string{"--all"}, model: chain, wantStatus: 2, wantStderr: "--all: the driver does not plan to take it\n"},
		"--first":                             {args: []string{"--first"}, model: chain, wantStatus: 2, wantStderr: "--first: the driver does not plan to take it\n"},
		"--avoid":                             {args: []string{"--avoid", "e"}, model: chain, wantStatus: 2, wantStderr: "--avoid: the driver does not plan to take it\n"},
		"--within":                            {args: []string{"--within", "s"}, model: chain, wantStatus: 2, wantStderr: "--within: the driver does not plan to take it\n"},
		"--progress":                          {args: []string{"--progress", "1"}, model: chain, wantStatus: 2, wantStderr: "--progress: the driver does not plan to take it\n"},
		"--checkpoint":                        {args: []string{"--checkpoint", "f"}, model: chain, wantStatus: 2, wantStderr: "--checkpoint: the driver does not plan to take it\n"},
		"--checkpoint-every":                  {args: []string{"--checkpoint-every", "1"}, model: chain, wantStatus: 2, wantStderr: "--checkpoint-every: the driver does not plan to take it\n"},
		"--resume":                            {args: []string{"--resume", "f"}, model: chain, wantStatus: 2, wantStderr: "--resume: the driver does not plan to take it\n"},
		"--random-walk":                       {args: []string{"--random-walk"}, model: chain, wantStatus: 2, wantStderr: "--random-walk: it is the option of another driver, csdfirbmc's random walk, which no Go driver provides; this driver does not take it\n"},
		"--seed":                              {args: []string{"--seed", "1"}, model: chain, wantStatus: 2, wantStderr: "--seed: it is the option of another driver, csdfirbmc's random walk, which no Go driver provides; this driver does not take it\n"},
		"a bound not positive":                {args: []string{"--max-states", "0"}, model: chain, wantStatus: 2, wantStderr: "--max-states 0 is not positive\n"},
		"no jobs":                             {args: []string{"--jobs", "0"}, model: chain, wantStatus: 2, wantStderr: "--jobs 0 is not positive\n"},
		"a diagram":                           {args: []string{"d.json"}, model: chain, wantStatus: 2, wantStderr: "the model carries its diagram; \"d.json\" is not taken\n"},
		"invariants":                          {model: chain, needs: model.Needs{Invariants: true}, wantStatus: 2, wantStderr: "the checks data gives invariants, and the model has no part of the invariants\n"},
		"a sample":                            {model: chain, needs: model.Needs{BeyondSample: true}, wantStatus: 2, wantStderr: "the checks data gives a sample, and the model has no part beyond the sample\n"},
		"a function left to --env":            {args: []string{"--env", "f=true"}, model: chain, needs: model.Needs{Declared: []string{"f"}, LeftToEnv: []string{"f"}}, wantStatus: 2, wantStderr: "the checks data leaves a function of the environment to --env, and the model has no part of the environment\n"},
		"--env giving an undeclared function": {args: []string{"--env", "g=true"}, model: chain, needs: model.Needs{Declared: []string{"f"}}, wantStatus: 2, wantStderr: "the environment gives \"g\", which the checks module's ENVIRONMENT does not declare\n"},
		"a function left to --env it does not give":     {model: chain, needs: model.Needs{Declared: []string{"f"}, LeftToEnv: []string{"f"}}, wantStatus: 2, wantStderr: "nothing decides the environment's functions \"f\"\n"},
		"the witness search into a new directory":       {args: []string{"--witness", witnessed}, model: labelled, wantStatus: 0, wantStdout: "path\n" + filepath.Join(witnessed, "start.tsv") + "\n"},
		"the witness search, no edge labels":            {args: []string{"--witness", fresh()}, model: chain, wantStatus: 2, wantStderr: "--witness: the model has no part of the edge labels\n"},
		"the witness search, a directory not empty":     {args: []string{"--witness", full}, model: labelled, wantStatus: 2, wantStderr: "--witness: " + full + " is not empty; give a directory new or empty\n"},
		"the witness search, no directory":              {args: []string{"--witness", ""}, model: labelled, wantStatus: 2, wantStderr: "--witness: no directory given\n"},
		"the witness search, the report's --json":       {args: []string{"--witness", fresh(), "--json"}, model: labelled, wantStatus: 2, wantStderr: "--json: it is the option of another driver, csdfirbmc's bounded model checker; this driver does not take it\n"},
		"the witness search, the checker's --por":       {args: []string{"--witness", fresh(), "--por"}, model: labelled, wantStatus: 2, wantStderr: "--por: it is the option of another driver, csdfirbmc's bounded model checker; this driver does not take it\n"},
		"the witness search, --first":                   {args: []string{"--witness", fresh(), "--first"}, model: labelled, wantStatus: 2, wantStderr: "--first: the driver does not plan to take it\n"},
		"the witness search, the random walk's --walks": {args: []string{"--witness", fresh(), "--walks", "3"}, model: labelled, wantStatus: 2, wantStderr: "--walks: it is the option of another driver, csdfirbmc's random walk, which no Go driver provides; this driver does not take it\n"},
		"the witness search, --cone":                    {args: []string{"--witness", fresh(), "--cone"}, model: labelled, wantStatus: 2, wantStderr: "--cone: the driver takes no cone of influence; remove the variables outside it from the diagram first with csdfircone CHECKS < DIAGRAM.json\n"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, stdout, stderr := run(tc.args, tc.model, tc.needs)

			// Verify
			if status != tc.wantStatus {
				t.Errorf("status %d, want %d", status, tc.wantStatus)
			}
			if diff := cmp.Diff(tc.wantStdout, stdout); diff != "" {
				t.Errorf("stdout (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.wantStderr, stderr); diff != "" {
				t.Errorf("stderr (-want +got):\n%s", diff)
			}
		})
	}
}
