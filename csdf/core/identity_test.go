package core_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
)

func TestIdentityIsWhatAnOmittedNextStatePostKeeps(t *testing.T) {
	post, err := clause.Parse("[{'n': $n + 1}]")
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		mode    core.PostMode
		edge    core.Edge
		want    []string
		wantErr string
	}{
		"an omitted post, the variables of the target": {mode: core.PostModeNextStateFunc, edge: core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}}, want: []string{"n"}},
		"a post written, none":                         {mode: core.PostModeNextStateFunc, edge: core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}, Post: post}},
		"posts of predicates, none":                    {mode: core.PostModePredicate, edge: core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}}},
		"a variable the source does not hold, refused": {mode: core.PostModeNextStateFunc, edge: core.Edge{Src: "b", Dst: "c", Event: core.Event{Channel: "go"}}, wantErr: "b --> c : go: an omitted post keeps the variables of the target, and c holds m, which b does not"},
		"a sent field naming no variable, refused":     {mode: core.PostModeNextStateFunc, edge: core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: "out", Fields: []core.Field{{Send: true, Name: "x"}}}}, wantErr: "a --> b : out!x: an omitted post gives no sent field, and x names no state variable"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := &core.Diagram{PostMode: tt.mode, Vars: map[string][]string{"a": {"n"}, "b": {"n"}, "c": {"n", "m"}}}

			// Execute
			got, err := d.Identity(tt.edge)

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("Identity() error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("Identity() (-want +got):\n%s", d)
			}
		})
	}
}

func TestCheckInitPostRefusesAnOmittedStartPostGivingNoValue(t *testing.T) {
	tests := map[string]struct {
		mode    core.PostMode
		init    string
		wantErr string
	}{
		"a target of no variable":    {mode: core.PostModeNextStateFunc, init: "empty"},
		"posts of predicates":        {mode: core.PostModePredicate, init: "a"},
		"a target holding variables": {mode: core.PostModeNextStateFunc, init: "a", wantErr: "the start edge to a: an omitted post keeps nothing at the start, and a holds n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := &core.Diagram{PostMode: tt.mode, Init: tt.init, Vars: map[string][]string{"a": {"n"}}}

			// Execute
			err := d.CheckInitPost()

			// Assert
			if (err == nil) != (tt.wantErr == "") || (err != nil && !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("CheckInitPost() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}
