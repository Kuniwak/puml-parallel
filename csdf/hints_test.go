package csdf

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/google/go-cmp/cmp"
)

func TestParseReadsAHintReadsLineAsWritten(t *testing.T) {
	// Execute
	tree, err := Parse("", strings.NewReader("@startuml\n' CSDF-HINT-READS a: $x, b: $y $z\n@enduml\n"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := []cst.Element{&cst.ReadsSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Directive: cst.Directive{BodyCol: 19}, Text: "a: $x, b: $y $z"}}
	if diff := cmp.Diff(want, tree.Body); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestALintDisableBindsToTheEdgeAfterARunHoldingHintLines(t *testing.T) {
	// Setup
	tree, err := Parse("", strings.NewReader("@startuml\nstate \"s\" as s\ns : n\n[*] --> s : Start()\n' CSDF-LINT-DISABLE some-rule meant\n' CSDF-HINT-UNCHANGED n\n' CSDF-HINT-READS n: $n\ns --> s : tick ; ; Tick($n)\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got := cst.LintDisables(tree)

	// Assert
	want := []cst.LintDisable{{Line: 5, Rule: "some-rule", Reason: "meant", EdgeLine: 8}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

// hinted is a diagram whose edge from busy to idle follows lines.
func hinted(lines string) string {
	return "@startuml\nstate \"idle\" as idle\nidle : total\nidle : last\nstate \"busy\" as busy\nbusy : total\nbusy : last\n[*] --> idle : Start()\n" +
		lines + "busy --> idle : finish ; ; Finish($total, $last)\nidle --> busy : go\n@enduml\n"
}

func TestPlainBindsTheHintLinesToTheEdgeRightAfterTheirRun(t *testing.T) {
	// Execute
	d, err := parseAccepting(hinted("' CSDF-HINT-UNCHANGED total, last\n' CSDF-LINT-DISABLE some-rule meant\n' CSDF-HINT-COPIES count ← total,prev<-last\n' CSDF-HINT-READS a: $x, b:$y\t$z, c:\n"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := Hints{
		Unchanged: []Var{"total", "last"}, UnchangedLine: 9,
		Copies: []Copy{{To: "count", From: "total"}, {To: "prev", From: "last"}}, CopiesLine: 11,
		Reads: []Read{{Key: "a", Holes: []Var{"x"}}, {Key: "b", Holes: []Var{"y", "z"}}, {Key: "c"}}, ReadsLine: 12,
	}
	if diff := cmp.Diff(want, d.Edges[0].Hints); diff != "" {
		t.Errorf("the hints of %s (-want +got):\n%s", d.Edges[0].Name(), diff)
	}
	if diff := cmp.Diff(Hints{}, d.Edges[1].Hints); diff != "" {
		t.Errorf("the hints of %s (-want +got):\n%s", d.Edges[1].Name(), diff)
	}
}

// A state variable of a hint may be a field of an instance, m.v, as
// promotion names it (docs/NEXT_STATE_FUNCTIONS.md, Hints under
// promotion); a hole stays a name.
func TestPlainReadsAHintedFieldOfAnInstance(t *testing.T) {
	// Execute
	d, err := parseAccepting(hinted("' CSDF-HINT-UNCHANGED stocks.n\n' CSDF-HINT-COPIES M.stocks.n ← stocks.m\n' CSDF-HINT-READS stocks.k: $x\n"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := Hints{
		Unchanged: []Var{"stocks.n"}, UnchangedLine: 9,
		Copies: []Copy{{To: "M.stocks.n", From: "stocks.m"}}, CopiesLine: 10,
		Reads: []Read{{Key: "stocks.k", Holes: []Var{"x"}}}, ReadsLine: 11,
	}
	if diff := cmp.Diff(want, d.Edges[0].Hints); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestPlainRefusesHintLinesItCannotBind(t *testing.T) {
	cases := map[string]struct{ source, want string }{
		"a run followed by a blank line": {
			source: hinted("' CSDF-HINT-UNCHANGED total\n\n"),
			want:   "the CSDF-HINT-UNCHANGED line at line 9 is in a run of directive lines followed by no edge, and a hint applies to the edge right after its run",
		},
		"a run followed by a comment": {
			source: hinted("' CSDF-HINT-UNCHANGED total\n' a comment\n"),
			want:   "the CSDF-HINT-UNCHANGED line at line 9 is in a run of directive lines followed by no edge",
		},
		"a run at the end": {
			source: "@startuml\nstate \"s\" as s\n[*] --> s\n' CSDF-HINT-READS a:\n@enduml\n",
			want:   "the CSDF-HINT-READS line at line 4 is in a run of directive lines followed by no edge",
		},
		"a run before an end edge": {
			source: "@startuml\nstate \"s\" as s\n[*] --> s\n' CSDF-HINT-READS a:\ns --> [*]\n@enduml\n",
			want:   "the CSDF-HINT-READS line at line 4 is bound to the end edge at line 5, which has no post",
		},
		"two lines of one kind": {
			source: hinted("' CSDF-HINT-UNCHANGED total\n' CSDF-HINT-UNCHANGED last\n"),
			want:   "the CSDF-HINT-UNCHANGED line at line 10 is the second of its edge, after line 9",
		},
		"a variable unchanged twice": {
			source: hinted("' CSDF-HINT-UNCHANGED total, total\n"),
			want:   "the CSDF-HINT-UNCHANGED line at line 9 names total twice",
		},
		"a copy target twice": {
			source: hinted("' CSDF-HINT-COPIES total ← last, total <- last\n"),
			want:   "the CSDF-HINT-COPIES line at line 9 names total twice as a copy target",
		},
		"a variable unchanged and a copy target": {
			source: hinted("' CSDF-HINT-COPIES total ← last\n' CSDF-HINT-UNCHANGED total\n"),
			want:   "the CSDF-HINT-UNCHANGED line at line 10 names total both unchanged and a copy target",
		},
		"a key twice": {
			source: hinted("' CSDF-HINT-READS total: $total, total:\n"),
			want:   "the CSDF-HINT-READS line at line 9 names the key total twice",
		},
		"a hole twice for one key": {
			source: hinted("' CSDF-HINT-READS total: $last $last\n"),
			want:   "the CSDF-HINT-READS line at line 9 names the hole $last twice for the key total",
		},
		"no variable": {
			source: hinted("' CSDF-HINT-UNCHANGED total,\n"),
			want:   "the CSDF-HINT-UNCHANGED line at line 9: \"\" is not an identifier",
		},
		"no copy": {
			source: hinted("' CSDF-HINT-COPIES total\n"),
			want:   "the CSDF-HINT-COPIES line at line 9: \"total\" is no copy x ← y",
		},
		"no key": {
			source: hinted("' CSDF-HINT-READS $total\n"),
			want:   "the CSDF-HINT-READS line at line 9: \"$total\" is no key k: $x …",
		},
		"a field of no instance": {
			source: hinted("' CSDF-HINT-UNCHANGED stocks.\n"),
			want:   "the CSDF-HINT-UNCHANGED line at line 9: \"\" is not an identifier",
		},
		"a hole that is a field": {
			source: hinted("' CSDF-HINT-READS total: $stocks.n\n"),
			want:   "the CSDF-HINT-READS line at line 9: \"stocks.n\" is not an identifier",
		},
		"a hole with no $": {
			source: hinted("' CSDF-HINT-READS total: last\n"),
			want:   "the CSDF-HINT-READS line at line 9: \"last\" is no hole $x",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := parseAccepting(c.source)

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want it to contain %q", err, c.want)
			}
		})
	}
}

func TestEdgeHintsReadsBackTheHintsWritten(t *testing.T) {
	// Setup
	want := Hints{
		Unchanged: []Var{"total"}, UnchangedLine: 9,
		Copies: []Copy{{To: "count", From: "total"}}, CopiesLine: 10,
		Reads: []Read{{Key: "a", Holes: []Var{"x", "y"}}, {Key: "c"}}, ReadsLine: 11,
	}

	// Execute
	d, err := parseAccepting(hinted(strings.Join(want.Written(), "\n") + "\n"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, d.Edges[0].Hints); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestParseHintVarReadsANameOrAFieldOfAnInstance(t *testing.T) {
	cases := map[string]struct{ given, want, wantErr string }{
		"a name":             {given: "n", want: "n"},
		"a field":            {given: "cs.n", want: "cs.n"},
		"a field of a field": {given: "M.cs.n", want: "M.cs.n"},
		"an empty field":     {given: "cs.", wantErr: `"" is not an identifier`},
		"an empty map":       {given: ".n", wantErr: `"" is not an identifier`},
		"no name":            {given: "a b", wantErr: `"a b" is not an identifier`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := ParseHintVar(c.given)

			// Assert
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Errorf("error = %v, want it to contain %q", err, c.wantErr)
				}
				return
			}
			if err != nil || string(got) != c.want {
				t.Errorf("ParseHintVar(%q) = %q, %v; want %q", c.given, got, err, c.want)
			}
		})
	}
}

func TestHintsRenamedRenamesEachStateVariableAndKeepsTheHoles(t *testing.T) {
	h := Hints{Unchanged: []Var{"n"}, UnchangedLine: 3, Copies: []Copy{{To: "n", From: "m"}}, CopiesLine: 4, Reads: []Read{{Key: "k", Holes: []Var{"n"}}}, ReadsLine: 5}
	up := func(v Var) (Var, error) { return "x" + v, nil }

	// Execute
	got, err := h.Renamed(up)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := Hints{Unchanged: []Var{"xn"}, UnchangedLine: 3, Copies: []Copy{{To: "xn", From: "xm"}}, CopiesLine: 4, Reads: []Read{{Key: "xk", Holes: []Var{"n"}}}, ReadsLine: 5}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestHintsRenamedFailsWithTheFirstRefusal(t *testing.T) {
	h := Hints{Unchanged: []Var{"n"}, UnchangedLine: 3, Reads: []Read{{Key: "k"}}, ReadsLine: 4}
	refuse := func(v Var) (Var, error) { return "", fmt.Errorf("no %s", v) }

	// Execute
	_, err := h.Renamed(refuse)

	// Assert
	want := "the CSDF-HINT-UNCHANGED line at line 3: no n"
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}
