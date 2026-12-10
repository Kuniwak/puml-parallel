package core_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coresem"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ltsrefine"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

func TestComposeIsTheParallelOfTheMeanings(t *testing.T) {
	producer := coretest.OneState(t, "p", []string{"n"}, "$n' = 0",
		coretest.Loop(t, "p", coretest.Ev("put", coretest.Send("n")), "", "$n' = 1 - $n"),
		coretest.Loop(t, "p", coretest.Ev("idle"), "", "$n' = $n"))
	consumer := coretest.OneState(t, "c", []string{"got"}, "$got' = 0",
		coretest.Loop(t, "c", coretest.Ev("put", coretest.Recv("v")), "", "$got' = $v"))
	pickyConsumer := coretest.OneState(t, "c", []string{"got"}, "$got' = 0",
		coretest.Loop(t, "c", coretest.Ev("put", coretest.Recv("v")), "$v = 1", "$got' = $v"))
	listener := coretest.OneState(t, "l", []string{"m"}, "$m' = 0",
		coretest.Loop(t, "l", coretest.Ev("put", coretest.Recv("w")), "", "$m' = $w"))
	echo := coretest.OneState(t, "e", []string{"m"}, "$m' = 0",
		coretest.Loop(t, "e", coretest.Ev("put", coretest.Send("m")), "", "$m' = $m"))
	// Two switches each turning their own n on once: n is two variables.
	switchA := coretest.OneState(t, "a", []string{"n"}, "$n' = 0", coretest.Loop(t, "a", coretest.Ev("onA"), "$n = 0", "$n' = 1"))
	switchB := coretest.OneState(t, "b", []string{"n"}, "$n' = 0", coretest.Loop(t, "b", coretest.Ev("onB"), "$n = 0", "$n' = 1"))
	// The producer alternates put.0 and put.1, idling at will.
	alternating := coretest.HandLTS(coretest.Tr(0, "put.0", 1), coretest.Tr(0, "idle", 0), coretest.Tr(1, "put.1", 0), coretest.Tr(1, "idle", 1))
	cases := []struct {
		name string
		l, r *core.Diagram
		want *lts.LTS
	}{
		{"a send meets a receive", producer, consumer, alternating},
		{"a receive meets a send", consumer, producer, alternating},
		{"the receiver's guard reads the sent value", producer, pickyConsumer, coretest.HandLTS(coretest.Tr(0, "idle", 0))},
		{"two receives agree on one value", consumer, listener, coretest.HandLTS(coretest.Tr(0, "put.0", 0), coretest.Tr(0, "put.1", 0))},
		{"two sends agree on their values", producer, echo, coretest.HandLTS(coretest.Tr(0, "put.0", 1), coretest.Tr(0, "idle", 0), coretest.Tr(1, "idle", 1))},
		{"a state variable both sides hold is two variables", switchA, switchB, coretest.HandLTS(coretest.Tr(0, "onA", 1), coretest.Tr(0, "onB", 2), coretest.Tr(1, "onB", 3), coretest.Tr(2, "onA", 3))},
		// The right side sends its own y, renamed apart from the left side's.
		{"a variable a side sends is its own when both sides hold one of its name",
			coretest.OneState(t, "a", []string{"y"}, "$y' = 0"),
			coretest.OneState(t, "b", []string{"y"}, "$y' = 1", coretest.Loop(t, "b", coretest.Ev("say", coretest.Send("y")), "", "$y' = $y")),
			coretest.HandLTS(coretest.Tr(0, "say.1", 0))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup: the right side's n is renamed n2, of n's type.
			env := coretest.Bits()
			env.Types["n2"] = env.Types["n"]
			env.Types["y2"] = env.Types["n"]

			// Execute
			composite, err := core.Compose(c.l, c.r, []string{"put"})
			if err != nil {
				t.Fatal(err)
			}
			got, err := coresem.Expand(composite, env)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !ltsrefine.StableFailuresEqual(got, c.want) {
				t.Errorf("not stable-failures equivalent:\ngot  %#v\nwant %#v", got.Trans, c.want.Trans)
			}
		})
	}
}

