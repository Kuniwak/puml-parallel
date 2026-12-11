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

// TestLowerElaboratesANextStateFunctionToAnApply reads the post of each
// edge as an apply: the atom as written, each key of a returned record
// bound to a variable of the target in the order it declares them, and no
// key for a sent field, whose value the post does not give; an omitted post
// stays omitted,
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
			clause.Output{Var: free("n", true), Key: "n"}, clause.Output{Var: free("job", true), Key: "job"}),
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
	err = coreio.Elaborate(d, coreio.Unhinted(d.Edges))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := clause.And{Conjuncts: []clause.Formula{clause.Apply{Post: clause.Atom{Parts: []clause.Part{clause.Text("Start()")}}, Out: []clause.Output{{Var: free("n", true), Key: "n"}}}}}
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

func TestLowerMovesTheHintsOfAnEdgeIntoItsApply(t *testing.T) {
	cases := map[string]struct {
		source string
		post   func(d *core.Diagram) clause.And
		want   clause.Apply
	}{
		"an edge": {
			source: hintedSource("' CSDF-HINT-UNCHANGED total\n' CSDF-HINT-COPIES last <- count\n' CSDF-HINT-READS last: $count, total:\n"),
			post:   func(d *core.Diagram) clause.And { return d.Edges[0].Post },
			want: clause.Apply{
				Unchanged: []clause.Term{free("total", false)},
				Copies:    []clause.Copy{{To: free("last", false), From: free("count", false)}},
				Reads:     []clause.Read{{Key: "last", Holes: []clause.Term{free("count", false)}}, {Key: "total"}},
			},
		},
		"the start edge": {
			source: strings.Replace(hintedSource(""), "[*] --> idle : Start()\n", "' CSDF-HINT-READS total:\n[*] --> idle : Start()\n", 1),
			post:   func(d *core.Diagram) clause.And { return d.InitPost },
			want:   clause.Apply{Reads: []clause.Read{{Key: "total"}}},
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
			a := c.post(d).Conjuncts[0].(clause.Apply)
			got := clause.Apply{Unchanged: a.Unchanged, Copies: a.Copies, Reads: a.Reads}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("the hints (-want +got):\n%s", diff)
			}
		})
	}
}

func TestWithHints(t *testing.T) {
	// Setup
	post := clause.Atom{Parts: []clause.Part{clause.Text("F("), clause.Hole{Term: free("x", false)}, clause.Hole{Term: free("y", false)}, clause.Hole{Term: free("z", false)}, clause.Text(")")}}
	a := clause.Apply{Post: post, Out: []clause.Output{{Var: free("x", true), Key: "x"}}}
	at := coreio.Ends{Edge: "s --> s : c", Src: []string{"x", "y"}, Dst: []string{"x", "z"}}
	cases := map[string]struct {
		hints   csdf.Hints
		want    clause.Apply
		wantErr string
	}{
		"none": {want: a},
		"each kind": {
			hints: csdf.Hints{Unchanged: []csdf.Var{"x"}, UnchangedLine: 1, Reads: []csdf.Read{{Key: "x", Holes: []csdf.Var{"x"}}}, ReadsLine: 2},
			want:  clause.Apply{Post: post, Out: a.Out, Unchanged: []clause.Term{free("x", false)}, Reads: []clause.Read{{Key: "x", Holes: []clause.Term{free("x", false)}}}},
		},
		"a copy source of the source alone": {
			hints: csdf.Hints{Copies: []csdf.Copy{{To: "x", From: "y"}}, CopiesLine: 3},
			want:  clause.Apply{Post: post, Out: a.Out, Copies: []clause.Copy{{To: free("x", false), From: free("y", false)}}},
		},
		"a copy source of the target alone": {
			hints:   csdf.Hints{Copies: []csdf.Copy{{To: "x", From: "z"}}, CopiesLine: 3},
			wantErr: "the CSDF-HINT-COPIES line at line 3 names z, which is not a state variable of the source of the edge",
		},
		"a copy target of the source alone": {
			hints:   csdf.Hints{Copies: []csdf.Copy{{To: "y", From: "x"}}, CopiesLine: 3},
			wantErr: "the CSDF-HINT-COPIES line at line 3 names y, which is not a state variable of both the source and the target of the edge",
		},
		"a key not bound": {
			hints:   csdf.Hints{Reads: []csdf.Read{{Key: "y"}}, ReadsLine: 4},
			wantErr: "the CSDF-HINT-READS line at line 4 names y, which is not a state variable of the target of the edge",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := coreio.WithHints(a, at, c.hints)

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
