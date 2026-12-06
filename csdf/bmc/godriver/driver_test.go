package godriver

import (
	"bytes"
	"fmt"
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

func TestMainReportsWhatItFindsAsCsdfirbmcJSONDoes(t *testing.T) {
	leaf := func(state, e0, e1 string) string {
		return fmt.Sprintf(`{"at": {"state": %q, "values": []}, "trace": [%q, %q]}`, state, e0, e1)
	}
	leaves := leaf("r.0.0", "e0", "e0") + ", " + leaf("r.0.1", "e0", "e1") + ", " + leaf("r.1.0", "e1", "e0") + ", " + leaf("r.1.1", "e1", "e1")
	tests := map[string]struct {
		args       []string
		model      model.Model
		needs      model.Needs
		wantStatus int
		want       string
	}{
		"a deadlock": {model: modeltest.Chain(2), wantStatus: 1,
			want: reportOf(2, false, 100000, `{"at": {"state": "s1", "values": []}, "trace": ["e0"]}`, "", "")},
		"a state with ✓, no deadlock": {model: modeltest.Chain(2).EndingAt("s1"), wantStatus: 0,
			want: reportOf(2, false, 100000, "", "", "")},
		"the states up to the bound": {args: []string{"--max-states", "2"}, model: modeltest.Chain(2).EndingAt("s1"), wantStatus: 0,
			want: reportOf(2, false, 2, "", "", "")},
		"the states beyond the bound left out": {args: []string{"--max-states", "3"}, model: modeltest.Chain(10), wantStatus: 0,
			want: reportOf(3, true, 3, "", "", "")},
		"an invariant broken": {model: modeltest.Checked{Graph: modeltest.Chain(2).EndingAt("s1"), ByControl: map[string][]string{"s0": {"p"}}}, needs: model.Needs{Invariants: true}, wantStatus: 1,
			want: reportOf(2, false, 100000, "", "", `{"invariant": "p", "at": {"state": "s0", "values": []}, "trace": []}`)},
		"a bound told from a deadlock by a value beyond the sample": {model: modeltest.Sampled{Graph: modeltest.Chain(2), ByControl: map[string]string{"s1": "e(x=9)"}}, needs: model.Needs{BeyondSample: true}, wantStatus: 0,
			want: reportOf(2, false, 100000, "", `{"witness": "e(x=9)", "at": {"state": "s1", "values": []}, "trace": ["e0"]}`, "")},
		"the model in which the environment has the values --env gives": {args: []string{"--env", "open=true"},
			model: modeltest.Gated{Graph: modeltest.Chain(1), Open: map[bool]*modeltest.Graph{false: modeltest.Chain(2).EndingAt("s1"), true: modeltest.Chain(2)}},
			needs: model.Needs{Declared: []string{"open"}, LeftToEnv: []string{"open"}}, wantStatus: 1,
			want: reportOf(2, false, 100000, `{"at": {"state": "s1", "values": []}, "trace": ["e0"]}`, "", "")},
		"a tree, one job": {model: modeltest.Tree(2, 2), wantStatus: 1,
			want: reportOf(7, false, 100000, leaves, "", "")},
		"a tree, alike with four jobs": {args: []string{"--jobs", "4"}, model: modeltest.Tree(2, 2), wantStatus: 1,
			want: reportOf(7, false, 100000, leaves, "", "")},
		"what a pass removed": {model: modeltest.Reduced{Graph: modeltest.Chain(2).EndingAt("s1"), ByPass: map[string][]string{"csdfircone": {"k"}}}, wantStatus: 0,
			want: strings.Replace(reportOf(2, false, 100000, "", "", ""), `"left_out": []`, `"left_out": [], "removed": {"csdfircone": ["k"]}`, 1)},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, stdout, stderr := run(tc.args, tc.model, tc.needs)

			// Verify
			if status != tc.wantStatus {
				t.Errorf("status = %d, want %d; stderr %q", status, tc.wantStatus, stderr)
			}
			if diff := cmp.Diff(tc.want, stdout); diff != "" {
				t.Errorf("report (-want +got):\n%s", diff)
			}
		})
	}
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
