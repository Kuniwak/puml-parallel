package layoutsync

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/google/go-cmp/cmp"
)

const drawn = "@startuml\n[*] --> a\na --> b : x\n@enduml\n"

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
			src:  "@startuml\n[*] --> a\na --> b : x\nstate c\n@enduml\n",
			want: []found{{Rule: StateNotDrawn, Start: 4, End: 4, File: "d.puml", Severity: lintreport.SeverityError}},
		},
		"an edge added to the source": {
			src:  "@startuml\n[*] --> a\na --> b : x\nb --> a\n@enduml\n",
			want: []found{{Rule: EdgeNotDrawn, Start: 4, End: 4, File: "d.puml", Severity: lintreport.SeverityError}},
		},
		"a state and its edge removed from the source": {
			src: "@startuml\n[*] --> a\n@enduml\n",
			want: []found{
				{Rule: StateNotInSource, Start: 3, End: 3, File: "d.puml", Severity: lintreport.SeverityError},
				{Rule: EdgeNotInSource, Start: 3, End: 3, File: "d.puml", Severity: lintreport.SeverityError},
			},
		},
		"an edge relabelled in the source": {
			src:  "@startuml\n[*] --> a\na --> b : y\n@enduml\n",
			want: []found{{Rule: EdgeLabelOutdated, Start: 3, End: 3, File: "d.puml", Severity: lintreport.SeverityError}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc, _, err := layout.LayoutSource("d.puml", drawn, state.NoIncluder, layout.Options{})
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
