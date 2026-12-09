package layoutsync

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
	"github.com/google/go-cmp/cmp"
)

const drawn = "@startuml\n[*] --> a\na --> b : x\n' CSDF-POST-MODE predicate\n@enduml\n"

// found is a row told by its rule, its lines, its file and its severity.
type found struct {
	Rule       string
	Start, End int
	File       string
	Severity   lintreport.Severity
}

func TestCheckTellsEachDifferenceByItsRuleAtItsLine(t *testing.T) {
	tests := map[string]struct {
		src  string
		want []found
	}{
		"a drawing of its source": {
			src:  drawn,
			want: nil,
		},
		"a state added to the source": {
			src:  "@startuml\n[*] --> a\na --> b : x\nstate c\n' CSDF-POST-MODE predicate\n@enduml\n",
			want: []found{{Rule: StateNotDrawn, Start: 4, End: 4, File: "d.puml", Severity: lintreport.SeverityError}},
		},
		"an edge added to the source": {
			src:  "@startuml\n[*] --> a\na --> b : x\nb --> a\n' CSDF-POST-MODE predicate\n@enduml\n",
			want: []found{{Rule: EdgeNotDrawn, Start: 4, End: 4, File: "d.puml", Severity: lintreport.SeverityError}},
		},
		"a state and its edge removed from the source": {
			src: "@startuml\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n",
			want: []found{
				{Rule: StateNotInSource, Start: 3, End: 3, File: "d.puml", Severity: lintreport.SeverityError},
				{Rule: EdgeNotInSource, Start: 3, End: 3, File: "d.puml", Severity: lintreport.SeverityError},
			},
		},
		"an edge relabelled in the source": {
			src:  "@startuml\n[*] --> a\na --> b : y\n' CSDF-POST-MODE predicate\n@enduml\n",
			want: []found{{Rule: EdgeLabelOutdated, Start: 3, End: 3, File: "d.puml", Severity: lintreport.SeverityError}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc, _, err := layout.LayoutSource("d.puml", strings.NewReader(drawn), state.NoIncluder, layout.Options{})
			if err != nil {
				t.Fatalf("Setup: layout.LayoutSource error = %v", err)
			}
			doc.Source.Text = tt.src

			// Execute
			rows, _, err := Check(doc)

			// Assert
			if err != nil {
				t.Fatalf("Check() error = %v", err)
			}
			var got []found
			for _, r := range rows {
				got = append(got, found{Rule: r.RuleID, Start: r.StartLine, End: r.EndLine, File: r.File, Severity: r.Severity})
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Check() rows (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCatalogListsEveryRuleCheckTellsOnce(t *testing.T) {
	// Setup
	want := []string{StateNotDrawn, StateNotInSource, EdgeNotDrawn, EdgeNotInSource, EdgeLabelOutdated}

	// Execute
	catalog := Catalog()

	// Assert
	var got []string
	for _, r := range catalog {
		if r.Description == "" {
			t.Errorf("the rule %s has no description", r.ID)
		}
		got = append(got, r.ID)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Catalog() IDs (-want +got):\n%s", diff)
	}
}

// labelled is a link of the file f at the line n, reading text.
func labelled(f string, n int, text string) layout.Group {
	return layout.Group{Class: svgclass.Link, File: f, Line: n, Shapes: []layout.Shape{{Kind: "text", Spans: []layout.TextSpan{{Text: text}}}}}
}

func TestRowsTellEachDifferenceOfAMismatchByItsRuleAtTheLineOfItsGroup(t *testing.T) {
	ab := layout.Ends{From: "a", To: "b"}
	row := func(f string, n int, rule, message string) lintreport.Row {
		return lintreport.Row{File: f, StartLine: n, EndLine: n, RuleID: rule, Severity: lintreport.SeverityError, Message: message}
	}
	tests := map[string]struct {
		m    layout.Mismatch
		want []lintreport.Row
	}{
		"a state missing": {
			m:    layout.Mismatch{Missing: []layout.Item{{Group: layout.Group{Class: svgclass.Entity, Name: "c", File: "f", Line: 3}}}},
			want: []lintreport.Row{row("f", 3, StateNotDrawn, "the source has the state c, which the drawing does not draw")},
		},
		"a link missing": {
			m:    layout.Mismatch{Missing: []layout.Item{{Group: labelled("f", 4, "x"), Ends: ab}}},
			want: []lintreport.Row{row("f", 4, EdgeNotDrawn, "the source has the edge a -> b, which the drawing does not draw")},
		},
		"a state extra": {
			m:    layout.Mismatch{Extra: []layout.Item{{Group: layout.Group{Class: svgclass.Entity, Name: "c", File: "g", Line: 5}}}},
			want: []lintreport.Row{row("g", 5, StateNotInSource, "the drawing draws the state c, which the source does not have")},
		},
		"a link extra": {
			m:    layout.Mismatch{Extra: []layout.Item{{Group: labelled("g", 6, "x"), Ends: ab}}},
			want: []lintreport.Row{row("g", 6, EdgeNotInSource, "the drawing draws the edge a -> b, which the source does not have")},
		},
		"a link relabelled, at the line of the source": {
			m:    layout.Mismatch{Matched: []layout.Match{{Drawn: labelled("f", 2, "x"), Source: labelled("f", 7, "y\nz"), Ends: ab}}},
			want: []lintreport.Row{row("f", 7, EdgeLabelOutdated, `the drawing labels the edge a -> b "x", and the source "y z"`)},
		},
		"a link matched with its label": {
			m:    layout.Mismatch{Matched: []layout.Match{{Drawn: labelled("f", 2, "x"), Source: labelled("f", 2, "x"), Ends: ab}}},
			want: nil,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := Rows(tt.m)

			// Assert
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Rows() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
