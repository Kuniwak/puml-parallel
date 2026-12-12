package coreio_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/composition"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// stock is a local diagram of next-state functions: OPEN creates an
// instance by one, ARRIVE steps it by another, DEPART keeps it by an
// omitted post, and CLOSE deletes it.
const stock = `@startuml
state "なし" as none
state "空き" as free
free : n ; N
[*] --> none
none --> free : OPEN ; ; Open()
free --> free : ARRIVE ; ; Arrive($n)
free --> free : DEPART ; $n > 0
free --> none : CLOSE ; $n == 0
' CSDF-POST-MODE next-state-func
@enduml
`

// stocks is a global diagram of next-state functions promoting stock.
const stocks = `@startuml
state "稼働中" as running {
  state "stocks : (k : K) ⇸ Stock" as rs <<promote>> {
    !include S.puml
  }
}
[*] --> running
' CSDF-POST-MODE next-state-func
@enduml
`

// postOf is the post of the edge of d on channel.
func postOf(t *testing.T, d *core.Diagram, channel string) clause.And {
	t.Helper()
	for _, e := range d.Edges {
		if e.Event.Channel == channel {
			return e.Post
		}
	}
	t.Fatalf("no edge on %s", channel)
	return clause.And{}
}

func hintsOf(t *testing.T, d *core.Diagram, channel string) core.Hints {
	t.Helper()
	for _, e := range d.Edges {
		if e.Event.Channel == channel {
			return e.Hints
		}
	}
	t.Fatalf("no edge on %s", channel)
	return core.Hints{}
}

func TestExpandTreeOfNextStateFunctionsIsInThatPostMode(t *testing.T) {
	// Execute
	d, _, err := coreio.ReadExpandedBytes("test.puml", strings.NewReader(stocks), coreio.SourcesIncluder(map[string]string{"S.puml": stock}), coreio.NoLift)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d.PostMode != core.PostModeNextStateFunc {
		t.Errorf("got %s, want next-state-func", d.PostMode)
	}
}

// atomOf is the atom of the parts ps, each a string of text or a hole's
// term.
func atomOf(ps ...any) clause.Atom {
	var parts []clause.Part
	for _, p := range ps {
		if text, ok := p.(string); ok {
			parts = append(parts, clause.Text(text))
		} else {
			parts = append(parts, clause.Hole{Term: p.(clause.Term)})
		}
	}
	return clause.Atom{Parts: parts}
}

// withController is stocks whose mode holds c, started by start and
// stepped by the edge tick.
func withController(start, tick string) string {
	return strings.Replace(stocks, "[*] --> running\n", "running : c ; N\n[*] --> running"+start+"\n"+tick, 1)
}

// one is the and of the one formula f.
func one(f clause.Formula) clause.And { return clause.And{Conjuncts: []clause.Formula{f}} }

