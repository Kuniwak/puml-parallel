package report

import (
	"bytes"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func aResult() *Result {
	at := func(n int64, trace ...string) Finding {
		return Finding{State: "printing", Values: []*value.Value{value.Int(n), value.String("x")}, Ghosts: []*value.Value{value.Int(0), value.Int(n)}, Trace: trace}
	}
	return &Result{
		States:     12,
		Deadlocks:  []Finding{at(1, "印刷(枚数=2)", "再試行"), at(2, "印刷(枚数=3)", "再試行")},
		Violations: []Violation{{Invariant: "small", Finding: at(3, "補充(補充数=1)")}},
	}
}

func TestWriteTextPrintsTheFindingsByShapeAsCsdfbmcDoes(t *testing.T) {
	tests := map[string]struct {
		all  bool
		want string
	}{
		"by shape": {want: `states: 12
deadlock ×2 at printing after 再試行; first after ['印刷(枚数=2)', '再試行']
invariant 'small' broken at printing [3, 'x'] {'b': 0, 'a': 3} after ['補充(補充数=1)']
`},
		"every finding": {all: true, want: `states: 12
deadlock at printing [1, 'x'] {'b': 0, 'a': 1} after ['印刷(枚数=2)', '再試行']
deadlock at printing [2, 'x'] {'b': 0, 'a': 2} after ['印刷(枚数=3)', '再試行']
invariant 'small' broken at printing [3, 'x'] {'b': 0, 'a': 3} after ['補充(補充数=1)']
`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			WriteText(&out, aResult(), Report{Ghosts: []string{"b", "a"}, All: tc.all})
			if out.String() != tc.want {
				t.Errorf("got\n%s\nwant\n%s", out.String(), tc.want)
			}
		})
	}
}

func TestWriteJSONPrintsWhatCsdfbmcJSONSaysOfTheFindings(t *testing.T) {
	var out bytes.Buffer
	r := aResult()
	r.Deadlocks = r.Deadlocks[:1]
	WriteJSON(&out, r, Report{Ghosts: []string{"b", "a"}, Bound: 100})
	want := `{"states": 12, "truncated": false, "bound": 100, ` +
		`"deadlocks": [{"at": {"state": "printing", "values": [1, "x"], "ghosts": {"b": 0, "a": 1}}, "trace": ["印刷(枚数=2)", "再試行"]}], ` +
		`"bound_reached": [], ` +
		`"violations": [{"invariant": "small", "at": {"state": "printing", "values": [3, "x"], "ghosts": {"b": 0, "a": 3}}, "trace": ["補充(補充数=1)"]}], ` +
		`"left_out": [], "reductions": []}` + "\n"
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
}

func TestTheReportSaysTheReductionsAndWhatTheConeLeftOutAsCsdfbmcDoes(t *testing.T) {
	r := &Result{States: 3, LeftOut: []string{"memo", "note"},
		Deadlocks: []Finding{{State: "open", Values: []*value.Value{value.Int(1), value.LeftOut, value.LeftOut}, Trace: []string{"FILE(id=t1)"}}}}
	rep := Report{Bound: 10, Reductions: []string{"cone", "por"}}
	tests := map[string]struct {
		write func(*bytes.Buffer)
		want  string
	}{
		"text": {write: func(b *bytes.Buffer) { WriteText(b, r, rep) }, want: `states: 3
reduced by --cone, --por: the findings are those of the full walk; the counts and --all list the states of the reduced one
cone of influence leaves out: memo, note
deadlock at open [1, {'left_out': True}, {'left_out': True}] after ['FILE(id=t1)']
`},
		"JSON": {write: func(b *bytes.Buffer) { WriteJSON(b, r, rep) }, want: `{"states": 3, "truncated": false, "bound": 10, ` +
			`"deadlocks": [{"at": {"state": "open", "values": [1, {"left_out": true}, {"left_out": true}]}, "trace": ["FILE(id=t1)"]}], ` +
			`"bound_reached": [], "violations": [], "left_out": ["memo", "note"], "reductions": ["cone", "por"]}` + "\n"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var out bytes.Buffer

			// Execute
			tc.write(&out)

			// Assert
			if out.String() != tc.want {
				t.Errorf("got\n%s\nwant\n%s", out.String(), tc.want)
			}
		})
	}
}

