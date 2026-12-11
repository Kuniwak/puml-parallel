package core_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"

	"github.com/google/go-cmp/cmp"
)

// sameJSON reports the difference between the JSON got and want, compared
// as values.
func sameJSON(t *testing.T, want string, got []byte) string {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	return cmp.Diff(w, g)
}

// sameClause compares clauses up to α-equivalence.
var sameClause = cmp.Comparer(func(a, b clause.And) bool { return clause.AlphaEqual(a, b) })

func TestFormulaDocOf(t *testing.T) {
	tests := map[string]struct {
		text string
		want string
	}{
		"atoms, builtins and ∃": {
			text: "${m[x].stock'} = $stock - $q ∧ @ne(from, to) ∧ @exists(m2 : locations) (@at(m2[x], open))",
			want: `[
{"kind":"atom","pieces":[""," = "," - ",""],"holes":[0,1,2],
 "args":[{"kind":"field","of":{"kind":"index","map":{"kind":"free","name":"m","primed":true},"key":{"kind":"free","name":"x"}},"name":"stock"},{"kind":"free","name":"stock"},{"kind":"free","name":"q"}],
 "text":[""," = "," - ",""],"primed":[true,false,false],"function":"$_0 = $_1 - $_2"},
{"kind":"builtin","op":"ne","args":[{"kind":"free","name":"from"},{"kind":"free","name":"to"}]},
{"kind":"exists","hint":"m2","type":"locations","body":[{"kind":"builtin","op":"at","args":[{"kind":"index","map":{"kind":"bound","index":0},"key":{"kind":"free","name":"x"}}],"state":"open"}]}
]`,
		},
		"an @at over several states": {
			text: "@at(m[x], open, shut)",
			want: `[{"kind":"builtin","op":"at","args":[{"kind":"index","map":{"kind":"free","name":"m"},"key":{"kind":"free","name":"x"}}],"states":["open","shut"]}]`,
		},
		"an atom under a binder": {
			text: "@exists(v : T) ($v > 0)",
			want: `[{"kind":"exists","hint":"v","type":"T","body":[{"kind":"atom","pieces":[""," > 0"],"holes":[0],"args":[{"kind":"bound","index":0}],"text":[""," > 0"],"primed":[false],"function":"$_0 > 0"}]}]`,
		},
		"text after a hole that could continue its name, spaced in the derived text only": {
			text: "$x が多い",
			want: `[{"kind":"atom","pieces":["","が多い"],"holes":[0],"args":[{"kind":"free","name":"x"}],"text":[""," が多い"],"primed":[false],"function":"$_0 が多い"}]`,
		},
		"literals, each its JSON value": {
			text: `@eq(n', 0) ∧ @ne(x, -2.5) ∧ @eq(r, {"b": [1.5, true], "a": "x;y"})`,
			want: `[{"kind":"builtin","op":"eq","args":[{"kind":"free","name":"n","primed":true},{"kind":"lit","value":0}]},
{"kind":"builtin","op":"ne","args":[{"kind":"free","name":"x"},{"kind":"lit","value":-2.5}]},
{"kind":"builtin","op":"eq","args":[{"kind":"free","name":"r"},{"kind":"lit","value":{"a":"x;y","b":[1.5,true]}}]}]`,
		},
		"an input function, its inputs counted from the first of its terms": {
			text: "@inputs(Jobs | n | job, prio)",
			want: `[{"kind":"builtin","op":"inputs","function":"Jobs","inputs":1,"args":[{"kind":"free","name":"n"},{"kind":"free","name":"job"},{"kind":"free","name":"prio"}]}]`,
		},
		"an input function of no input": {
			text: "@inputs(Jobs | | job)",
			want: `[{"kind":"builtin","op":"inputs","function":"Jobs","inputs":0,"args":[{"kind":"free","name":"job"}]}]`,
		},
		"an atom with no hole": {
			text: "a < b",
			want: `[{"kind":"atom","pieces":["a < b"],"holes":[],"args":[],"text":["a < b"],"primed":[],"function":"a < b"}]`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f := coretest.MustParse(t, tt.text)

			// Execute
			docs, err := core.FormulaDocOf(f)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(docs)
			if err != nil {
				t.Fatal(err)
			}
			if d := sameJSON(t, tt.want, got); d != "" {
				t.Errorf("FormulaDocOf mismatch (-want +got):\n%s", d)
			}
		})
	}
}

func TestFormulaDocOfRefuses(t *testing.T) {
	tests := map[string]struct {
		f    clause.And
		want string
	}{
		"an index no binder binds": {
			f:    clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Hole{Term: clause.Bound{Index: 0}}, clause.Text(" > 0")}}}},
			want: "index",
		},
		"a builtin with too few arguments": {
			f:    clause.And{Conjuncts: []clause.Formula{clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "x"}}}}},
			want: "eq",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := core.FormulaDocOf(tt.f)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("FormulaDocOf error = %v, want one mentioning %q", err, tt.want)
			}
		})
	}
}

func TestDocsOfMoreThanOneKindAreNotWritten(t *testing.T) {
	tests := map[string]struct {
		doc  any
		want string
	}{
		"a conjunct of two kinds": {core.FormulaDoc{Builtin: &core.BuiltinDoc{Op: "empty"}, Exists: &core.ExistsDoc{Type: "T"}}, "more than one is set"},
		"a conjunct of no kind":   {core.FormulaDoc{}, "not one is set"},
		"a term of two kinds":     {core.TermDoc{Free: &core.FreeDoc{Name: "x"}, Bound: &core.BoundDoc{}}, "more than one is set"},
		"a term of no kind":       {core.TermDoc{}, "not one is set"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := json.Marshal(tt.doc)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("json.Marshal error = %v, want one saying %q", err, tt.want)
			}
		})
	}
}