// A local next-state function is promoted into the next-state term of what
// its edge does to its instance, its holes the local names, and the term
// is the whole post; a controller's returns its own variables, never the
// maps, and so does its start, the maps starting empty by the meaning of
// promotion (docs/NEXT_STATE_FUNCTIONS.md, Promotion).
func TestExpandTreePromotesEachNextStateFunctionIntoOneTerm(t *testing.T) {
	n, c := clause.Free{Name: "n"}, clause.Free{Name: "c"}
	term := func(op clause.PromoteOp, source, target string, body ...clause.Formula) clause.And {
		p := clause.Promote{Op: op, Body: clause.And{Conjuncts: body}, Map: clause.Free{Name: "stocks"}, Key: clause.Free{Name: "k"}, Source: source, Target: target}
		if op != clause.OpRemove {
			p.Locals = []string{"n"}
		}
		return one(p)
	}
	cases := map[string]struct {
		global, local string
		channel       string // the edge whose post is asked, "" for the start
		want          clause.And
	}{
		"a creation, into a create": {
			global: stocks, local: stock, channel: "OPEN",
			want: term(clause.OpCreate, "", "free", atomOf("Open()"))},
		"a step, into a promote": {
			global: stocks, local: stock, channel: "ARRIVE",
			want: term(clause.OpPromote, "free", "free", atomOf("Arrive(", n, ")"))},
		"a step omitting its post, into a promote of no body": {
			global: stocks, local: stock, channel: "DEPART",
			want: term(clause.OpPromote, "free", "free")},
		"a deletion, into a remove": {
			global: stocks, local: stock, channel: "CLOSE",
			want: term(clause.OpRemove, "free", "")},
		"a step sending a variable of its instance": {
			global: stocks, local: strings.Replace(stock, "free --> none", "free --> free : REPORT!n ; ; Report($n)\nnote as channels\n  channel REPORT : N\nend note\nfree --> none", 1), channel: "REPORT",
			want: term(clause.OpPromote, "free", "free", atomOf("Report(", n, ")"))},
		"the controller's function, into its own variables": {
			global: withController(" : Zero()", "running --> running : TICK ; ; Tick($c)\n"), local: stock, channel: "TICK",
			want: one(atomOf("Tick(", c, ")"))},
		"the controller's function omitted, the identity": {
			global: withController(" : Zero()", "running --> running : TICK\n"), local: stock, channel: "TICK",
			want: clause.And{}},
		"the controller's start, into its own variables": {
			global: withController(" : Zero()", ""), local: stock,
			want: one(atomOf("Zero()"))},
		"a start of no controller variable omitting its post": {
			global: stocks, local: stock,
			want: clause.And{}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			d, _, err := coreio.ReadExpandedBytes("test.puml", strings.NewReader(tc.global), coreio.SourcesIncluder(map[string]string{"S.puml": tc.local}), coreio.NoLift)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			post := d.InitPost
			if tc.channel != "" {
				post = postOf(t, d, tc.channel)
			}
			if diff := cmp.Diff(tc.want, post); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

// A sync joins the results of next-state functions, which step S6 brings
// (docs/NEXT_STATE_FUNCTIONS.md, Order of implementation): until then it is
// refused, not read as a conjunction. A start omitting its post keeps
// nothing, there being no state before it.
func TestExpandTreeRefusesWhatNoNextStateFunctionGives(t *testing.T) {
	cases := map[string]struct {
		global, want string
	}{
		"a sync": {
			global: strings.Replace(stocks, "[*] --> running\n", "[*] --> running\nnote as n\n  sync MOVE : stocks(a).DEPART, stocks(b).ARRIVE\nend note\n", 1),
			want:   "sync MOVE: a sync of next-state functions is not supported yet"},
		"a local variable named like a map": {
			global: strings.Replace(stocks, "stocks : (k", "n : (k", 1),
			want:   "the local variable n of n is named like a state variable of the global diagram, which the next-state term would read as both"},
		"a local variable named like a controller variable": {
			global: strings.Replace(withController(" : Zero()", ""), "running : c ; N", "running : n ; N", 1),
			want:   "the local variable n of stocks is named like a state variable of the global diagram, which the next-state term would read as both"},
		"a start omitting its post to a mode holding a variable": {
			global: withController("", ""),
			want:   "the start edge to running: an omitted post keeps nothing at the start, and running holds c"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, _, err := coreio.ReadExpandedBytes("test.puml", strings.NewReader(tc.global), coreio.SourcesIncluder(map[string]string{"S.puml": stock}), coreio.NoLift)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want an error mentioning %q", err, tc.want)
			}
		})
	}
}

// reportingStock is stock with a step sending a field; DEPART omits its
// post, the identity, which promotion writes as a term of no body.
const reportingStock = `@startuml
state "なし" as none
state "空き" as free
free : n ; N
[*] --> none
none --> free : OPEN ; ; Open()
free --> free : ARRIVE ; ; Arrive($n)
free --> free : DEPART ; $n > 0
free --> free : REPORT!n ; ; Report($n)
note as channels
  channel REPORT : N
end note
free --> none : CLOSE ; $n == 0
' CSDF-POST-MODE next-state-func
@enduml
`

// goStocks is stocks in the Go glue's language, its controller holding c,
// started by Zero() and stepped by TICK.
const goStocks = `@startuml
' CSDF-LANGUAGE go 2
state "稼働中" as running {
  state "stocks : (k : K) ⇸ Stock" as rs <<promote>> {
    !include S.puml
  }
}
running : c ; N
[*] --> running : Zero()
running --> running : TICK ; ; Tick($c)
' CSDF-POST-MODE next-state-func
@enduml
`

// The expansion of next-state functions, written through a glue, reads
// back as it was: each term its marker with its local states, the apply it
// wraps rebuilt from the family's block and the event
// (docs/NEXT_STATE_FUNCTIONS.md, Promotion).
func TestWrittenExpansionOfNextStateFunctionsReadsBackAsItWas(t *testing.T) {
	// Setup
	d, _, err := coreio.ReadExpandedBytes("test.puml", strings.NewReader(goStocks), coreio.SourcesIncluder(map[string]string{"S.puml": reportingStock}), coreio.NoLift)
	if err != nil {
		t.Fatal(err)
	}
	text, err := composition.Expansion{Read: d}.PUML(rendering.ComposingWith(markers.Glue{}))
	if err != nil {
		t.Fatal(err)
	}
	tree, err := csdf.Parse("test.puml", strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := coreio.LowerAccepting("test.puml", tree, rendering.LiftWith(markers.Glue{}), core.AllPostModes)

	// Assert
	if err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	if diff := cmp.Diff(d.InitPost, got.InitPost); diff != "" {
		t.Errorf("start (-want +got):\n%s", diff)
	}
	for _, e := range d.Edges {
		if diff := cmp.Diff(e.Hints, hintsOf(t, got, e.Event.Channel)); diff != "" {
			t.Errorf("%s hints (-want +got):\n%s", e.Event.Channel, diff)
		}
		if diff := cmp.Diff(e.Post, postOf(t, got, e.Event.Channel)); diff != "" {
			t.Errorf("%s (-want +got):\n%s", e.Event.Channel, diff)
		}
	}
}

// A next-state term read back has the apply its body is and the local
// names it binds rebuilt from the family of its map; a remove is as it is.
func TestElaborateTermRebuildsATermFromTheFamilyOfItsMap(t *testing.T) {
	n := clause.Free{Name: "n"}
	families := []core.FamilyStates{{Map: "cs", Init: "none", States: []string{"none", "idle"}, Vars: map[string][]string{"idle": {"n"}}}}
	edge := core.Edge{Src: "running", Dst: "running", Event: core.Event{Channel: "REPORT", Fields: []core.Field{{Name: "k"}, {Name: "r", Send: true}}}, Drawn: []core.Position{{File: "test.puml", Line: 9}}}
	term := func(op clause.PromoteOp, m string, body ...clause.Formula) clause.Promote {
		return clause.Promote{Op: op, Body: clause.And{Conjuncts: body}, Map: clause.Free{Name: m}, Key: clause.Free{Name: "k"}, Source: "idle", Target: "idle"}
	}
	tests := map[string]struct {
		term    clause.Promote
		want    clause.And
		wantErr string
	}{
		"a promote, its body an apply binding the target's variables alone": {
			term: term(clause.OpPromote, "cs", atomOf("Report(", n, ")")),
			want: one(clause.Promote{Op: clause.OpPromote, Body: one(atomOf("Report(", n, ")")), Map: clause.Free{Name: "cs"}, Key: clause.Free{Name: "k"}, Source: "idle", Target: "idle", Locals: []string{"n"}}),
		},
		"a promote of no body, the identity": {
			term: term(clause.OpPromote, "cs"),
			want: one(clause.Promote{Op: clause.OpPromote, Map: clause.Free{Name: "cs"}, Key: clause.Free{Name: "k"}, Source: "idle", Target: "idle", Locals: []string{"n"}}),
		},
		"a remove, as it is": {
			term: clause.Promote{Op: clause.OpRemove, Map: clause.Free{Name: "cs"}, Key: clause.Free{Name: "k"}, Source: "idle"},
			want: one(clause.Promote{Op: clause.OpRemove, Map: clause.Free{Name: "cs"}, Key: clause.Free{Name: "k"}, Source: "idle"}),
		},
		"a term of no family's map": {
			term:    term(clause.OpPromote, "ks"),
			wantErr: "line 9: running --> running : REPORT?k!r: a promote of ks, which is no map of a family",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			e := edge
			e.Post = one(tt.term)

			// Execute
			got, _, err := coreio.ElaborateTerm(families, tt.term, e, csdf.Hints{})

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("ElaborateTerm() = %v, want one mentioning %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ElaborateTerm() (-want +got):\n%s", diff)
			}
		})
	}
}