func TestComposeRefuses(t *testing.T) {
	cases := map[string]struct {
		l, r *core.Diagram
		want string
	}{
		// Both receive; renaming the right side's w to the left side's v
		// would make it read its own state variable v.
		"a capture": {
			l:    coretest.OneState(t, "l", nil, "", coretest.Loop(t, "l", coretest.Ev("put", coretest.Recv("v")), "", "")),
			r:    coretest.OneState(t, "r", []string{"v"}, "$v' = 0", coretest.Loop(t, "r", coretest.Ev("put", coretest.Recv("w")), "", "$v' = $w")),
			want: "capture",
		},
		"two pairs of states with one ID": {
			l:    &core.Diagram{States: []string{"a_b", "a"}, Init: "a"},
			r:    &core.Diagram{States: []string{"c", "b_c"}, Init: "c"},
			want: "a_b_c",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := core.Compose(c.l, c.r, []string{"put"})

			// Assert
			coretest.AssertErrorContains(t, err, c.want)
		})
	}
}

func TestComposeRefusesAnInputFunctionOnAFieldTheOtherSideSends(t *testing.T) {
	// Setup: l takes start?job from Jobs; r sends start!m, so job is r's m.
	inputs := clause.Builtin{Op: clause.OpInputs, Function: "Jobs", Inputs: 1, Args: []clause.Term{clause.Free{Name: "n"}, clause.Free{Name: "job"}}}
	l := &core.Diagram{States: []string{"a"}, Vars: map[string][]string{"a": {"n"}}, Init: "a",
		Edges: []core.Edge{{Src: "a", Dst: "a", Event: coretest.Ev("start", coretest.Recv("job")), Guard: clause.And{Conjuncts: []clause.Formula{inputs}}}}}
	r := &core.Diagram{States: []string{"b"}, Vars: map[string][]string{"b": {"m"}}, Init: "b",
		Edges: []core.Edge{{Src: "b", Dst: "b", Event: coretest.Ev("start", coretest.Send("m"))}}}

	// Execute
	_, err := core.Compose(l, r, []string{"start"})

	// Assert
	var sent *core.SentInputError
	if !errors.As(err, &sent) || *sent != (core.SentInputError{Event: "start!m", Channel: "start", Field: "m", Function: "Jobs"}) {
		t.Fatalf("Compose error = %#v, want a SentInputError of Jobs on the field m of start", err)
	}
}

