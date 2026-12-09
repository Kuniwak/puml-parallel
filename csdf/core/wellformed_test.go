package core

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// brokenBy is a well-formed diagram, of states a and b and the edge from a
// to b on go, with that edge guarded by g, and then changed by change.
func brokenBy(g clause.Formula, change func(*Diagram)) *Diagram {
	d := &Diagram{
		States: []string{"a", "b"},
		Init:   "a",
		Edges:  []Edge{{Src: "a", Dst: "b", Event: Event{Channel: "go"}, Guard: clause.And{Conjuncts: []clause.Formula{g}}}},
	}
	change(d)
	return d
}

func TestEachRuleRefusesTheDiagramBreakingIt(t *testing.T) {
	yes := clause.Atom{Parts: []clause.Part{clause.Text("true")}}
	same := func(*Diagram) {}
	family := FamilyStates{Map: "m", Key: "k", Init: "i", States: []string{"i", "s"}}
	at := clause.Builtin{Op: clause.OpAt, Args: []clause.Term{clause.Index{Map: clause.Free{Name: "m"}, Key: clause.Free{Name: "k"}}}, States: []string{"z"}}
	tests := map[string]struct {
		rule func(*Diagram) error
		d    *Diagram
	}{
		"a state named but not declared": {
			rule: (*Diagram).StatesDeclared,
			d:    brokenBy(yes, func(d *Diagram) { d.Init = "c" }),
		},
		"two families of one map": {
			rule: (*Diagram).FamiliesWellFormed,
			d: brokenBy(yes, func(d *Diagram) {
				d.Vars = map[string][]string{"a": {"m"}}
				d.Families = []FamilyStates{family, family}
			}),
		},
		"a state named by no identifier": {
			rule: (*Diagram).NamesWellFormed,
			d:    brokenBy(yes, func(d *Diagram) { d.States, d.Init, d.Edges = []string{"1a"}, "1a", nil }),
		},
		"a clause with an empty atom": {
			rule: (*Diagram).ClausesWellFormed,
			d:    brokenBy(clause.Atom{}, same),
		},
		"an end edge beside another edge out": {
			rule: (*Diagram).EndsAlone,
			d:    brokenBy(yes, func(d *Diagram) { d.Ends = []End{{Src: "a"}} }),
		},
		"two edges alike": {
			rule: (*Diagram).EdgesDistinct,
			d:    brokenBy(yes, func(d *Diagram) { d.Edges = append(d.Edges, d.Edges[0]) }),
		},
		"two end edges from one state": {
			rule: (*Diagram).EdgesDistinct,
			d:    brokenBy(yes, func(d *Diagram) { d.Ends = []End{{Src: "b"}, {Src: "b"}} }),
		},
		"an @at at a state of no family's": {
			rule: (*Diagram).AtsWellFormed,
			d: brokenBy(at, func(d *Diagram) {
				d.Vars = map[string][]string{"a": {"m", "k"}}
				d.Families = []FamilyStates{family}
			}),
		},
		"a guard reading a name nothing binds": {
			rule: (*Diagram).NamesBound,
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
		d    *Diagram
		want string
	}{
		"two edges alike": {
			d: brokenBy(yes, func(d *Diagram) {
				d.Edges[0].Drawn = DrawnAt("a.puml", 4)
				twin := d.Edges[0]
				twin.Drawn = DrawnAt("a.puml", 6)
				d.Edges = append(d.Edges, twin)
			}),
			want: "a --> b : go (a.puml:L4) and a --> b : go (a.puml:L6) are two edges alike, of one source, target, event, guard and post as written; write it once, as an edge twice means what it does once",
		},
		"two end edges from one state": {
			d: brokenBy(yes, func(d *Diagram) {
				d.Ends = []End{{Src: "b", Drawn: DrawnAt("a.puml", 5)}, {Src: "b", Drawn: DrawnAt("a.puml", 7)}}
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
	e := Edge{Src: "a", Dst: "b", Event: Event{Channel: "go"}, Guard: gt("x"), Drawn: DrawnAt("a.puml", 4)}
	tests := map[string]struct {
		o    Edge
		want bool
	}{
		"drawn elsewhere":                             {o: Edge{Src: "a", Dst: "b", Event: Event{Channel: "go"}, Guard: gt("x"), Drawn: DrawnAt("a.puml", 6)}, want: true},
		"no fields and empty fields":                  {o: Edge{Src: "a", Dst: "b", Event: Event{Channel: "go", Fields: []Field{}}, Guard: gt("x")}, want: true},
		"another target":                              {o: Edge{Src: "a", Dst: "a", Event: Event{Channel: "go"}, Guard: gt("x")}, want: false},
		"another event":                               {o: Edge{Src: "a", Dst: "b", Event: Event{Channel: "go", Fields: []Field{{Name: "v"}}}, Guard: gt("x")}, want: false},
		"a guard alpha-equal, its binder named apart": {o: Edge{Src: "a", Dst: "b", Event: Event{Channel: "go"}, Guard: gt("y")}, want: false},
		"another post":                                {o: Edge{Src: "a", Dst: "b", Event: Event{Channel: "go"}, Guard: gt("x"), Post: gt("x")}, want: false},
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
	at := func(line int) []Position { return DrawnAt("a.puml", line) }
	edge := func(ch string, line int, moves ...Move) Edge {
		return Edge{Src: "a", Dst: "b", Event: Event{Channel: ch}, Drawn: at(line), Moves: moves}
	}
	move := func(m string) Move { return Move{Map: m} }
	tests := map[string]struct {
		edges, want []Edge
	}{
		"none alike: as they are": {
			edges: []Edge{edge("go", 4), edge("run", 5)},
			want:  []Edge{edge("go", 4), edge("run", 5)},
		},
		"two alike: the first, drawn where both were": {
			edges: []Edge{edge("go", 4), edge("run", 5), edge("go", 6)},
			want:  []Edge{{Src: "a", Dst: "b", Event: Event{Channel: "go"}, Drawn: Merged(at(4), at(6))}, edge("run", 5)},
		},
		"alike but of other moves: both": {
			edges: []Edge{edge("go", 4, move("m")), edge("go", 6, move("n"))},
			want:  []Edge{edge("go", 4, move("m")), edge("go", 6, move("n"))},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := Dedup(tt.edges)

			// Assert
			if diff := cmp.Diff(tt.want, got, asWritten); diff != "" {
				t.Errorf("Dedup (-want +got):\n%s", diff)
			}
		})
	}
}

func TestBuildersMergeTheEdgesTheyMakeAlike(t *testing.T) {
	at := func(file string, line int) []Position { return DrawnAt(file, line) }
	tau := func(src, dst string, drawn ...[]Position) Edge {
		return Edge{Src: src, Dst: dst, Event: Event{Channel: Tau}, Drawn: Merged(drawn...)}
	}
	tests := map[string]struct {
		build func() (*Diagram, error)
		want  []Edge
	}{
		"Hide, two hidden edges between the same states": {
			build: func() (*Diagram, error) {
				return Hide(&Diagram{States: []string{"a", "b"}, Init: "a", Edges: []Edge{
					{Src: "a", Dst: "b", Event: Event{Channel: "p"}, Drawn: at("d.puml", 4)},
					{Src: "a", Dst: "b", Event: Event{Channel: "q"}, Drawn: at("d.puml", 5)},
				}}, []string{"p", "q"})
			},
			want: []Edge{tau("a", "b", at("d.puml", 4), at("d.puml", 5))},
		},
		"Hide, a hidden edge alike a tau edge there already": {
			build: func() (*Diagram, error) {
				return Hide(&Diagram{States: []string{"a", "b"}, Init: "a", Edges: []Edge{
					tau("a", "b", at("d.puml", 4)),
					{Src: "a", Dst: "b", Event: Event{Channel: "p"}, Drawn: at("d.puml", 5)},
				}}, []string{"p"})
			},
			want: []Edge{tau("a", "b", at("d.puml", 4), at("d.puml", 5))},
		},
		"EndsAlone, its tau edge alike a tau edge there already": {
			build: func() (*Diagram, error) {
				return EndsAlone(&Diagram{States: []string{"a", "done"}, Init: "a",
					Edges: []Edge{tau("a", "done", at("d.puml", 4))},
					Ends:  []End{{Src: "a", Drawn: at("d.puml", 5)}, {Src: "done", Drawn: at("d.puml", 6)}}}, "done", "SKIP")
			},
			want: []Edge{tau("a", "done", at("d.puml", 4), at("d.puml", 5))},
		},
		"Compose, a tau loop of each side": {
			build: func() (*Diagram, error) {
				return Compose(
					&Diagram{States: []string{"a"}, Init: "a", Edges: []Edge{tau("a", "a", at("l.puml", 4))}},
					&Diagram{States: []string{"b"}, Init: "b", Edges: []Edge{tau("b", "b", at("r.puml", 4))}}, nil)
			},
			want: []Edge{tau(pair("a", "b"), pair("a", "b"), at("l.puml", 4), at("r.puml", 4))},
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