// A controller's next-state functions, its start's among them, return its
// own variables; an omitted post stays the identity.
// A promoted edge's hints name the fields of the moving instance m.v,
// judged as the local edge's are and kept so (docs/NEXT_STATE_FUNCTIONS.md,
// Hints under promotion).
func TestElaborateTermJudgesTheHintsAsFieldsOfTheInstance(t *testing.T) {
	// Setup
	n := clause.Free{Name: "n"}
	families := []core.FamilyStates{{Map: "cs", Init: "none", States: []string{"none", "idle"}, Vars: map[string][]string{"idle": {"n"}}}}
	edge := core.Edge{Src: "running", Dst: "running", Event: core.Event{Channel: "TICK", Fields: []core.Field{{Name: "k"}}}, Drawn: []core.Position{{File: "test.puml", Line: 9}}}
	term := clause.Promote{Op: clause.OpPromote, Body: one(atomOf("Tick(", n, ")")), Map: clause.Free{Name: "cs"}, Key: clause.Free{Name: "k"}, Source: "idle", Target: "idle"}
	edge.Post = one(term)
	tests := map[string]struct {
		hints   csdf.Hints
		want    core.Hints
		wantErr string
	}{
		"a field of the instance": {
			hints: csdf.Hints{Unchanged: []csdf.Var{"cs.n"}, UnchangedLine: 8, Reads: []csdf.Read{{Key: "cs.n", Holes: []csdf.Var{"n"}}}, ReadsLine: 7},
			want:  core.Hints{Unchanged: []string{"cs.n"}, Reads: []core.HintRead{{Key: "cs.n", Holes: []string{"n"}}}},
		},
		"a local name": {
			hints:   csdf.Hints{Unchanged: []csdf.Var{"n"}, UnchangedLine: 8},
			wantErr: "line 9: running --> running : TICK?k: the CSDF-HINT-UNCHANGED line at line 8 names n, which is no field cs.v of the instance the edge moves",
		},
		"a field of another map": {
			hints:   csdf.Hints{Reads: []csdf.Read{{Key: "ks.n"}}, ReadsLine: 7},
			wantErr: "the CSDF-HINT-READS line at line 7 names ks.n, which is no field cs.v",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, got, err := coreio.ElaborateTerm(families, term, edge, tt.hints)

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("ElaborateTerm() = %v, want one mentioning %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ElaborateTerm() hints (-want +got):\n%s", diff)
			}
		})
	}
}

