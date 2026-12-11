package coreio_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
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

// TestLowerReadsANextStateFunctionAsItsAtom reads the post of each edge
// as the atom written, called as a transition function, with nothing
// added (docs/NEXT_STATE_FUNCTIONS.md, No internal form); an omitted post
// stays omitted,
// the identity (core.Diagram.Identity).
func TestLowerReadsANextStateFunctionAsItsAtom(t *testing.T) {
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
	post := func(a clause.Atom) clause.And { return clause.And{Conjuncts: []clause.Formula{a}} }

	// Execute
	d, err := readNextStateFuncs(source)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(post(atom(clause.Text("Start()"))), d.InitPost); diff != "" {
		t.Errorf("the start post (-want +got):\n%s", diff)
	}
	want := []clause.And{
		post(atom(clause.Text("Begin("), hole("n"), clause.Text(", "), hole("j"), clause.Text(")"))),
		post(atom(clause.Text("Report("), hole("n"), clause.Text(")"))),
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

// TestElaborateKeepsEachPostOfADiagramAsItsAtom elaborates a diagram
// lowered as it is written, its posts atoms, as Lower does in
// next-state-func mode: each post stays its atom.
func TestElaborateKeepsEachPostOfADiagramAsItsAtom(t *testing.T) {
	// Setup
	d, err := coreio.Read("test.puml", strings.NewReader("@startuml\nstate \"idle\" as idle\nidle : n ; N\n[*] --> idle : Start()\n' CSDF-POST-MODE predicate\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	err = coreio.Elaborate(d, coreio.Unhinted(d.Edges))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Text("Start()")}}}}
	if diff := cmp.Diff(want, d.InitPost); diff != "" {
		t.Errorf("the start post (-want +got):\n%s", diff)
	}
}

// hintedSource is a diagram whose edge from busy to idle follows lines.
func hintedSource(lines string) string {
	return "@startuml\nstate \"idle\" as idle\nidle : total ; N\nidle : last ; N\nidle : count ; N\nstate \"busy\" as busy\nbusy : total ; N\nbusy : last ; N\nbusy : count ; N\n[*] --> idle : Start()\n" +
		lines + "busy --> idle : finish!r ; ; Finish($total, $last, $count)\nidle --> busy : go\nnote as channels\n  channel finish : N\n  channel go\nend note\n@enduml\n"
}

func TestLowerRefusesHintsTheEdgeBreaks(t *testing.T) {
	cases := map[string]struct{ source, want string }{
		"a copy source of no state variable": {
			source: hintedSource("' CSDF-HINT-UNCHANGED total\n' CSDF-HINT-COPIES last ← ghost\n"),
			want:   "the CSDF-HINT-COPIES line at line 12 names ghost, which is not a state variable of the source of the edge",
		},
		"a hole the post does not read": {
			source: strings.Replace(hintedSource("' CSDF-HINT-UNCHANGED total\n"), "Finish($total, $last, $count)", "Finish($last, $count)", 1),
			want:   "line 12: busy --> idle : finish!r: the CSDF-HINT-UNCHANGED line at line 11 names total, which the post does not read as $total",
		},
		"a copy source the post does not read": {
			source: strings.Replace(hintedSource("' CSDF-HINT-COPIES last ← total\n"), "Finish($total, $last, $count)", "Finish($last, $count)", 1),
			want:   "the CSDF-HINT-COPIES line at line 11 names total, which the post does not read as $total",
		},
		"a key naming no state variable": {
			source: hintedSource("' CSDF-HINT-READS ghost: $total\n"),
			want:   "the CSDF-HINT-READS line at line 11 names ghost, which is not a state variable of the target of the edge",
		},
		"a hole of no post": {
			source: hintedSource("' CSDF-HINT-READS total: $ghost\n"),
			want:   "the CSDF-HINT-READS line at line 11 names $ghost, which is no hole of the post",
		},
		"a hint on an edge with no post": {
			source: strings.Replace(hintedSource(""), "idle --> busy : go\n", "' CSDF-HINT-READS total:\nidle --> busy : go\n", 1),
			want:   "line 13: idle --> busy : go: the hint at line 12 is on an edge with no post, which is the identity already",
		},
		"a hint on the start edge": {
			source: strings.Replace(hintedSource(""), "[*] --> idle : Start()\n", "' CSDF-HINT-UNCHANGED total\n[*] --> idle : Start()\n", 1),
			want:   "the start edge to idle: the CSDF-HINT-UNCHANGED line at line 10 names total, which is not a state variable of both the source and the target of the edge",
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

func TestLowerBindsTheHintsOfAnEdgeToIt(t *testing.T) {
	cases := map[string]struct {
		source string
		hints  func(d *core.Diagram) core.Hints
		want   core.Hints
	}{
		"an edge": {
			source: hintedSource("' CSDF-HINT-UNCHANGED total\n' CSDF-HINT-COPIES last <- count\n' CSDF-HINT-READS last: $count, total:\n"),
			hints:  func(d *core.Diagram) core.Hints { return d.Edges[0].Hints },
			want: core.Hints{
				Unchanged: []string{"total"},
				Copies:    []core.HintCopy{{To: "last", From: "count"}},
				Reads:     []core.HintRead{{Key: "last", Holes: []string{"count"}}, {Key: "total"}},
			},
		},
		"the start edge": {
			source: strings.Replace(hintedSource(""), "[*] --> idle : Start()\n", "' CSDF-HINT-READS total:\n[*] --> idle : Start()\n", 1),
			hints:  func(d *core.Diagram) core.Hints { return d.InitHints },
			want:   core.Hints{Reads: []core.HintRead{{Key: "total"}}},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			d, err := readNextStateFuncs(c.source)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, c.hints(d)); diff != "" {
				t.Errorf("the hints (-want +got):\n%s", diff)
			}
		})
	}
}

func TestWithHints(t *testing.T) {
	// Setup
	post := clause.Atom{Parts: []clause.Part{clause.Text("F("), clause.Hole{Term: free("x", false)}, clause.Hole{Term: free("y", false)}, clause.Hole{Term: free("z", false)}, clause.Text(")")}}
	at := coreio.Ends{Edge: "s --> s : c", Src: []string{"x", "y"}, Dst: []string{"x", "z"}}
	cases := map[string]struct {
		hints   csdf.Hints
		want    core.Hints
		wantErr string
	}{
		"none": {},
		"each kind": {
			hints: csdf.Hints{Unchanged: []csdf.Var{"x"}, UnchangedLine: 1, Reads: []csdf.Read{{Key: "x", Holes: []csdf.Var{"x"}}}, ReadsLine: 2},
			want:  core.Hints{Unchanged: []string{"x"}, Reads: []core.HintRead{{Key: "x", Holes: []string{"x"}}}},
		},
		"a copy source of the source alone": {
			hints: csdf.Hints{Copies: []csdf.Copy{{To: "x", From: "y"}}, CopiesLine: 3},
			want:  core.Hints{Copies: []core.HintCopy{{To: "x", From: "y"}}},
		},
		"a copy source of the target alone": {
			hints:   csdf.Hints{Copies: []csdf.Copy{{To: "x", From: "z"}}, CopiesLine: 3},
			wantErr: "the CSDF-HINT-COPIES line at line 3 names z, which is not a state variable of the source of the edge",
		},
		"a copy target of the source alone": {
			hints:   csdf.Hints{Copies: []csdf.Copy{{To: "y", From: "x"}}, CopiesLine: 3},
			wantErr: "the CSDF-HINT-COPIES line at line 3 names y, which is not a state variable of both the source and the target of the edge",
		},
		"a key naming no state variable of the target": {
			hints:   csdf.Hints{Reads: []csdf.Read{{Key: "y"}}, ReadsLine: 4},
			wantErr: "the CSDF-HINT-READS line at line 4 names y, which is not a state variable of the target of the edge",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := coreio.WithHints(post, at, c.hints)

			// Assert
			if c.wantErr != "" {
				if err == nil || err.Error() != c.wantErr {
					t.Errorf("error = %v, want %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

func TestLowerRefusesHintLinesInPredicatePosts(t *testing.T) {
	cases := map[string]struct{ source, want string }{
		"a plain diagram": {
			source: strings.Replace(hintedSource("' CSDF-HINT-UNCHANGED total\n"), "@enduml", "' CSDF-POST-MODE predicate\n@enduml", 1),
			want:   "the CSDF-HINT-UNCHANGED line at line 11 is a hint of a next-state function, and the diagram's posts are predicates",
		},
		"a global diagram": {
			source: "@startuml\nstate \"r\" as r {\n  state \"m : (k : K) ⇸ S\" as rm <<promote>> {\n    !include S.puml\n  }\n}\nr : c ; N\n[*] --> r\n' CSDF-HINT-READS c:\nr --> r : tick ; ; $c' = $c\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "the CSDF-HINT-READS line at line 9 is a hint of a next-state function, and the diagram's posts are predicates",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, _, err := coreio.ReadExpandedBytes("test.puml", strings.NewReader(c.source), coreio.SourcesIncluder(map[string]string{"S.puml": "@startuml\nstate \"s\" as s\n[*] --> s\n' CSDF-POST-MODE predicate\n@enduml\n"}), coreio.NoLift)

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want it to contain %q", err, c.want)
			}
		})
	}
}