func TestComposeKeepsAStateWithoutVariables(t *testing.T) {
	// Setup: l steps from a to b on go while r, whose one state holds
	// nothing, stays.
	l := &core.Diagram{States: []string{"a", "b"}, Init: "a", Edges: []core.Edge{{Src: "a", Dst: "b", Event: coretest.Ev("go")}}}
	r := &core.Diagram{States: []string{"r"}, Init: "r"}
	want := coretest.HandLTS(coretest.Tr(0, "go", 1))

	// Execute
	composite, err := core.Compose(l, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := coresem.Expand(composite, coretest.Bits())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !ltsrefine.StableFailuresEqual(got, want) {
		t.Errorf("not stable-failures equivalent: %#v", got.Trans)
	}
}

func TestComposeNamesItsStatesAsCsdfparallelDid(t *testing.T) {
	// Setup: the right side labels its state; the left side does not.
	l := &core.Diagram{States: []string{"a", "b"}, Init: "a", Edges: []core.Edge{{Src: "a", Dst: "b", Event: coretest.Ev("go")}}}
	r := &core.Diagram{States: []string{"r"}, Labels: map[string]string{"r": "待機"}, Init: "r"}
	wantStates := []string{"a_r", "b_r"}
	wantLabels := map[string]string{"a_r": "(a, 待機)", "b_r": "(b, 待機)"}

	// Execute
	got, err := core.Compose(l, r, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(wantStates, got.States); diff != "" {
		t.Errorf("States (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantLabels, got.Labels); diff != "" {
		t.Errorf("Labels (-want +got):\n%s", diff)
	}
	if got.Init != "a_r" || got.Edges[0].Src != "a_r" || got.Edges[0].Dst != "b_r" {
		t.Errorf("Init %s, edge %s --> %s", got.Init, got.Edges[0].Src, got.Edges[0].Dst)
	}
}

func TestComposeCarriesTheAssumeNotesOfBoth(t *testing.T) {
	// Setup
	l := &core.Diagram{States: []string{"a"}, Init: "a", Assumes: []core.Assumption{{ID: "p", Text: "P"}}}
	r := &core.Diagram{States: []string{"b"}, Init: "b", Assumes: []core.Assumption{{ID: "q", Text: "Q"}}}
	want := []core.Assumption{{ID: "p", Text: "P"}, {ID: "q", Text: "Q"}}

	// Execute
	got, err := core.Compose(l, r, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got.Assumes); diff != "" {
		t.Errorf("Assumes (-want +got):\n%s", diff)
	}
}

func TestComposeRefusesByCaptureFieldsThatWouldMeetUnderOneName(t *testing.T) {
	// Setup: synchronising c?x!y with c!y?x would name both fields of the
	// composite y; renaming x to y is refused as capturing y.
	l := &core.Diagram{States: []string{"s0"}, Vars: map[string][]string{"s0": {"y"}}, Init: "s0", Edges: []core.Edge{{Src: "s0", Dst: "s0", Event: core.Event{Channel: "c", Fields: []core.Field{{Name: "x"}, {Send: true, Name: "y"}}}}}}
	r := &core.Diagram{States: []string{"t0"}, Vars: map[string][]string{"t0": {}}, Init: "t0", Edges: []core.Edge{{Src: "t0", Dst: "t0", Event: core.Event{Channel: "c", Fields: []core.Field{{Send: true, Name: "y"}, {Name: "x"}}}}}}

	// Execute
	_, err := core.Compose(l, r, []string{"c"})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "renaming x to y would capture y") {
		t.Fatalf("Compose error = %v, want the renaming of x to y refused as capturing y", err)
	}
}

func TestTypesDeclaredRefusesAnEventThatRepeatsAFieldName(t *testing.T) {
	// Setup: a diagram no well-formedness check has read, as a promotion builds.
	d := &core.Diagram{States: []string{"s0"}, Vars: map[string][]string{"s0": {}}, Init: "s0",
		Channels: map[string][]types.Type{"c": {types.Named("Bit"), types.Named("Bit")}},
		Edges:    []core.Edge{{Src: "s0", Dst: "s0", Event: core.Event{Channel: "c", Fields: []core.Field{{Name: "x"}, {Send: true, Name: "x"}}}}}}

	// Execute
	err := core.TypesDeclared(d)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "c?x!x repeats the field x") {
		t.Fatalf("TypesDeclared error = %v, want c?x!x refused for repeating x", err)
	}
}

func TestComposeTerminatesAsCSPDoesOnceBothSidesHave(t *testing.T) {
	// a → STOP □ SKIP, its step to termination a τ edge to a state that
	// only terminates (docs/CLAUSE_DESIGN.md)
	orSkip := &core.Diagram{States: []string{"p", "stop", "p_done"}, Init: "p",
		Edges: []core.Edge{{Src: "p", Dst: "stop", Event: coretest.Ev("a")}, {Src: "p", Dst: "p_done", Event: core.Event{Channel: core.Tau}}},
		Ends:  []core.End{{Src: "p_done"}}}
	// a → SKIP
	thenSkip := &core.Diagram{States: []string{"q", "done"}, Init: "q",
		Edges: []core.Edge{{Src: "q", Dst: "done", Event: coretest.Ev("a")}},
		Ends:  []core.End{{Src: "done"}}}
	// SKIP
	skip := &core.Diagram{States: []string{"s"}, Init: "s", Ends: []core.End{{Src: "s"}}}
	// b → SKIP
	bThenSkip := &core.Diagram{States: []string{"q", "done"}, Init: "q",
		Edges: []core.Edge{{Src: "q", Dst: "done", Event: coretest.Ev("b")}},
		Ends:  []core.End{{Src: "done"}}}
	cases := []struct {
		name string
		l, r *core.Diagram
		want *lts.LTS
	}{
		// The left side may terminate first, alone, and the right side then
		// waits for a forever.
		{"one side terminating alone may deadlock the other", orSkip, thenSkip, coretest.HandLTS(coretest.Tr(0, "a", 1), coretest.Tr(0, lts.Tau, 2))},
		{"✓ happens once both sides have terminated", skip, bThenSkip, coretest.HandLTS(coretest.Tr(0, "b", 1), coretest.Tr(1, lts.Tick, 2))},
		{"a side that never terminates keeps ✓ from happening", skip, coretest.OneState(t, "x", nil, "", coretest.Loop(t, "x", coretest.Ev("b"), "", "")), coretest.HandLTS(coretest.Tr(0, "b", 0))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup: the right side's n is renamed n2, of n's type.
			env := coretest.Bits()
			env.Types["n2"] = env.Types["n"]

			// Execute
			composite, err := core.Compose(c.l, c.r, []string{"a"})
			if err != nil {
				t.Fatal(err)
			}
			got, err := coresem.Expand(composite, env)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !ltsrefine.StableFailuresEqual(got, c.want) {
				t.Errorf("not stable-failures equivalent:\ngot  %#v\nwant %#v", got.Trans, c.want.Trans)
			}
		})
	}
}

