package core

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ltsrefine"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// oneState is a diagram of one state holding vars, each of the type Bit,
// as is every field of its edges.
func oneState(t *testing.T, state string, vars []string, init string, edges ...Edge) *Diagram {
	d := &Diagram{States: []string{state}, Vars: map[string][]string{state: vars}, Init: state, InitPost: mustParse(t, init), Edges: edges}
	for _, v := range vars {
		if d.Types == nil {
			d.Types = map[string]types.Type{}
		}
		d.Types[v] = types.Named("Bit")
	}
	for _, e := range edges {
		if len(e.Event.Fields) == 0 {
			continue
		}
		if d.Channels == nil {
			d.Channels = map[string][]types.Type{}
		}
		d.Channels[e.Event.Channel] = slices.Repeat([]types.Type{types.Named("Bit")}, len(e.Event.Fields))
	}
	return d
}

func loop(t *testing.T, state string, e Event, guard, post string) Edge {
	return Edge{Src: state, Dst: state, Event: e, Guard: mustParse(t, guard), Post: mustParse(t, post)}
}

func ev(channel string, fields ...Field) Event { return Event{Channel: channel, Fields: fields} }
func recv(name string) Field                   { return Field{Name: name} }
func send(name string) Field                   { return Field{Send: true, Name: name} }

func bits() Env {
	return Env{
		Types: map[string][]Value{"Bit": {0, 1}},
		Atoms: map[string]func([]Value) bool{
			"#0 = 0":      func(a []Value) bool { return a[0] == 0 },
			"#0 = #1":     func(a []Value) bool { return a[0] == a[1] },
			"#0 = 1 - #1": func(a []Value) bool { return a[0] == 1-a[1].(int) },
			"#0 = 1":      func(a []Value) bool { return a[0] == 1 },
		},
	}
}

// lts written by hand: each transition is src, label, dst.
type tr struct {
	src   int
	label string
	dst   int
}

func handLTS(ts ...tr) *lts.LTS {
	l := lts.New(0)
	for _, t := range ts {
		l.Add(t.src, t.label, t.dst)
	}
	return l
}

func TestComposeIsTheParallelOfTheMeanings(t *testing.T) {
	producer := oneState(t, "p", []string{"n"}, "$n' = 0",
		loop(t, "p", ev("put", send("n")), "", "$n' = 1 - $n"),
		loop(t, "p", ev("idle"), "", "$n' = $n"))
	consumer := oneState(t, "c", []string{"got"}, "$got' = 0",
		loop(t, "c", ev("put", recv("v")), "", "$got' = $v"))
	pickyConsumer := oneState(t, "c", []string{"got"}, "$got' = 0",
		loop(t, "c", ev("put", recv("v")), "$v = 1", "$got' = $v"))
	listener := oneState(t, "l", []string{"m"}, "$m' = 0",
		loop(t, "l", ev("put", recv("w")), "", "$m' = $w"))
	echo := oneState(t, "e", []string{"m"}, "$m' = 0",
		loop(t, "e", ev("put", send("m")), "", "$m' = $m"))
	// Two switches each turning their own n on once: n is two variables.
	switchA := oneState(t, "a", []string{"n"}, "$n' = 0", loop(t, "a", ev("onA"), "$n = 0", "$n' = 1"))
	switchB := oneState(t, "b", []string{"n"}, "$n' = 0", loop(t, "b", ev("onB"), "$n = 0", "$n' = 1"))
	// The producer alternates put.0 and put.1, idling at will.
	alternating := handLTS(tr{0, "put.0", 1}, tr{0, "idle", 0}, tr{1, "put.1", 0}, tr{1, "idle", 1})
	cases := []struct {
		name string
		l, r *Diagram
		want *lts.LTS
	}{
		{"a send meets a receive", producer, consumer, alternating},
		{"a receive meets a send", consumer, producer, alternating},
		{"the receiver's guard reads the sent value", producer, pickyConsumer, handLTS(tr{0, "idle", 0})},
		{"two receives agree on one value", consumer, listener, handLTS(tr{0, "put.0", 0}, tr{0, "put.1", 0})},
		{"two sends agree on their values", producer, echo, handLTS(tr{0, "put.0", 1}, tr{0, "idle", 0}, tr{1, "idle", 1})},
		{"a state variable both sides hold is two variables", switchA, switchB, handLTS(tr{0, "onA", 1}, tr{0, "onB", 2}, tr{1, "onB", 3}, tr{2, "onA", 3})},
		// The right side sends its own y, renamed apart from the left side's.
		{"a variable a side sends is its own when both sides hold one of its name",
			oneState(t, "a", []string{"y"}, "$y' = 0"),
			oneState(t, "b", []string{"y"}, "$y' = 1", loop(t, "b", ev("say", send("y")), "", "$y' = $y")),
			handLTS(tr{0, "say.1", 0})},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup: the right side's n is renamed n2, of n's type.
			env := bits()
			env.Types["n2"] = env.Types["n"]
			env.Types["y2"] = env.Types["n"]

			// Execute
			composite, err := Compose(c.l, c.r, []string{"put"})
			if err != nil {
				t.Fatal(err)
			}
			got, err := Expand(composite, env)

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
		l, r *Diagram
		want string
	}{
		// Both receive; renaming the right side's w to the left side's v
		// would make it read its own state variable v.
		"a capture": {
			l:    oneState(t, "l", nil, "", loop(t, "l", ev("put", recv("v")), "", "")),
			r:    oneState(t, "r", []string{"v"}, "$v' = 0", loop(t, "r", ev("put", recv("w")), "", "$v' = $w")),
			want: "capture",
		},
		"two pairs of states with one ID": {
			l:    &Diagram{States: []string{"a_b", "a"}, Init: "a"},
			r:    &Diagram{States: []string{"c", "b_c"}, Init: "c"},
			want: "a_b_c",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Compose(c.l, c.r, []string{"put"})

			// Assert
			assertErrorContains(t, err, c.want)
		})
	}
}

