package gocheck

import (
	"bytes"
	"testing"

	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/value"
)

func aResult() *explore.Result {
	at := func(n int64, trace ...string) explore.Finding {
		return explore.Finding{State: "printing", Values: []*value.Value{value.Int(n), value.String("x")}, Ghosts: []*value.Value{value.Int(0), value.Int(n)}, Trace: trace}
	}
	return &explore.Result{
		States:     12,
		Deadlocks:  []explore.Finding{at(1, "印刷(枚数=2)", "再試行"), at(2, "印刷(枚数=3)", "再試行")},
		Violations: []explore.Violation{{Invariant: "small", Finding: at(3, "補充(補充数=1)")}},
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
		`"reductions": []}` + "\n"
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
}