func TestComposeEndsAtEachPairOfStatesThatOnlyTerminate(t *testing.T) {
	// Setup: each side ends at either of two states, and synchronises on
	// nothing.
	l := &core.Diagram{States: []string{"a", "a1", "a2"}, Init: "a",
		Edges: []core.Edge{{Src: "a", Dst: "a1", Event: coretest.Ev("x")}, {Src: "a", Dst: "a2", Event: coretest.Ev("y")}},
		Ends:  []core.End{{Src: "a1"}, {Src: "a2"}}}
	r := &core.Diagram{States: []string{"b", "b1"}, Init: "b",
		Edges: []core.Edge{{Src: "b", Dst: "b1", Event: coretest.Ev("z")}},
		Ends:  []core.End{{Src: "b1"}, {Src: "b1"}}}
	wantStates := []string{"a_b", "a_b1", "a1_b", "a1_b1", "a2_b", "a2_b1"}
	wantEnds := []core.End{{Src: "a1_b1"}, {Src: "a2_b1"}}

	// Execute
	got, err := core.Compose(l, r, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(wantStates, got.States); diff != "" {
		t.Errorf("States (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantEnds, got.Ends); diff != "" {
		t.Errorf("Ends (-want +got):\n%s", diff)
	}
	if err := got.WellFormed(); err != nil {
		t.Errorf("WellFormed() = %v, want the composite well-formed", err)
	}
}

func TestComposeMovesTheBlocksOfEachFamilyToThePairsOfItsStates(t *testing.T) {
	// Setup
	l := &core.Diagram{States: []string{"a0", "a1"}, Vars: map[string][]string{}, Init: "a0",
		Families: []core.FamilyStates{{Map: "xs", Blocks: map[string]string{"a0": "a0Xs"}}}}
	r := &core.Diagram{States: []string{"b0", "b1"}, Vars: map[string][]string{}, Init: "b0",
		Families: []core.FamilyStates{{Map: "ys", Blocks: map[string]string{"b1": "b1Ys"}}}}

	// Execute
	d, err := core.Compose(l, r, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]map[string]string{}
	for _, f := range d.Families {
		got[f.Map] = f.Blocks
	}
	want := map[string]map[string]string{
		"xs": {"a0_b0": "a0_b0Xs", "a0_b1": "a0_b1Xs"},
		"ys": {"a0_b1": "a0_b1Ys", "a1_b1": "a1_b1Ys"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("the blocks (-want +got):\n%s", diff)
	}
}

// A composite's posts read as its operands' do; two operands whose posts
// read in different modes have none, one post reading in two ways.
func TestComposeTakesThePostModeOfItsOperands(t *testing.T) {
	cases := map[string]struct {
		l, r    core.PostMode
		want    core.PostMode
		wantErr string
	}{
		"both in predicate": {l: core.PostModePredicate, r: core.PostModePredicate, want: core.PostModePredicate},
		"in two post modes": {l: core.PostModePredicate, r: core.PostModeNextStateFunc, wantErr: "one operand's posts read in the post mode predicate, the other's in next-state-func"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			l := &core.Diagram{PostMode: c.l, States: []string{"a"}, Init: "a", Vars: map[string][]string{}}
			r := &core.Diagram{PostMode: c.r, States: []string{"b"}, Init: "b", Vars: map[string][]string{}}

			// Execute
			got, err := core.Compose(l, r, nil)

			// Assert
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("got %v, want an error mentioning %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.PostMode != c.want {
				t.Errorf("got %s, want %s", got.PostMode, c.want)
			}
		})
	}
}
