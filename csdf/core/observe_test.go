package core_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
)

// observedLocation is location observing the view live of its one live
// state and nothing else.
func observedLocation(t *testing.T, vars ...string) *core.Diagram {
	d := location(t)
	d.Observes = &core.Observation{Observables: []core.Observable{{Name: "live", States: []string{"open"}}}}
	for _, v := range vars {
		d.Observes.Observables = append(d.Observes.Observables, core.Observable{Name: v})
	}
	return d
}

// constrained is a promotion of f in the one mode G under the constrains cs.
func constrained(f core.Family, cs ...core.Constrain) core.Promotion {
	return core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{f}, Constrains: cs}
}

func TestPromoteReadsAViewAsItsStates(t *testing.T) {
	// Setup
	locations := core.Family{Map: "locations", ID: "loc", Local: observedLocation(t)}
	p := modes(locations, core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("HALT", coretest.Recv("loc")), Guard: coretest.MustParse(t, "@at(locations[loc], live)")})

	// Execute
	got, _, err := promote(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	halt := got.Edges[len(got.Edges)-1]
	if diff := cmp.Diff(coretest.MustParse(t, "@at(locations[loc], open)"), halt.Guard); diff != "" {
		t.Errorf("guard (-want +got):\n%s", diff)
	}
}

func TestPromoteRefusesAGlobalReadTheLocalDiagramDoesNotDeclare(t *testing.T) {
	locations := core.Family{Map: "locations", ID: "loc", Local: observedLocation(t)}
	halt := func(guard string) core.Promotion {
		return modes(locations, core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("HALT", coretest.Recv("loc")), Guard: coretest.MustParse(t, guard)})
	}
	cases := []struct {
		name string
		p    core.Promotion
		want string
	}{
		{"@at of a state", halt("@at(locations[loc], open)"), "G --> H : HALT: the construct `at` of locations[loc] and open reads open, which the local diagram of locations does not declare as a view; it reads only its views (live); add ' CSDF-OBSERVE <view> = open to it"},
		{"a variable not declared", halt("${locations[loc].stock} = 0"), "G --> H : HALT: it reads locations[loc].stock, but the local diagram of locations does not declare stock observed; add ' CSDF-OBSERVE stock to it"},
		{"an instance as a whole", halt("${locations[loc]} = 0"), "it reads locations[loc], an instance as a whole, but the local diagram of locations does not declare stock observed"},
		{"in a sync", promotion(locations, core.Sync{Event: "MOVE", Guard: coretest.MustParse(t, "${locations[from].stock} = 0"), Targets: []core.Target{
			{Map: "locations", ID: "from", Event: "DEPART"}}}), "sync MOVE: it reads locations[from].stock"},
		{"in a constrain", constrained(locations, core.Constrain{Event: coretest.Ev("OPEN", coretest.Recv("loc")), Guard: coretest.MustParse(t, "@at(locations[loc], open)")}), "constrain OPEN: the construct `at` of locations[loc] and open"},
		{"in the key of an @at", halt("@at(locations[f(locations[loc].stock)], live)"), "locations[loc].stock"},
		{"in the key of an entry", halt("${locations[f(locations[loc].stock)].stock} = 0"), "locations[loc].stock"},
		{"in an argument of a function", halt("@eq(f(locations[loc].stock), 0)"), "locations[loc].stock"},
		{"in a hand-written edge's post", modes(locations, core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("HALT", coretest.Recv("loc")), Post: coretest.MustParse(t, "@eq(locations[loc].stock, 0)")}), "G --> H : HALT: it reads locations[loc].stock"},
		{"in the global start post", func() core.Promotion {
			p := promotion(locations)
			p.InitPost = coretest.MustParse(t, "@empty(locations') ∧ @eq(locations'[loc].stock, 0)")
			return p
		}(), "the global start edge: it reads locations'[loc].stock"},
		{"under an exists", halt("@exists(k : loc) (${locations[k].stock} = 0)"), "locations[…].stock"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			_, _, err := promote(c.p)

			// Assert
			coretest.AssertErrorContains(t, err, c.want)
		})
	}
}

func TestPromoteAcceptsAGlobalReadTheLocalDiagramDeclares(t *testing.T) {
	cases := []struct {
		name  string
		local *core.Diagram
		guard string
	}{
		{"existence", observedLocation(t), "@in(loc, locations) ∧ @notin(loc, locations)"},
		{"the domain", observedLocation(t), "@eq(locations, locations)"},
		{"a declared variable", observedLocation(t, "stock"), "${locations[loc].stock} = 0"},
		{"a state of a local diagram declaring nothing", location(t), "@at(locations[loc], open) ∧ ${locations[loc].stock} = 0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			p := modes(core.Family{Map: "locations", ID: "loc", Local: c.local},
				core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("HALT", coretest.Recv("loc")), Guard: coretest.MustParse(t, c.guard)})

			// Execute
			_, _, err := promote(p)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestHideKeepsTheObservations(t *testing.T) {
	// Setup
	d := observedLocation(t, "stock")

	// Execute
	hidden, err := core.Hide(d, []string{"OPEN"})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(d.Observes, hidden.Observes); diff != "" {
		t.Errorf("Observes (-want +got):\n%s", diff)
	}
}

func TestSliceKeepsTheObservationsOfTheStatesWithin(t *testing.T) {
	// Setup
	d := decoratedChain()
	d.Observes = &core.Observation{Observables: []core.Observable{
		{Name: "early", States: []string{"a", "b"}}, {Name: "n"}, {Name: "late", States: []string{"d"}}, {Name: "m"}}}

	// Execute
	got, err := core.Slice(d, []string{"a"}, 1)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := &core.Observation{Observables: []core.Observable{{Name: "early", States: []string{"a", "b"}}, {Name: "n"}, {Name: "late", States: []string{}}}}
	if diff := cmp.Diff(want, got.Diagram.Observes); diff != "" {
		t.Errorf("Observes (-want +got):\n%s", diff)
	}
}

func TestPromoteCarriesTheObservationIntoTheFamily(t *testing.T) {
	// Setup
	locations := core.Family{Map: "locations", ID: "loc", Local: observedLocation(t, "stock")}

	// Execute
	got, _, err := promote(promotion(locations))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := &core.Observation{Observables: []core.Observable{{Name: "live", States: []string{"open"}}, {Name: "stock"}}}
	if diff := cmp.Diff(want, got.Families[0].Observes); diff != "" {
		t.Errorf("observation (-want +got):\n%s", diff)
	}
}

func TestPromoteReadsAnInstanceAsAWholeWhenEveryVariableIsObserved(t *testing.T) {
	cases := map[string]*core.Diagram{
		"every variable declared": observedLocation(t, "stock"),
		"no declaration":          location(t),
	}
	for name, local := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			locations := core.Family{Map: "locations", ID: "loc", Local: local}
			p := modes(locations, core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("HALT", coretest.Recv("loc")), Guard: coretest.MustParse(t, "${locations[loc]} = 0")})

			// Execute
			_, _, err := promote(p)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