// jsonDiagrams are diagrams with the JSON MarshalDiagram writes of them.
func jsonDiagrams(t *testing.T) map[string]struct {
	d    *core.Diagram
	want string
} {
	return map[string]struct {
		d    *core.Diagram
		want string
	}{
		"an edge with its event, guard and post": {
			d: &core.Diagram{PostMode: core.PostModePredicate,
				Name: "D", States: []string{"s0", "s1"}, Vars: map[string][]string{"s1": {"n", "m"}},
				Types:    map[string]types.Type{"n": types.Named("N"), "m": types.MapOf(types.Named("K"), types.Named("V"))},
				Channels: map[string][]types.Type{"c": {types.Named("N"), types.Named("N")}},
				Init:     "s0", InitPost: clause.And{}, InitDrawn: []core.Position{{File: "d.puml", Line: 3}},
				Edges: []core.Edge{{
					Src: "s0", Dst: "s1",
					Event: core.Event{Channel: "c", Fields: []core.Field{{Name: "x"}, {Send: true, Name: "y"}}},
					Guard: coretest.MustParse(t, "$x > 0"), Post: coretest.MustParse(t, "@eq(n', x)"), Drawn: []core.Position{{File: "d.puml", Line: 4}},
				}},
				Assumes: []core.Assumption{{ID: "fair", Text: "いつか完了する"}},
			},
			want: `{
"version": 7, "post_mode": "predicate", "name": "D", "states": ["s0", "s1"], "labels": {}, "vars": {"s0": [], "s1": [{"name": "n", "type": "N"}, {"name": "m", "type": "K ⇸ V"}]},
"channels": {"c": ["N", "N"]},
"init": "s0", "init_post": [], "init_drawn": [{"file": "d.puml", "line": 3}],
"edges": [{"src": "s0", "dst": "s1", "channel": "c",
  "fields": [{"dir": "?", "name": "x"}, {"dir": "!", "name": "y"}], "label": "c?x!y",
  "guard": [{"kind": "atom", "pieces": ["", " > 0"], "holes": [0], "args": [{"kind": "free", "name": "x"}], "text": ["", " > 0"], "primed": [false], "function": "$_0 > 0"}],
  "post": [{"kind": "builtin", "op": "eq", "args": [{"kind": "free", "name": "n", "primed": true}, {"kind": "free", "name": "x"}]}],
  "drawn": [{"file": "d.puml", "line": 4}]}],
"ends": [], "assumes": [{"id": "fair", "text": "いつか完了する"}], "families": []
}`,
		},
		"an edge drawn at several positions": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{}, Init: "s0", InitPost: clause.And{},
				Edges: []core.Edge{{Src: "s0", Dst: "s0", Event: core.Event{Channel: "c"}, Guard: clause.And{}, Post: clause.And{},
					Drawn: []core.Position{{File: "local/a.puml", Line: 5}, {File: "b.puml", Line: 7}}}}},
			want: `{"version": 7, "post_mode": "predicate", "name": "", "states": ["s0"], "labels": {}, "vars": {"s0": []}, "channels": {},
"init": "s0", "init_post": [], "init_drawn": [],
"edges": [{"src": "s0", "dst": "s0", "channel": "c", "fields": [], "label": "c", "guard": [], "post": [],
  "drawn": [{"file": "local/a.puml", "line": 5}, {"file": "b.puml", "line": 7}]}],
"ends": [], "assumes": [], "families": []}`,
		},
		"a diagram's own observation": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"x"}}, Types: map[string]types.Type{"x": types.Named("N")}, Init: "s0", InitPost: clause.And{},
				Observes: &core.Observation{Observables: []core.Observable{{Name: "live", States: []string{"s0"}}, {Name: "x"}}}},
			want: `{"version": 7, "post_mode": "predicate", "name": "", "states": ["s0"], "labels": {}, "vars": {"s0": [{"name": "x", "type": "N"}]}, "channels": {},
"init": "s0", "init_post": [], "init_drawn": [], "edges": [], "ends": [], "assumes": [], "families": [],
"observes": [{"view": "live", "states": ["s0"]}, {"var": "x"}]}`,
		},
		"a start edge with a post": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"m"}}, Types: map[string]types.Type{"m": types.AnyType}, Init: "s0", InitPost: coretest.MustParse(t, "@empty(m')")},
			want: `{"version": 7, "post_mode": "predicate", "name": "", "states": ["s0"], "labels": {}, "vars": {"s0": [{"name": "m", "type": "any"}]}, "channels": {},
"init": "s0", "init_post": [{"kind": "builtin", "op": "empty", "args": [{"kind": "free", "name": "m", "primed": true}]}], "init_drawn": [],
"edges": [], "ends": [], "assumes": [], "families": []}`,
		},
		"a start edge with an ∃": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"n"}}, Types: map[string]types.Type{"n": types.Named("N")}, Init: "s0", InitPost: coretest.MustParse(t, "@exists(v : N) (@eq(n', v))")},
			want: `{"version": 7, "post_mode": "predicate", "name": "", "states": ["s0"], "labels": {}, "vars": {"s0": [{"name": "n", "type": "N"}]}, "channels": {},
"init": "s0", "init_post": [{"kind": "exists", "hint": "v", "type": "N", "body": [{"kind": "builtin", "op": "eq", "args": [{"kind": "free", "name": "n", "primed": true}, {"kind": "bound", "index": 0}]}]}], "init_drawn": [],
"edges": [], "ends": [], "assumes": [], "families": []}`,
		},
		"an end edge": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{}, Init: "s0", InitPost: clause.And{},
				Ends: []core.End{{Src: "s0", Drawn: []core.Position{{File: "d.puml", Line: 7}}}}},
			want: `{"version": 7, "post_mode": "predicate", "name": "", "states": ["s0"], "labels": {}, "vars": {"s0": []}, "channels": {},
"init": "s0", "init_post": [], "init_drawn": [], "edges": [],
"ends": [{"src": "s0", "drawn": [{"file": "d.puml", "line": 7}]}],
"assumes": [], "families": []}`,
		},
		"a promoted diagram with the local states of its family": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"G"}, Vars: map[string][]string{"G": {"m"}}, Types: map[string]types.Type{"m": types.MapOf(types.Named("K"), types.Named("Member"))}, Init: "G", InitPost: clause.And{},
				Families: []core.FamilyStates{{Map: "m", Key: "k", KeyType: types.Named("K"), Init: "none", States: []string{"none", "open"}, Vars: map[string][]string{"open": {"cnt"}}, Types: map[string]types.Type{"cnt": types.Named("N")}}}},
			want: `{"version": 7, "post_mode": "predicate", "name": "", "states": ["G"], "labels": {}, "vars": {"G": [{"name": "m", "type": "K ⇸ Member"}]}, "channels": {},
"init": "G", "init_post": [], "init_drawn": [], "edges": [], "ends": [], "assumes": [],
"families": [{"map": "m", "key": "k", "key_type": "K", "init": "none", "states": ["none", "open"], "vars": {"none": [], "open": [{"name": "cnt", "type": "N"}]}, "blocks": {}, "labels": {}}]}`,
		},
		"a promoted diagram whose family has its blocks and labels": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"G"}, Vars: map[string][]string{"G": {"m"}}, Types: map[string]types.Type{"m": types.MapOf(types.Named("K"), types.Named("Member"))}, Init: "G", InitPost: clause.And{},
				Families: []core.FamilyStates{{Map: "m", Key: "k", KeyType: types.Named("K"), Init: "none", States: []string{"none", "open"}, Vars: map[string][]string{}, Types: map[string]types.Type{},
					Blocks: map[string]string{"G": "GM"}, Labels: map[string]string{"open": "開いている"}}}},
			want: `{"version": 7, "post_mode": "predicate", "name": "", "states": ["G"], "labels": {}, "vars": {"G": [{"name": "m", "type": "K ⇸ Member"}]}, "channels": {},
"init": "G", "init_post": [], "init_drawn": [], "edges": [], "ends": [], "assumes": [],
"families": [{"map": "m", "key": "k", "key_type": "K", "init": "none", "states": ["none", "open"], "vars": {"none": [], "open": []},
  "blocks": {"G": "GM"}, "labels": {"open": "開いている"}}]}`,
		},
		"a promoted diagram whose family observes a view and a variable": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"G"}, Vars: map[string][]string{"G": {"m"}}, Types: map[string]types.Type{"m": types.MapOf(types.Named("K"), types.Named("Member"))}, Init: "G", InitPost: clause.And{},
				Families: []core.FamilyStates{{Map: "m", Key: "k", KeyType: types.Named("K"), Init: "none", States: []string{"none", "open"}, Vars: map[string][]string{"open": {"cnt"}}, Types: map[string]types.Type{"cnt": types.Named("N")},
					Observes: &core.Observation{Observables: []core.Observable{{Name: "live", States: []string{"open"}}, {Name: "cnt"}, {Name: "gone", States: []string{}}}}}}},
			want: `{"version": 7, "post_mode": "predicate", "name": "", "states": ["G"], "labels": {}, "vars": {"G": [{"name": "m", "type": "K ⇸ Member"}]}, "channels": {},
"init": "G", "init_post": [], "init_drawn": [], "edges": [], "ends": [], "assumes": [],
"families": [{"map": "m", "key": "k", "key_type": "K", "init": "none", "states": ["none", "open"], "vars": {"none": [], "open": [{"name": "cnt", "type": "N"}]}, "blocks": {}, "labels": {},
  "observes": [{"view": "live", "states": ["open"]}, {"var": "cnt"}, {"view": "gone", "states": []}]}]}`,
		},
		"an @at over several states of a family": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"G"}, Vars: map[string][]string{"G": {"m", "x"}}, Types: map[string]types.Type{"m": types.MapOf(types.Named("K"), types.Named("Member")), "x": types.Named("K")}, Init: "G", InitPost: clause.And{},
				Edges:    []core.Edge{{Src: "G", Dst: "G", Event: core.Event{Channel: "c"}, Guard: coretest.MustParse(t, "@at(m[x], open, shut)"), Post: clause.And{}}},
				Families: []core.FamilyStates{{Map: "m", Key: "k", KeyType: types.Named("K"), Init: "none", States: []string{"none", "open", "shut"}, Vars: map[string][]string{}, Types: map[string]types.Type{}}}},
			want: `{"version": 7, "post_mode": "predicate", "name": "", "states": ["G"], "labels": {}, "vars": {"G": [{"name": "m", "type": "K ⇸ Member"}, {"name": "x", "type": "K"}]}, "channels": {},
"init": "G", "init_post": [], "init_drawn": [],
"edges": [{"src": "G", "dst": "G", "channel": "c", "fields": [], "label": "c", "guard": [{"kind": "builtin", "op": "at", "args": [{"kind": "index", "map": {"kind": "free", "name": "m"}, "key": {"kind": "free", "name": "x"}}], "states": ["open", "shut"]}], "post": [], "drawn": []}],
"ends": [], "assumes": [],
"families": [{"map": "m", "key": "k", "key_type": "K", "init": "none", "states": ["none", "open", "shut"], "vars": {"none": [], "open": [], "shut": []}, "blocks": {}, "labels": {}}]}`,
		},
		"labels only of the states labelled apart from their IDs": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0", "s1"}, Labels: map[string]string{"s1": "完了"}, Vars: map[string][]string{}, Init: "s0", InitPost: clause.And{}},
			want: `{"version": 7, "post_mode": "predicate", "name": "", "states": ["s0", "s1"], "labels": {"s1": "完了"}, "vars": {"s0": [], "s1": []}, "channels": {},
"init": "s0", "init_post": [], "init_drawn": [], "edges": [], "ends": [], "assumes": [], "families": []}`,
		},
		"an annotation of a pass": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{}, Init: "s0", InitPost: clause.And{},
				Annotations: map[string]json.RawMessage{"csdfirbmcshrink": json.RawMessage(`{"removed":["x"]}`)}},
			want: `{"version": 7, "post_mode": "predicate", "name": "", "states": ["s0"], "labels": {}, "vars": {"s0": []}, "channels": {},
"init": "s0", "init_post": [], "init_drawn": [], "edges": [], "ends": [], "assumes": [], "families": [],
"annotations": {"csdfirbmcshrink": {"removed": ["x"]}}}`,
		},
		"a diagram of next-state functions": {
			d: &core.Diagram{PostMode: core.PostModeNextStateFunc, States: []string{"s0"}, Vars: map[string][]string{"s0": {"n"}}, Types: map[string]types.Type{"n": types.Named("N")}, Init: "s0",
				InitPost: clause.And{Conjuncts: []clause.Formula{clause.Apply{
					Post: clause.Atom{Parts: []clause.Part{clause.Text("Start()")}},
					Out:  []clause.Output{{Var: clause.Free{Name: "n", Primed: true}, Key: "n"}},
				}}}},
			want: `{"version": 7, "post_mode": "next-state-func", "name": "", "states": ["s0"], "labels": {}, "vars": {"s0": [{"name": "n", "type": "N"}]}, "channels": {},
"init": "s0", "init_post": [{"kind": "apply", "post": {"function": "Start()", "pieces": ["Start()"], "text": ["Start()"], "holes": [], "primed": [], "args": []},
"out": [{"var": {"kind": "free", "name": "n", "primed": true}, "key": "n"}], "unchanged": [], "copies": [], "reads": []}],
"init_drawn": [], "edges": [], "ends": [], "assumes": [], "families": []}`,
		},
	}
}

