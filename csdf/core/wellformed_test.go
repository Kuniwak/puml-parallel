package core_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
)

// brokenBy is a well-formed diagram, of states a and b and the edge from a
// to b on go, with that edge guarded by g, and then changed by change.
func brokenBy(g clause.Formula, change func(*core.Diagram)) *core.Diagram {
	d := &core.Diagram{
		States: []string{"a", "b"},
		Init:   "a",
		Edges:  []core.Edge{{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}, Guard: clause.And{Conjuncts: []clause.Formula{g}}}},
	}
	change(d)
	return d
}

func TestEachRuleRefusesTheDiagramBreakingIt(t *testing.T) {
	yes := clause.Atom{Parts: []clause.Part{clause.Text("true")}}
	same := func(*core.Diagram) {}
	family := core.FamilyStates{Map: "m", Key: "k", Init: "i", States: []string{"i", "s"}}
	at := clause.Builtin{Op: clause.OpAt, Args: []clause.Term{clause.Index{Map: clause.Free{Name: "m"}, Key: clause.Free{Name: "k"}}}, States: []string{"z"}}
	tests := map[string]struct {
		rule func(*core.Diagram) error
		d    *core.Diagram
	}{
		"a state named but not declared": {
			rule: (*core.Diagram).StatesDeclared,
			d:    brokenBy(yes, func(d *core.Diagram) { d.Init = "c" }),
		},
		"two families of one map": {
			rule: (*core.Diagram).FamiliesWellFormed,
			d: brokenBy(yes, func(d *core.Diagram) {
				d.Vars = map[string][]string{"a": {"m"}}
				d.Families = []core.FamilyStates{family, family}
			}),
		},
		"a state named by no identifier": {
			rule: (*core.Diagram).NamesWellFormed,
			d:    brokenBy(yes, func(d *core.Diagram) { d.States, d.Init, d.Edges = []string{"1a"}, "1a", nil }),
		},
		"a clause with an empty atom": {
			rule: (*core.Diagram).ClausesWellFormed,
			d:    brokenBy(clause.Atom{}, same),
		},
		"an end edge beside another edge out": {
			rule: (*core.Diagram).EndsAlone,
			d:    brokenBy(yes, func(d *core.Diagram) { d.Ends = []core.End{{Src: "a"}} }),
		},
		"two edges alike": {
			rule: (*core.Diagram).EdgesDistinct,
			d:    brokenBy(yes, func(d *core.Diagram) { d.Edges = append(d.Edges, d.Edges[0]) }),
		},
		"two end edges from one state": {
			rule: (*core.Diagram).EdgesDistinct,
			d:    brokenBy(yes, func(d *core.Diagram) { d.Ends = []core.End{{Src: "b"}, {Src: "b"}} }),
		},
		"an @at at a state of no family's": {
			rule: (*core.Diagram).AtsWellFormed,
			d: brokenBy(at, func(d *core.Diagram) {
				d.Vars = map[string][]string{"a": {"m", "k"}}
				d.Families = []core.FamilyStates{family}
			}),
		},
		"a guard reading a name nothing binds": {
			rule: (*core.Diagram).NamesBound,
			d:    brokenBy(clause.Atom{Parts: []clause.Part{clause.Hole{Term: clause.Free{Name: "x"}}}}, same),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tt.rule(tt.d)
			whole := tt.d.WellFormed()

			// Assert
			if err == nil {
				t.Fatalf("the rule = nil, want an error")
			}
			if whole == nil || whole.Error() != err.Error() {
				t.Errorf("WellFormed() = %v, want %v, the rule's", whole, err)
			}
		})
	}
}

