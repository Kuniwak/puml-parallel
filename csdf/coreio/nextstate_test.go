package coreio_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

// readNextStateFuncs reads source, a diagram recording no post mode, so in
// next-state-func mode, as a reader accepting every post mode does.
func readNextStateFuncs(source string) (*core.Diagram, error) {
	_, d, err := coreio.ReadBytesTree("test.puml", strings.NewReader(source), coreio.NoLift, core.AllPostModes)
	return d, err
}

func free(name string, primed bool) clause.Term { return clause.Free{Name: name, Primed: primed} }

// TestLowerElaboratesANextStateFunctionToAnApply reads the post of each
// edge as an apply: the atom as written, each key of a returned record
// bound to a variable of the target in the order it declares them, then to
// a sent field naming no state variable; an omitted post stays omitted,
// the identity (core.Diagram.Identity).
func TestLowerElaboratesANextStateFunctionToAnApply(t *testing.T) {
	const source = `@startuml
state "idle" as idle
idle : n ; N
state "busy" as busy
busy : n ; N
busy : job ; Job
[*] --> idle : Start()
idle --> busy : start?j ; ; Begin($n, $j)
busy --> busy : report!r ; ; Report($n)
busy --> idle : finish
note as channels
  channel start : Job
  channel report : R
  channel finish
end note
@enduml
`
	atom := func(parts ...clause.Part) clause.Atom { return clause.Atom{Parts: parts} }
	hole := func(name string) clause.Part { return clause.Hole{Term: free(name, false)} }
	apply := func(a clause.Atom, out ...clause.Output) clause.And {
		return clause.And{Conjuncts: []clause.Formula{clause.Apply{Post: a, Out: out}}}
	}

	// Execute
	d, err := readNextStateFuncs(source)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(apply(atom(clause.Text("Start()")), clause.Output{Var: free("n", true), Key: "n"}), d.InitPost); diff != "" {
		t.Errorf("the start post (-want +got):\n%s", diff)
	}
	want := []clause.And{
		apply(atom(clause.Text("Begin("), hole("n"), clause.Text(", "), hole("j"), clause.Text(")")),
			clause.Output{Var: free("n", true), Key: "n"}, clause.Output{Var: free("job", true), Key: "job"}),
		apply(atom(clause.Text("Report("), hole("n"), clause.Text(")")),
			clause.Output{Var: free("n", true), Key: "n"}, clause.Output{Var: free("job", true), Key: "job"}, clause.Output{Var: free("r", false), Key: "r"}),
		{},
	}
	for i, w := range want {
		if diff := cmp.Diff(w, d.Edges[i].Post); diff != "" {
			t.Errorf("the post of %s (-want +got):\n%s", d.Edges[i].Name(), diff)
		}
	}
}

func TestLowerRefusesANextStateFunctionItCannotRead(t *testing.T) {
	const head = "@startuml\nstate \"s\" as s\ns : n ; N\n[*] --> s : Start()\n"
	const tail = "@enduml\n"
	cases := map[string]struct{ source, want string }{
		"a primed hole": {
			source: head + "s --> s : inc ; ; Inc($n')\n" + tail,
			want:   "line 5: s --> s : inc: a next-state function reads the state before the step, and its post reads n', a variable after it",
		},
		"a bound hole": {
			source: head + "s --> s : inc ; ; Inc(?k)\n" + tail,
			want:   "line 5: s --> s : inc: a next-state function reads the state before the step and the event, and its post binds ?k",
		},
		"several conjuncts": {
			source: head + "s --> s : inc ; ; Inc($n) ∧ Ok($n)\n" + tail,
			want:   "line 5: s --> s : inc: a next-state function is one atom of the glue's language, and its post is not: a conjunction or a construct",
		},
		"a start post reading a hole": {
			source: "@startuml\nstate \"s\" as s\ns : n ; N\n[*] --> s : Start($n)\n" + tail,
			want:   "line 4: the start edge to s: a next-state function of the start reads nothing, there being no state before it, and its post reads n",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := readNextStateFuncs(c.source)

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want it to contain %q", err, c.want)
			}
		})
	}
}

// TestElaborateTurnsEachPostOfADiagramIntoItsApply elaborates a diagram
// lowered as it is written, its posts atoms, as Lower does in
// next-state-func mode.
func TestElaborateTurnsEachPostOfADiagramIntoItsApply(t *testing.T) {
	// Setup
	d, err := coreio.Read("test.puml", strings.NewReader("@startuml\nstate \"idle\" as idle\nidle : n ; N\n[*] --> idle : Start()\n' CSDF-POST-MODE predicate\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	err = coreio.Elaborate(d)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := clause.And{Conjuncts: []clause.Formula{clause.Apply{Post: clause.Atom{Parts: []clause.Part{clause.Text("Start()")}}, Out: []clause.Output{{Var: free("n", true), Key: "n"}}}}}
	if diff := cmp.Diff(want, d.InitPost); diff != "" {
		t.Errorf("the start post (-want +got):\n%s", diff)
	}
}