func TestMarshalDiagram(t *testing.T) {
	for name, tt := range jsonDiagrams(t) {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := core.MarshalDiagram(tt.d)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := sameJSON(t, tt.want, got); d != "" {
				t.Errorf("MarshalDiagram mismatch (-want +got):\n%s", d)
			}
		})
	}
}

func TestReadDiagram(t *testing.T) {
	for name, tt := range jsonDiagrams(t) {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := core.ReadDiagram(strings.NewReader(tt.want))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tt.d, got, sameClause); d != "" {
				t.Errorf("ReadDiagram mismatch (-want +got):\n%s", d)
			}
		})
	}
}

func TestDiagramDocOfRefusesADiagramNamingNoPostMode(t *testing.T) {
	// Setup
	d := &core.Diagram{States: []string{"s0"}, Init: "s0"}

	// Execute
	_, err := core.DiagramDocOf(d)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the diagram names no post mode") {
		t.Fatalf("DiagramDocOf() = %v, want one mentioning %q", err, "the diagram names no post mode")
	}
}

func TestWellFormedRefusesADiagramBreakingARule(t *testing.T) {
	tests := map[string]struct {
		d    *core.Diagram
		want string
	}{
		"an undeclared state": {
			d:    &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Init: "s9"},
			want: "no state s9",
		},
		"a clause that is not well formed": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Init: "s0", Edges: []core.Edge{{Src: "s0", Dst: "s0", Event: core.Event{Channel: "c"},
				Guard: clause.And{Conjuncts: []clause.Formula{clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "x"}}}}}}}},
			want: "eq",
		},
		"a family of a map no state holds": {
			d:    &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Init: "s0", Families: []core.FamilyStates{{Map: "m", Key: "k", Init: "none", States: []string{"none"}}}},
			want: "the family of m: m is no variable of any state",
		},
		"a family without its key": {
			d:    &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"m"}}, Init: "s0", Families: []core.FamilyStates{{Map: "m", Init: "none", States: []string{"none"}}}},
			want: "the family of m: no key names the IDs of its map",
		},
		"two families of one map": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"m"}}, Init: "s0", Families: []core.FamilyStates{
				{Map: "m", Key: "k", Init: "none", States: []string{"none"}}, {Map: "m", Key: "k", Init: "none", States: []string{"none"}}}},
			want: "two families of m",
		},
		"a family whose start state is none of its states": {
			d:    &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"m"}}, Init: "s0", Families: []core.FamilyStates{{Map: "m", Key: "k", Init: "none", States: []string{"open"}}}},
			want: "the family of m: its start state none is none of its states",
		},
		"a family with the variables of no state of it": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"m"}}, Init: "s0", Families: []core.FamilyStates{
				{Map: "m", Key: "k", Init: "none", States: []string{"none"}, Vars: map[string][]string{"open": {"cnt"}}}}},
			want: "the family of m: variables of open, which is none of its states",
		},
		"a family whose start state holds variables": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"m"}}, Init: "s0", Families: []core.FamilyStates{
				{Map: "m", Key: "k", Init: "none", States: []string{"none"}, Vars: map[string][]string{"none": {"cnt"}}}}},
			want: "the family of m: its start state none, which is absence, holds variables",
		},
		"an @at of an entry at no state of its family": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"m", "k"}}, Init: "s0", InitPost: clause.And{},
				Edges:    []core.Edge{{Src: "s0", Dst: "s0", Event: core.Event{Channel: "c"}, Post: coretest.MustParse(t, "@at(m'[k], gone)")}},
				Families: []core.FamilyStates{{Map: "m", Key: "k", Init: "none", States: []string{"none", "open"}}}},
			want: "s0 --> s0 : c: @at(m'[…], gone), but gone is no state of the family of m",
		},
		"an @at of an entry at the start state of its family": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"m", "k"}}, Init: "s0",
				InitPost: clause.And{Conjuncts: []clause.Formula{clause.Exists{Hint: "k", Type: "K", Body: clause.And{Conjuncts: []clause.Formula{
					clause.Builtin{Op: clause.OpAt, Args: []clause.Term{clause.Index{Map: clause.Free{Name: "m", Primed: true}, Key: clause.Bound{Index: 0}}}, States: []string{"none"}}}}}}},
				Families: []core.FamilyStates{{Map: "m", Key: "k", Init: "none", States: []string{"none", "open"}}}},
			want: "the start edge: none is the start state of the family of m, which is absence; say @notin",
		},
		"a guard reading a name nothing binds": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"n"}}, Init: "s0",
				Edges: []core.Edge{{Src: "s0", Dst: "s0", Event: core.Event{Channel: "c", Fields: []core.Field{{Name: "x"}}}, Guard: coretest.MustParse(t, "@eq(n, x) ∧ @eq(n, y)")}}},
			want: "s0 --> s0 : c: the guard reads y, which is no state variable of s0, no field of the event and bound by no ∃",
		},
		"a post giving a value after the step to a name the target does not hold": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0", "s1"}, Vars: map[string][]string{"s0": {"n"}}, Init: "s0",
				Edges: []core.Edge{{Src: "s0", Dst: "s1", Event: core.Event{Channel: "c"}, Post: coretest.MustParse(t, "@eq(n', 0)")}}},
			want: "s0 --> s1 : c: the post reads n', which is no state variable of s1",
		},
		"the start post reading a name before the step": {
			d:    &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"n"}}, Init: "s0", InitPost: coretest.MustParse(t, "@eq(n', m)")},
			want: "the start edge: the post reads m, which is no state variable before the start, no field of the event and bound by no ∃",
		},
		"an @at in a guard at no state of its family": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"m", "k"}}, Init: "s0", InitPost: clause.And{},
				Edges:    []core.Edge{{Src: "s0", Dst: "s0", Event: core.Event{Channel: "c"}, Guard: coretest.MustParse(t, "@at(m[k], gone)")}},
				Families: []core.FamilyStates{{Map: "m", Key: "k", Init: "none", States: []string{"none", "open"}}}},
			want: "s0 --> s0 : c: @at(m[…], gone), but gone is no state of the family of m",
		},
		"an @at over several states, one of them no state of its family": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"m", "k"}}, Init: "s0", InitPost: clause.And{},
				Edges:    []core.Edge{{Src: "s0", Dst: "s0", Event: core.Event{Channel: "c"}, Guard: coretest.MustParse(t, "@at(m[k], open, gone)")}},
				Families: []core.FamilyStates{{Map: "m", Key: "k", Init: "none", States: []string{"none", "open"}}}},
			want: "s0 --> s0 : c: @at(m[…], open, gone), but gone is no state of the family of m",
		},
		"an @at over several states, one of them the start state of its family": {
			d: &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s0"}, Vars: map[string][]string{"s0": {"m", "k"}}, Init: "s0", InitPost: clause.And{},
				Edges:    []core.Edge{{Src: "s0", Dst: "s0", Event: core.Event{Channel: "c"}, Guard: coretest.MustParse(t, "@at(m[k], open, none)")}},
				Families: []core.FamilyStates{{Map: "m", Key: "k", Init: "none", States: []string{"none", "open"}}}},
			want: "s0 --> s0 : c: none is the start state of the family of m, which is absence; say @notin",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tt.d.WellFormed()

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("WellFormed() = %v, want one mentioning %q", err, tt.want)
			}
		})
	}
}