func TestEdgesDistinctNamesBothEdgesWhereTheyWereDrawn(t *testing.T) {
	yes := clause.Atom{Parts: []clause.Part{clause.Text("true")}}
	tests := map[string]struct {
		d    *core.Diagram
		want string
	}{
		"two edges alike": {
			d: brokenBy(yes, func(d *core.Diagram) {
				d.Edges[0].Drawn = core.DrawnAt("a.puml", 4)
				twin := d.Edges[0]
				twin.Drawn = core.DrawnAt("a.puml", 6)
				d.Edges = append(d.Edges, twin)
			}),
			want: "a --> b : go (a.puml:L4) and a --> b : go (a.puml:L6) are two edges alike, of one source, target, event, guard and post as written; write it once, as an edge twice means what it does once",
		},
		"two end edges from one state": {
			d: brokenBy(yes, func(d *core.Diagram) {
				d.Ends = []core.End{{Src: "b", Drawn: core.DrawnAt("a.puml", 5)}, {Src: "b", Drawn: core.DrawnAt("a.puml", 7)}}
			}),
			want: "the end edge from b (a.puml:L5) and the end edge from b (a.puml:L7) are two edges alike, of one source, target, event, guard and post as written; write it once, as an edge twice means what it does once",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tt.d.EdgesDistinct()

			// Assert
			if err == nil || err.Error() != tt.want {
				t.Errorf("EdgesDistinct() = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestAlikeComparesAnEdgeAsWritten(t *testing.T) {
	gt := func(name string) clause.And {
		return clause.And{Conjuncts: []clause.Formula{clause.Exists{Hint: name, Type: "Int", Body: clause.And{Conjuncts: []clause.Formula{
			clause.Atom{Parts: []clause.Part{clause.Hole{Term: clause.Bound{Index: 0}}, clause.Text(" > 0")}}}}}}}
	}
	e := core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}, Guard: gt("x"), Drawn: core.DrawnAt("a.puml", 4)}
	tests := map[string]struct {
		o    core.Edge
		want bool
	}{
		"drawn elsewhere":                             {o: core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}, Guard: gt("x"), Drawn: core.DrawnAt("a.puml", 6)}, want: true},
		"no fields and empty fields":                  {o: core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: "go", Fields: []core.Field{}}, Guard: gt("x")}, want: true},
		"another target":                              {o: core.Edge{Src: "a", Dst: "a", Event: core.Event{Channel: "go"}, Guard: gt("x")}, want: false},
		"another event":                               {o: core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: "go", Fields: []core.Field{{Name: "v"}}}, Guard: gt("x")}, want: false},
		"a guard alpha-equal, its binder named apart": {o: core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}, Guard: gt("y")}, want: false},
		"another post":                                {o: core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}, Guard: gt("x"), Post: gt("x")}, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := e.Alike(tt.o)

			// Assert
			if got != tt.want {
				t.Errorf("Alike = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDedupMergesEdgesAlikeOfOneMoveKeepingWhereEachWasDrawn(t *testing.T) {
	at := func(line int) []core.Position { return core.DrawnAt("a.puml", line) }
	edge := func(ch string, line int, moves ...core.Move) core.Edge {
		return core.Edge{Src: "a", Dst: "b", Event: core.Event{Channel: ch}, Drawn: at(line), Moves: moves}
	}
	move := func(m string) core.Move { return core.Move{Map: m} }
	tests := map[string]struct {
		edges, want []core.Edge
	}{
		"none alike: as they are": {
			edges: []core.Edge{edge("go", 4), edge("run", 5)},
			want:  []core.Edge{edge("go", 4), edge("run", 5)},
		},
		"two alike: the first, drawn where both were": {
			edges: []core.Edge{edge("go", 4), edge("run", 5), edge("go", 6)},
			want:  []core.Edge{{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}, Drawn: core.Merged(at(4), at(6))}, edge("run", 5)},
		},
		"alike but of other moves: both": {
			edges: []core.Edge{edge("go", 4, move("m")), edge("go", 6, move("n"))},
			want:  []core.Edge{edge("go", 4, move("m")), edge("go", 6, move("n"))},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := core.Dedup(tt.edges)

			// Assert
			if diff := cmp.Diff(tt.want, got, asWritten); diff != "" {
				t.Errorf("Dedup (-want +got):\n%s", diff)
			}
		})
	}
}