func TestComposeRefusesAnInputFunctionOnAFieldTheOtherSideSends(t *testing.T) {
	// Setup: l takes start?job from Jobs; r sends start!m, so job is r's m.
	inputs := clause.Builtin{Op: clause.OpInputs, Function: "Jobs", Inputs: 1, Args: []clause.Term{clause.Free{Name: "n"}, clause.Free{Name: "job"}}}
	l := &Diagram{States: []string{"a"}, Vars: map[string][]string{"a": {"n"}}, Init: "a",
		Edges: []Edge{{Src: "a", Dst: "a", Event: ev("start", recv("job")), Guard: clause.And{Conjuncts: []clause.Formula{inputs}}}}}
	r := &Diagram{States: []string{"b"}, Vars: map[string][]string{"b": {"m"}}, Init: "b",
		Edges: []Edge{{Src: "b", Dst: "b", Event: ev("start", send("m"))}}}

	// Execute
	_, err := Compose(l, r, []string{"start"})

	// Assert
	var sent *SentInputError
	if !errors.As(err, &sent) || *sent != (SentInputError{Event: "start!m", Channel: "start", Field: "m", Function: "Jobs"}) {
		t.Fatalf("Compose error = %#v, want a SentInputError of Jobs on the field m of start", err)
	}
}

func TestComposeKeepsAStateWithoutVariables(t *testing.T) {
	// Setup: l steps from a to b on go while r, whose one state holds
	// nothing, stays.
	l := &Diagram{States: []string{"a", "b"}, Init: "a", Edges: []Edge{{Src: "a", Dst: "b", Event: ev("go")}}}
	r := &Diagram{States: []string{"r"}, Init: "r"}
	want := handLTS(tr{0, "go", 1})

	// Execute
	composite, err := Compose(l, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Expand(composite, bits())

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
	l := &Diagram{States: []string{"a", "b"}, Init: "a", Edges: []Edge{{Src: "a", Dst: "b", Event: ev("go")}}}
	r := &Diagram{States: []string{"r"}, Labels: map[string]string{"r": "待機"}, Init: "r"}
	wantStates := []string{"a_r", "b_r"}
	wantLabels := map[string]string{"a_r": "(a, 待機)", "b_r": "(b, 待機)"}

	// Execute
	got, err := Compose(l, r, nil)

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
	l := &Diagram{States: []string{"a"}, Init: "a", Assumes: []Assumption{{ID: "p", Text: "P"}}}
	r := &Diagram{States: []string{"b"}, Init: "b", Assumes: []Assumption{{ID: "q", Text: "Q"}}}
	want := []Assumption{{ID: "p", Text: "P"}, {ID: "q", Text: "Q"}}

	// Execute
	got, err := Compose(l, r, nil)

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
	l := &Diagram{States: []string{"s0"}, Vars: map[string][]string{"s0": {"y"}}, Init: "s0", Edges: []Edge{{Src: "s0", Dst: "s0", Event: Event{Channel: "c", Fields: []Field{{Name: "x"}, {Send: true, Name: "y"}}}}}}
	r := &Diagram{States: []string{"t0"}, Vars: map[string][]string{"t0": {}}, Init: "t0", Edges: []Edge{{Src: "t0", Dst: "t0", Event: Event{Channel: "c", Fields: []Field{{Send: true, Name: "y"}, {Name: "x"}}}}}}

	// Execute
	_, err := Compose(l, r, []string{"c"})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "renaming x to y would capture y") {
		t.Fatalf("Compose error = %v, want the renaming of x to y refused as capturing y", err)
	}
}