// validDoc is the document of a well-formed diagram: one state s0 holding
// n, a start post, an edge c?x guarded by an atom, and an end edge.
func validDoc(t *testing.T) core.DiagramDoc {
	t.Helper()
	doc, err := core.DiagramDocOf(&core.Diagram{PostMode: core.PostModePredicate,
		States: []string{"s0", "s1"}, Vars: map[string][]string{"s0": {"n"}}, Init: "s0", InitPost: coretest.MustParse(t, "@eq(n', 0)"),
		Types: map[string]types.Type{"n": types.Named("N")}, Channels: map[string][]types.Type{"c": {types.Named("N")}},
		Edges: []core.Edge{{Src: "s0", Dst: "s0", Event: core.Event{Channel: "c", Fields: []core.Field{{Name: "x"}}}, Guard: coretest.MustParse(t, "$n > 0")}},
		Ends:  []core.End{{Src: "s1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// rawOf is doc as JSON with edit applied to it as a generic value, for a
// document no DiagramDoc can hold.
func rawOf(t *testing.T, doc core.DiagramDoc, edit func(map[string]any)) []byte {
	t.Helper()
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	edit(v)
	raw, err = json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestReadDiagramRefuses(t *testing.T) {
	guard := func(v map[string]any) map[string]any {
		return v["edges"].([]any)[0].(map[string]any)["guard"].([]any)[0].(map[string]any)
	}
	initPost := func(v map[string]any) map[string]any {
		return v["init_post"].([]any)[0].(map[string]any)
	}
	at := func(v map[string]any, states map[string]any) {
		b := map[string]any{"kind": "builtin", "op": "at", "args": []any{map[string]any{"kind": "free", "name": "x"}}}
		maps.Copy(b, states)
		v["edges"].([]any)[0].(map[string]any)["guard"] = []any{b}
	}
	tests := map[string]struct {
		edit func(map[string]any)
		want string
	}{
		"an end edge from a state with another edge out": {
			edit: func(v map[string]any) { v["ends"].([]any)[0].(map[string]any)["src"] = "s0" },
			want: "the end edge from s0 leaves a state with another edge out, s0 --> s0 : c",
		},
		"two edges alike": {
			edit: func(v map[string]any) { v["edges"] = append(v["edges"].([]any), v["edges"].([]any)[0]) },
			want: "are two edges alike",
		},
		"two end edges from one state": {
			edit: func(v map[string]any) { v["ends"] = append(v["ends"].([]any), v["ends"].([]any)[0]) },
			want: "are two edges alike",
		},
		"a guard on an end edge": {
			edit: func(v map[string]any) {
				v["ends"].([]any)[0].(map[string]any)["guard"] = v["edges"].([]any)[0].(map[string]any)["guard"]
			},
			want: `unknown field "guard"`,
		},
		"version 4, whose edges have a line in place of their drawn positions": {
			edit: func(v map[string]any) { v["version"] = 4 },
			want: "version 4, but this reads version 7",
		},
		"version 5, which records no post mode": {
			edit: func(v map[string]any) { v["version"] = 5 },
			want: "version 5, but this reads version 7",
		},
		"version 6, which drops the observations, blocks, labels and hints": {
			edit: func(v map[string]any) { v["version"] = 6 },
			want: "version 6, but this reads version 7",
		},
		"another version": {
			edit: func(v map[string]any) { v["version"] = 1 },
			want: "version 1, but this reads version 7",
		},
		"an unknown key of a family": {
			edit: func(v map[string]any) {
				v["families"] = []any{map[string]any{"map": "m", "key": "k", "init": "none", "states": []any{"none"}, "vars": map[string]any{"none": []any{}}, "ids": "k"}}
			},
			want: `unknown field "ids"`,
		},
		"an @at with both a state and states": {
			edit: func(v map[string]any) { at(v, map[string]any{"state": "s0", "states": []any{"s0", "s1"}}) },
			want: "a builtin with both a state and states",
		},
		"an @at with an empty state": {
			edit: func(v map[string]any) { at(v, map[string]any{"state": ""}) },
			want: "a builtin whose state is empty",
		},
		"an @at with states of one": {
			edit: func(v map[string]any) { at(v, map[string]any{"states": []any{"s0"}}) },
			want: "a builtin with states of 1, not 2 or more",
		},
		"an @at with empty states": {
			edit: func(v map[string]any) { at(v, map[string]any{"states": []any{}}) },
			want: "a builtin with states of 0, not 2 or more",
		},
		"a state that is a reserved word": {
			edit: func(v map[string]any) { v["states"] = append(v["states"].([]any), "true") },
			want: "a state: true is a reserved word",
		},
		"a channel starting with a digit": {
			edit: func(v map[string]any) {
				v["edges"].([]any)[0].(map[string]any)["channel"] = "9c"
				v["edges"].([]any)[0].(map[string]any)["label"] = "9c?x"
			},
			want: "does not start with a digit, as 9c",
		},
		"a variable without its type": {
			edit: func(v map[string]any) {
				v["vars"] = map[string]any{"s0": []any{map[string]any{"name": "n", "type": ""}}}
			},
			want: "the variable n of s0: types.Parse",
		},
		"a channel with fields that declares none": {
			edit: func(v map[string]any) { v["channels"] = map[string]any{} },
			want: "the channel c carries fields, and no channel note declares their types",
		},
		"a family without its key": {
			edit: func(v map[string]any) {
				v["vars"] = map[string]any{"s0": []any{map[string]any{"name": "n", "type": "N"}, map[string]any{"name": "m", "type": "K ⇸ V"}}}
				v["families"] = []any{map[string]any{"map": "m", "key_type": "K", "init": "none", "states": []any{"none"}, "vars": map[string]any{"none": []any{}}}}
			},
			want: "the family of m: no key names the IDs of its map",
		},
		"a family of a map no state holds": {
			edit: func(v map[string]any) {
				v["families"] = []any{map[string]any{"map": "m", "key": "k", "key_type": "K", "init": "none", "states": []any{"none"}, "vars": map[string]any{"none": []any{}}}}
			},
			want: "the family of m: m is no variable of any state",
		},
		"a family without the variables of one of its states": {
			edit: func(v map[string]any) {
				v["vars"] = map[string]any{"s0": []any{map[string]any{"name": "n", "type": "N"}, map[string]any{"name": "m", "type": "K ⇸ V"}}}
				v["families"] = []any{map[string]any{"map": "m", "key": "k", "key_type": "K", "init": "none", "states": []any{"none", "open"}, "vars": map[string]any{"none": []any{}}}}
			},
			want: "the family of m: its variables are of the states [none], not of each of its states [none open]",
		},
		"an unknown key": {
			edit: func(v map[string]any) { v["promotes"] = []any{} },
			want: `unknown field "promotes"`,
		},
		"a conjunct of no kind": {
			edit: func(v map[string]any) { delete(initPost(v), "kind") },
			want: "has no kind",
		},
		"a conjunct of a kind it does not know": {
			edit: func(v map[string]any) { initPost(v)["kind"] = "or" },
			want: `the kind "or" is none of atom, builtin, exists, any_value, apply, promote, create and remove`,
		},
		"a conjunct with a key of another kind": {
			edit: func(v map[string]any) { initPost(v)["type"] = "T" },
			want: `a conjunct of kind builtin: json: unknown field "type"`,
		},
		"a term of a kind it does not know": {
			edit: func(v map[string]any) { initPost(v)["args"].([]any)[0].(map[string]any)["kind"] = "var" },
			want: `the kind "var" is none of free, bound, index, field, app and lit`,
		},
		"a term with a key of another kind": {
			edit: func(v map[string]any) { initPost(v)["args"].([]any)[0].(map[string]any)["index"] = 0 },
			want: `a term of kind free: json: unknown field "index"`,
		},
		"a literal that is null": {
			edit: func(v map[string]any) { initPost(v)["args"].([]any)[0] = map[string]any{"kind": "lit", "value": nil} },
			want: "null is no value",
		},
		"a literal float beyond binary64": {
			edit: func(v map[string]any) {
				initPost(v)["args"].([]any)[0] = map[string]any{"kind": "lit", "value": json.Number("1e400")}
			},
			want: "beyond the floats",
		},
		"a field of no direction": {
			edit: func(v map[string]any) {
				v["edges"].([]any)[0].(map[string]any)["fields"].([]any)[0].(map[string]any)["dir"] = "="
			},
			want: `the field x has the direction "="`,
		},
		"an event that repeats a field name": {
			edit: func(v map[string]any) {
				e := v["edges"].([]any)[0].(map[string]any)
				fs := e["fields"].([]any)
				e["fields"] = append(fs, map[string]any{"dir": "!", "name": fs[0].(map[string]any)["name"]})
				e["label"] = e["label"].(string) + "!" + fs[0].(map[string]any)["name"].(string)
				c := v["channels"].(map[string]any)["c"].([]any)
				v["channels"].(map[string]any)["c"] = append(c, c[0])
			},
			want: "repeats the field x",
		},
		"an atom whose pieces do not fit its holes": {
			edit: func(v map[string]any) { guard(v)["pieces"] = []any{"x"} },
			want: "one piece more than holes, not 1 pieces for 1 holes",
		},
		"an atom whose hole reads no argument": {
			edit: func(v map[string]any) { guard(v)["holes"] = []any{3} },
			want: "hole 0 reads argument 3, but the atom has 1",
		},
		"a diagram that is not well formed": {
			edit: func(v map[string]any) { v["init"] = "s9" },
			want: "no state s9",
		},
		"a label its channel and fields do not make": {
			edit: func(v map[string]any) { v["edges"].([]any)[0].(map[string]any)["label"] = "c?y" },
			want: `labelled "c?y", but its channel and fields make "c?x"`,
		},
		"an atom's text its pieces do not make": {
			edit: func(v map[string]any) { guard(v)["text"] = []any{"", " > 1"} },
			want: "the atom $_0 > 0: its text, primed or function is not what its pieces, holes and arguments make",
		},
		"an atom's primed its arguments do not make": {
			edit: func(v map[string]any) { guard(v)["primed"] = []any{true} },
			want: "the atom $_0 > 0: its text, primed or function",
		},
		"an atom's function its pieces do not make": {
			edit: func(v map[string]any) { guard(v)["function"] = "$_0 > 1" },
			want: "the atom $_0 > 0: its text, primed or function",
		},
		"an atom of one argument twice": {
			edit: func(v map[string]any) {
				g := guard(v)
				g["pieces"], g["holes"], g["args"] = []any{"", " > ", ""}, []any{0, 1}, []any{g["args"].([]any)[0], g["args"].([]any)[0]}
				g["text"], g["primed"], g["function"] = []any{"", " > ", ""}, []any{false, false}, "$_0 > $_1"
			},
			want: "its holes and arguments are not those it reads",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			raw := rawOf(t, validDoc(t), tt.edit)

			// Execute
			_, err := core.ReadDiagram(bytes.NewReader(raw))

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("ReadDiagram error = %v, want one mentioning %q", err, tt.want)
			}
			if n := strings.Count(err.Error(), "core."); n != 1 {
				t.Errorf("ReadDiagram error = %v, want the package named once, not %d times", err, n)
			}
		})
	}
}

// TestAFormulaIsWrittenAndReadBack writes the hint of a hole and of an ∃, and an any
// value as a kind of its own, and reads them back.
func TestAFormulaIsWrittenAndReadBack(t *testing.T) {
	cases := []struct {
		name string
		f    clause.And
		want string
	}{
		{
			name: "the hints of holes",
			f: clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{
				clause.Hole{Term: clause.Index{Map: clause.Free{Name: "m"}, Key: clause.Free{Name: "k"}}, Hint: "x"},
				clause.Text(" > "), clause.Hole{Term: clause.Free{Name: "n"}},
			}}}},
			want: `[{"kind":"atom","function":"$_0 > $_1","pieces":[""," > ",""],"text":[""," > ",""],"holes":[0,1],"primed":[false,false],"hints":["x",""],` +
				`"args":[{"kind":"index","map":{"kind":"free","name":"m"},"key":{"kind":"free","name":"k"}},{"kind":"free","name":"n"}]}]`,
		},
		{
			name: "the hint of an exists",
			f: clause.And{Conjuncts: []clause.Formula{clause.Exists{Hint: "x", Type: "N", Body: clause.And{Conjuncts: []clause.Formula{
				clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "n", Primed: true}, clause.Bound{}}}}}}}},
			want: `[{"kind":"exists","hint":"x","type":"N","body":[{"kind":"builtin","op":"eq","args":[{"kind":"free","name":"n","primed":true},{"kind":"bound","index":0}]}]}]`,
		},
		{
			name: "an any value",
			f:    clause.And{Conjuncts: []clause.Formula{clause.AnyValue{Var: clause.Free{Name: "n", Primed: true}, Type: "N"}}},
			want: `[{"kind":"any_value","var":{"kind":"free","name":"n","primed":true},"type":"N"}]`,
		},
		{
			name: "an apply",
			f: clause.And{Conjuncts: []clause.Formula{clause.Apply{
				Post:      clause.Atom{Parts: []clause.Part{clause.Text("Step("), clause.Hole{Term: clause.Free{Name: "n"}}, clause.Text(")")}},
				Out:       []clause.Output{{Var: clause.Free{Name: "n", Primed: true}, Key: "n"}, {Var: clause.Free{Name: "m", Primed: true}, Key: "m"}},
				Unchanged: []clause.Term{clause.Free{Name: "m"}},
				Copies:    []clause.Copy{{To: clause.Free{Name: "n"}, From: clause.Free{Name: "m"}}},
				Reads:     []clause.Read{{Key: "n", Holes: []clause.Term{clause.Free{Name: "n"}}}, {Key: "m"}},
			}}},
			want: `[{"kind":"apply",` +
				`"post":{"function":"Step($_0)","pieces":["Step(",")"],"text":["Step(",")"],"holes":[0],"primed":[false],"args":[{"kind":"free","name":"n"}]},` +
				`"out":[{"var":{"kind":"free","name":"n","primed":true},"key":"n"},{"var":{"kind":"free","name":"m","primed":true},"key":"m"}],` +
				`"unchanged":[{"kind":"free","name":"m"}],` +
				`"copies":[{"to":{"kind":"free","name":"n"},"from":{"kind":"free","name":"m"}}],` +
				`"reads":[{"key":"n","holes":[{"kind":"free","name":"n"}]},{"key":"m","holes":[]}]}]`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			docs, err := core.FormulaDocOf(c.f)
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(docs)
			if err != nil {
				t.Fatal(err)
			}
			var read []core.FormulaDoc
			if err := json.Unmarshal(data, &read); err != nil {
				t.Fatal(err)
			}
			got, err := core.FormulaOfDocs(read)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(c.f, got) {
				t.Errorf("the formula read back (-want +got):\n%s", cmp.Diff(c.f, got))
			}
			if d := sameJSON(t, c.want, data); d != "" {
				t.Errorf("the JSON written (-want +got):\n%s", d)
			}
		})
	}
}

