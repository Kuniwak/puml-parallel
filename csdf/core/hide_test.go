package core_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coresem"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ltsrefine"
)

func TestHideIsTheHidingOfTheMeaning(t *testing.T) {
	cases := []struct {
		name string
		d    *core.Diagram
		want *lts.LTS
	}{
		{"a received field is chosen inside", coretest.OneState(t, "c", []string{"got"}, "$got' = 0",
			coretest.Loop(t, "c", coretest.Ev("put", coretest.Recv("v")), "", "$got' = $v"),
			coretest.Loop(t, "c", coretest.Ev("show", coretest.Send("got")), "", "$got' = $got")),
			// got is 0 at 0 and 1 at 1; τ sets it to either.
			coretest.HandLTS(coretest.Tr(0, "show.0", 0), coretest.Tr(0, lts.Tau, 0), coretest.Tr(0, lts.Tau, 1), coretest.Tr(1, "show.1", 1), coretest.Tr(1, lts.Tau, 0), coretest.Tr(1, lts.Tau, 1))},
		{"the guard and the post agree on the value chosen", coretest.OneState(t, "c", []string{"got"}, "$got' = 0",
			coretest.Loop(t, "c", coretest.Ev("put", coretest.Recv("v")), "$v = 1", "$got' = $v"),
			coretest.Loop(t, "c", coretest.Ev("show", coretest.Send("got")), "", "$got' = $got")),
			coretest.HandLTS(coretest.Tr(0, "show.0", 0), coretest.Tr(0, lts.Tau, 1), coretest.Tr(1, "show.1", 1), coretest.Tr(1, lts.Tau, 1))},
		{"a sent field is dropped", coretest.OneState(t, "p", []string{"n"}, "$n' = 0",
			coretest.Loop(t, "p", coretest.Ev("put", coretest.Send("n")), "", "$n' = 1 - $n"),
			coretest.Loop(t, "p", coretest.Ev("show", coretest.Send("n")), "", "$n' = $n")),
			coretest.HandLTS(coretest.Tr(0, "show.0", 0), coretest.Tr(0, lts.Tau, 1), coretest.Tr(1, "show.1", 1), coretest.Tr(1, lts.Tau, 0))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			env := coretest.Bits()

			// Execute
			hidden, err := core.Hide(c.d, []string{"put"})
			if err != nil {
				t.Fatal(err)
			}
			got, err := coresem.Expand(hidden, env)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if err := hidden.WellFormed(); err != nil {
				t.Errorf("WellFormed() = %v, want what Hide builds well formed", err)
			}
			if !ltsrefine.StableFailuresEqual(got, c.want) {
				t.Errorf("not stable-failures equivalent:\ngot  %#v\nwant %#v", got.Trans, c.want.Trans)
			}
		})
	}
}

func TestHideKeepsWhereTheStartEdgeWasDrawn(t *testing.T) {
	// Setup
	drawn := []core.Position{{File: "a.puml", Line: 3}}
	d := &core.Diagram{States: []string{"s"}, Vars: map[string][]string{"s": nil}, Init: "s", InitDrawn: drawn}

	// Execute
	got, err := core.Hide(d, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if core.Where(got.InitDrawn) != core.Where(drawn) {
		t.Errorf("got %v, want %v", got.InitDrawn, drawn)
	}
}