func TestBuildersMergeTheEdgesTheyMakeAlike(t *testing.T) {
	at := func(file string, line int) []core.Position { return core.DrawnAt(file, line) }
	tau := func(src, dst string, drawn ...[]core.Position) core.Edge {
		return core.Edge{Src: src, Dst: dst, Event: core.Event{Channel: core.Tau}, Drawn: core.Merged(drawn...)}
	}
	tests := map[string]struct {
		build func() (*core.Diagram, error)
		want  []core.Edge
	}{
		"Hide, two hidden edges between the same states": {
			build: func() (*core.Diagram, error) {
				return core.Hide(&core.Diagram{States: []string{"a", "b"}, Init: "a", Edges: []core.Edge{
					{Src: "a", Dst: "b", Event: core.Event{Channel: "p"}, Drawn: at("d.puml", 4)},
					{Src: "a", Dst: "b", Event: core.Event{Channel: "q"}, Drawn: at("d.puml", 5)},
				}}, []string{"p", "q"})
			},
			want: []core.Edge{tau("a", "b", at("d.puml", 4), at("d.puml", 5))},
		},
		"Hide, a hidden edge alike a tau edge there already": {
			build: func() (*core.Diagram, error) {
				return core.Hide(&core.Diagram{States: []string{"a", "b"}, Init: "a", Edges: []core.Edge{
					tau("a", "b", at("d.puml", 4)),
					{Src: "a", Dst: "b", Event: core.Event{Channel: "p"}, Drawn: at("d.puml", 5)},
				}}, []string{"p"})
			},
			want: []core.Edge{tau("a", "b", at("d.puml", 4), at("d.puml", 5))},
		},
		"EndsAlone, its tau edge alike a tau edge there already": {
			build: func() (*core.Diagram, error) {
				return core.EndsAlone(&core.Diagram{States: []string{"a", "done"}, Init: "a",
					Edges: []core.Edge{tau("a", "done", at("d.puml", 4))},
					Ends:  []core.End{{Src: "a", Drawn: at("d.puml", 5)}, {Src: "done", Drawn: at("d.puml", 6)}}}, "done", "SKIP")
			},
			want: []core.Edge{tau("a", "done", at("d.puml", 4), at("d.puml", 5))},
		},
		"Compose, a tau loop of each side": {
			build: func() (*core.Diagram, error) {
				return core.Compose(
					&core.Diagram{States: []string{"a"}, Init: "a", Edges: []core.Edge{tau("a", "a", at("l.puml", 4))}},
					&core.Diagram{States: []string{"b"}, Init: "b", Edges: []core.Edge{tau("b", "b", at("r.puml", 4))}}, nil)
			},
			want: []core.Edge{tau("a_b", "a_b", at("l.puml", 4), at("r.puml", 4))},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := tt.build()

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got.Edges, asWritten); diff != "" {
				t.Errorf("Edges (-want +got):\n%s", diff)
			}
			if err := got.WellFormed(); err != nil {
				t.Errorf("WellFormed() = %v, want what the builder builds well formed", err)
			}
		})
	}
}

// asWritten compares clauses as written (clause.EqualAsWritten), as the
// rule of edges alike does, so a test cannot pass by alpha-equality.
var asWritten = cmp.Comparer(clause.EqualAsWritten)

func TestWellFormedRefusesAStateItDoesNotDeclare(t *testing.T) {
	cases := map[string]struct {
		d    *core.Diagram
		want string
	}{
		"the initial state":         {d: &core.Diagram{States: []string{"s"}, Init: "t"}, want: "t"},
		"the source of an edge":     {d: &core.Diagram{States: []string{"s"}, Init: "s", Edges: []core.Edge{{Src: "u", Dst: "s", Event: core.Event{Channel: "go"}}}}, want: "u"},
		"the target of an edge":     {d: &core.Diagram{States: []string{"s"}, Init: "s", Edges: []core.Edge{{Src: "s", Dst: "u", Event: core.Event{Channel: "go"}}}}, want: "u"},
		"a state holding variables": {d: &core.Diagram{States: []string{"s"}, Vars: map[string][]string{"u": {"x"}}, Init: "s"}, want: "u"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := c.d.WellFormed()

			// Assert
			coretest.AssertErrorContains(t, err, "no state "+c.want)
		})
	}
}

func TestWellFormedRefusesAClauseThatIsNotWellFormed(t *testing.T) {
	short := clause.And{Conjuncts: []clause.Formula{clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "x"}}}}}
	dangling := clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Hole{Term: clause.Bound{Index: 0}}, clause.Text(" > 0")}}}}
	cases := map[string]struct {
		d    *core.Diagram
		want string
	}{
		"a builtin short of arguments in a guard": {d: &core.Diagram{States: []string{"s"}, Init: "s",
			Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "go"}, Guard: short}}}, want: "clause.WellFormed"},
		"a builtin short of arguments in the start edge": {d: &core.Diagram{States: []string{"s"}, Vars: map[string][]string{"s": {"x"}}, Init: "s", InitPost: short},
			want: "clause.WellFormed"},
		"an index no binder binds in a post": {d: &core.Diagram{States: []string{"s"}, Init: "s",
			Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "go"}, Post: dangling}}}, want: "the index 0"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := c.d.WellFormed()

			// Assert
			coretest.AssertErrorContains(t, err, c.want)
		})
	}
}