// TestReadDiagramNamesTheFirstChannelOfNoTypeInOrder reads a diagram two of
// whose channels declare a field of no type: the error names the first in
// sorted order, on every read.
func TestReadDiagramNamesTheFirstChannelOfNoTypeInOrder(t *testing.T) {
	// Setup
	doc := `{"version": 7, "post_mode": "predicate", "name": "", "states": ["s0"], "labels": {}, "vars": {"s0": []},
"channels": {"b": [""], "a": [""], "c": [""]}, "init": "s0", "init_post": [], "init_drawn": [], "edges": [], "ends": [], "assumes": [], "families": []}`

	for range 32 {
		// Execute
		_, err := core.ReadDiagram(strings.NewReader(doc))

		// Assert
		if err == nil || !strings.Contains(err.Error(), "the channel a:") {
			t.Fatalf("core.ReadDiagram error = %v, want one naming the channel a", err)
		}
	}
}

func TestObservableDocIsView(t *testing.T) {
	cases := map[string]struct {
		d    core.ObservableDoc
		want bool
	}{
		"a view":     {d: core.ObservableDoc{View: "live", States: []string{"open"}}, want: true},
		"a variable": {d: core.ObservableDoc{Var: "x"}, want: false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := c.d.IsView()

			// Assert
			if got != c.want {
				t.Errorf("IsView() = %v, want %v", got, c.want)
			}
		})
	}
}