func TestTheReportSaysWhatEachPassRemovedAsCsdfbmcDoes(t *testing.T) {
	r := &Result{States: 2, Removed: map[string][]string{"csdfircone": {"k", "m"}, "other": {}}}
	tests := map[string]struct {
		write func(*bytes.Buffer)
		want  string
	}{
		"text": {write: func(b *bytes.Buffer) { WriteText(b, r, Report{}) }, want: `states: 2
removed by csdfircone, not in the model: k, m
removed by other, not in the model: nothing
`},
		"JSON": {write: func(b *bytes.Buffer) { WriteJSON(b, r, Report{Bound: 10}) }, want: `{"states": 2, "truncated": false, "bound": 10, ` +
			`"deadlocks": [], "bound_reached": [], "violations": [], "left_out": [], "removed": {"csdfircone": ["k", "m"], "other": []}, "reductions": []}` + "\n"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var out bytes.Buffer

			// Execute
			tc.write(&out)

			// Assert
			if out.String() != tc.want {
				t.Errorf("got\n%s\nwant\n%s", out.String(), tc.want)
			}
		})
	}
}

func TestTheReportSaysWhatEachEdgeTookAsCsdfbmcStatsDoes(t *testing.T) {
	tests := map[string]struct {
		write func(*bytes.Buffer, *Result)
		want  string
	}{
		"text": {write: func(b *bytes.Buffer, r *Result) { WriteText(b, r, Report{}) }, want: `states: 3
stats per edge, most valuations checked first:
  [0] a --> b : x (line 3): tried 4, pruned 1 (atom 1), guard evaluated 5, guard held 2, valuations checked 6, successors 2; ranged over their types: ?n, v'
  [1] b --> a : y (line 4): tried 1, pruned 0, guard evaluated 1, guard held 1, valuations checked 1, successors 1
`},
		"json": {write: func(b *bytes.Buffer, r *Result) { WriteJSON(b, r, Report{Bound: 10}) }, want: `{"states": 3, "truncated": false, "bound": 10, "deadlocks": [], "bound_reached": [], "violations": [], "left_out": [], "reductions": [], ` +
			`"stats": [{"edge": "a --> b : x (line 3)", "index": 0, "tried": 4, "pruned": 1, "pruned_by": {"atom": 1}, "guard_evaluated": 5, "guard_held": 2, "checked": 6, "successors": 2, "ranged": ["?n", "v'"]}, ` +
			`{"edge": "b --> a : y (line 4)", "index": 1, "tried": 1, "pruned": 0, "pruned_by": {}, "guard_evaluated": 1, "guard_held": 1, "checked": 1, "successors": 1, "ranged": []}]}` + "\n"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			r := &Result{States: 3, Stats: []EdgeStats{
				{Edge: "a --> b : x (line 3)", Tried: 4, Pruned: 1, PrunedBy: map[string]int{"atom": 1}, GuardEvaluated: 5, GuardHeld: 2, Checked: 6, Successors: 2, Ranged: []string{"?n", "v'"}},
				{Edge: "b --> a : y (line 4)", Index: 1, Tried: 1, GuardEvaluated: 1, GuardHeld: 1, Checked: 1, Successors: 1},
			}}
			var out bytes.Buffer

			// Execute
			tc.write(&out, r)

			// Assert
			if out.String() != tc.want {
				t.Errorf("got\n%s\nwant\n%s", out.String(), tc.want)
			}
		})
	}
}

func TestFoundSaysTheWalkFoundADeadlockOrABrokenInvariant(t *testing.T) {
	tests := map[string]struct {
		result *Result
		want   bool
	}{
		"nothing":               {result: &Result{States: 3}, want: false},
		"a bound reached alone": {result: &Result{BoundReached: []BoundReached{{Witness: "e"}}}, want: false},
		"a deadlock":            {result: &Result{Deadlocks: []Finding{{State: "s"}}}, want: true},
		"an invariant broken":   {result: &Result{Violations: []Violation{{Invariant: "p"}}}, want: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tc.result.Found()

			// Verify
			if got != tc.want {
				t.Errorf("Found() = %t, want %t", got, tc.want)
			}
		})
	}
}