func TestTypesDeclaredRefusesAnEventThatRepeatsAFieldName(t *testing.T) {
	// Setup: a diagram no well-formedness check has read, as a promotion builds.
	d := &Diagram{States: []string{"s0"}, Vars: map[string][]string{"s0": {}}, Init: "s0",
		Channels: map[string][]types.Type{"c": {types.Named("Bit"), types.Named("Bit")}},
		Edges:    []Edge{{Src: "s0", Dst: "s0", Event: Event{Channel: "c", Fields: []Field{{Name: "x"}, {Send: true, Name: "x"}}}}}}

	// Execute
	err := TypesDeclared(d)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "c?x!x repeats the field x") {
		t.Fatalf("TypesDeclared error = %v, want c?x!x refused for repeating x", err)
	}
}

func TestComposeTerminatesAsCSPDoesOnceBothSidesHave(t *testing.T) {
	// a → STOP □ SKIP, its step to termination a τ edge to a state that
	// only terminates (docs/CLAUSE_DESIGN.md)
	orSkip := &Diagram{States: []string{"p", "stop", "p_done"}, Init: "p",
		Edges: []Edge{{Src: "p", Dst: "stop", Event: ev("a")}, {Src: "p", Dst: "p_done", Event: Event{Channel: Tau}}},
		Ends:  []End{{Src: "p_done"}}}
	// a → SKIP
	thenSkip := &Diagram{States: []string{"q", "done"}, Init: "q",
		Edges: []Edge{{Src: "q", Dst: "done", Event: ev("a")}},
		Ends:  []End{{Src: "done"}}}
	// SKIP
	skip := &Diagram{States: []string{"s"}, Init: "s", Ends: []End{{Src: "s"}}}
	// b → SKIP
	bThenSkip := &Diagram{States: []string{"q", "done"}, Init: "q",
		Edges: []Edge{{Src: "q", Dst: "done", Event: ev("b")}},
		Ends:  []End{{Src: "done"}}}
	cases := []struct {
		name string
		l, r *Diagram
		want *lts.LTS
	}{
		// The left side may terminate first, alone, and the right side then
		// waits for a forever.
		{"one side terminating alone may deadlock the other", orSkip, thenSkip, handLTS(tr{0, "a", 1}, tr{0, lts.Tau, 2})},
		{"✓ happens once both sides have terminated", skip, bThenSkip, handLTS(tr{0, "b", 1}, tr{1, lts.Tick, 2})},
		{"a side that never terminates keeps ✓ from happening", skip, oneState(t, "x", nil, "", loop(t, "x", ev("b"), "", "")), handLTS(tr{0, "b", 0})},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup: the right side's n is renamed n2, of n's type.
			env := bits()
			env.Types["n2"] = env.Types["n"]

			// Execute
			composite, err := Compose(c.l, c.r, []string{"a"})
			if err != nil {
				t.Fatal(err)
			}
			got, err := Expand(composite, env)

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
	l := &Diagram{States: []string{"a", "a1", "a2"}, Init: "a",
		Edges: []Edge{{Src: "a", Dst: "a1", Event: ev("x")}, {Src: "a", Dst: "a2", Event: ev("y")}},
		Ends:  []End{{Src: "a1"}, {Src: "a2"}}}
	r := &Diagram{States: []string{"b", "b1"}, Init: "b",
		Edges: []Edge{{Src: "b", Dst: "b1", Event: ev("z")}},
		Ends:  []End{{Src: "b1"}, {Src: "b1"}}}
	wantStates := []string{"a_b", "a_b1", "a1_b", "a1_b1", "a2_b", "a2_b1"}
	wantEnds := []End{{Src: "a1_b1"}, {Src: "a2_b1"}}

	// Execute
	got, err := Compose(l, r, nil)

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
	l := &Diagram{States: []string{"a0", "a1"}, Vars: map[string][]string{}, Init: "a0",
		Families: []FamilyStates{{Map: "xs", Blocks: map[string]string{"a0": "a0Xs"}}}}
	r := &Diagram{States: []string{"b0", "b1"}, Vars: map[string][]string{}, Init: "b0",
		Families: []FamilyStates{{Map: "ys", Blocks: map[string]string{"b1": "b1Ys"}}}}

	// Execute
	d, err := Compose(l, r, nil)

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
		l, r    PostMode
		want    PostMode
		wantErr string
	}{
		"both in predicate": {l: PostModePredicate, r: PostModePredicate, want: PostModePredicate},
		"in two post modes": {l: PostModePredicate, r: PostModeNextStateFunc, wantErr: "one operand's posts read in the post mode predicate, the other's in next-state-func"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			l := &Diagram{PostMode: c.l, States: []string{"a"}, Init: "a", Vars: map[string][]string{}}
			r := &Diagram{PostMode: c.r, States: []string{"b"}, Init: "b", Vars: map[string][]string{}}

			// Execute
			got, err := Compose(l, r, nil)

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