func TestElaborateControllerBindsTheKeysToTheVariablesOfItsTargetMode(t *testing.T) {
	// Setup
	c := clause.Free{Name: "c"}
	p := core.Promotion{Modes: []string{"running"}, Vars: map[string][]string{"running": {"c"}}, Init: "running", InitPost: one(atomOf("Zero()")),
		Edges: []core.Edge{
			{Src: "running", Dst: "running", Event: core.Event{Channel: "TICK"}, Post: one(atomOf("Tick(", c, ")")), Drawn: []core.Position{{File: "test.puml", Line: 5}}},
			{Src: "running", Dst: "running", Event: core.Event{Channel: "STAY"}, Drawn: []core.Position{{File: "test.puml", Line: 6}}},
		}}

	// Execute
	err := coreio.ElaborateController(&p, 4, coreio.Unhinted(p.Edges))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(one(atomOf("Zero()")), p.InitPost); diff != "" {
		t.Errorf("start (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(one(atomOf("Tick(", c, ")")), p.Edges[0].Post); diff != "" {
		t.Errorf("TICK (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(clause.And{}, p.Edges[1].Post); diff != "" {
		t.Errorf("STAY (-want +got):\n%s", diff)
	}
}

// An authored diagram recording no post mode is read in the one an option
// gives, and refused by a reader not accepting the one it records.
func TestLowerAuthoredResolvingReadsInThePostModeGivenOrRecorded(t *testing.T) {
	nextStateFunc, predicate := core.PostModeNextStateFunc, core.PostModePredicate
	recordingNone := strings.Replace(stock, "' CSDF-POST-MODE next-state-func\n", "", 1)
	tests := map[string]struct {
		source   string
		accept   core.PostModes
		given    *core.PostMode
		wantMode core.PostMode
		wantErr  string
	}{
		"recording none, next-state-func given":                     {source: recordingNone, accept: core.AllPostModes, given: &nextStateFunc, wantMode: core.PostModeNextStateFunc},
		"recording none, predicate given":                           {source: recordingNone, accept: core.AllPostModes, given: &predicate, wantMode: core.PostModePredicate},
		"recording next-state-func, read by a reader of predicates": {source: stock, accept: core.PredicatePostModes, wantErr: "is not supported yet: this tool reads every post as a predicate"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, err := csdf.Parse("test.puml", strings.NewReader(tt.source))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			d, err := coreio.LowerAuthoredResolving("test.puml", tree, coreio.NoLift, tt.accept, tt.given)

			// Assert
			gotMode, gotErr := core.PostMode(0), ""
			if err != nil {
				gotErr = err.Error()
			} else {
				gotMode = d.PostMode
			}
			if gotMode != tt.wantMode || !strings.Contains(gotErr, tt.wantErr) || (gotErr == "") != (tt.wantErr == "") {
				t.Errorf("LowerAuthoredResolving() = %v, error %q; want %v, error %q", gotMode, gotErr, tt.wantMode, tt.wantErr)
			}
		})
	}
}

// The hints of a local edge and of a controller's edge are kept through
// promotion, a local edge's renamed to map.var, written as the lines of
// the edge holding them, and read back (docs/NEXT_STATE_FUNCTIONS.md,
// Hints under promotion).
func TestWrittenExpansionKeepsTheHintsOfEachEdge(t *testing.T) {
	// Setup
	local := strings.Replace(reportingStock, "free --> free : ARRIVE", "' CSDF-HINT-READS n: $n\nfree --> free : ARRIVE", 1)
	local = strings.Replace(local, "free --> free : REPORT", "' CSDF-HINT-UNCHANGED n\nfree --> free : REPORT", 1)
	global := strings.Replace(goStocks, "running --> running : TICK", "' CSDF-HINT-READS c:\nrunning --> running : TICK", 1)
	d, _, err := coreio.ReadExpandedBytes("test.puml", strings.NewReader(global), coreio.SourcesIncluder(map[string]string{"S.puml": local}), coreio.NoLift)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	text, err := composition.Expansion{Read: d}.PUML(rendering.ComposingWith(markers.Glue{}))
	if err != nil {
		t.Fatal(err)
	}

	// Assert
	for _, want := range []string{"' CSDF-HINT-READS stocks.n: $n\n", "' CSDF-HINT-UNCHANGED stocks.n\n", "' CSDF-HINT-READS c:\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("Write = %s, want it to hold %q", text, want)
		}
	}
	tree, err := csdf.Parse("test.puml", strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	got, err := coreio.LowerAccepting("test.puml", tree, rendering.LiftWith(markers.Glue{}), core.AllPostModes)
	if err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	for _, e := range d.Edges {
		if diff := cmp.Diff(e.Hints, hintsOf(t, got, e.Event.Channel)); diff != "" {
			t.Errorf("%s hints (-want +got):\n%s", e.Event.Channel, diff)
		}
		if diff := cmp.Diff(e.Post, postOf(t, got, e.Event.Channel)); diff != "" {
			t.Errorf("%s (-want +got):\n%s", e.Event.Channel, diff)
		}
	}
}
