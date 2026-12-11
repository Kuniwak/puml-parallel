package web

import (
	"bytes"
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/google/go-cmp/cmp"
)

// testdata/plantuml/ATTEMPTS.svg is what PlantUML 1.2026.10 renders
// examples/csdfpromote/ATTEMPTS.puml as, in its directory for its !include:
// plantuml -pipe -tsvg < ATTEMPTS.puml. Its local diagram has two parallel
// edges from attNone to attSent, SUBMIT before RESUBMIT; PlantUML writes
// their links in that order.
func TestMapSVGTellsParallelLocalEdgesApartAsPlantUMLDrawsThem(t *testing.T) {
	// Setup
	source, err := os.ReadFile("../../../examples/csdfpromote/ATTEMPTS.puml")
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := animation.ReadDiagram("test.puml", bytes.NewReader(source), coreio.FileIncluder("../../../examples/csdfpromote"), coreio.NoLift)
	if err != nil {
		t.Fatal(err)
	}
	svg, err := os.ReadFile("testdata/plantuml/ATTEMPTS.svg")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := MapSVG("test.puml", bytes.NewReader(svg), d)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := FamilyHighlights{
		States: map[string]string{"attNone": "ent0003", "attSent": "ent0004", "attStuck": "ent0005", "attDone": "ent0006"},
		Edges:  map[int]string{0: "lnk11", 1: "lnk12", 2: "lnk13", 3: "lnk14", 4: "lnk15"},
		Start:  "lnk10",
		Block:  "ent0002",
	}
	if diff := cmp.Diff(want, got.Families["attempts"]); diff != "" {
		t.Errorf("MapSVG mismatch (-want +got):\n%s", diff)
	}
}

// The PlantUML drawings the tests of the web pages still open, as long as
// the pages read PlantUML's SVG: what PlantUML 1.2026.9 renders each
// diagram as (plantuml -pipe -tsvg < DIAGRAM.puml). This test fails once a
// diagram and its drawing drift apart.
func TestMapSVGMapsEveryEdgeOfThePlantUMLDrawings(t *testing.T) {
	for _, c := range []struct{ diagram, svg string }{
		{"testdata/choice.puml", "testdata/plantuml/choice.svg"},
		{"../../../examples/csdfparallel/vending_machine.puml", "testdata/plantuml/vending_machine.svg"},
	} {
		t.Run(c.svg, func(t *testing.T) {
			// Setup
			var d *core.Diagram
			gluetest.WithLift(t, glueEnv, func(lift coreio.Lift) error {
				var err error
				_, _, d, err = ReadDiagramLifted(c.diagram, lift)
				return err
			})
			svg, err := os.ReadFile(c.svg)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := MapSVG(c.diagram, bytes.NewReader(svg), d)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got.Start == "" {
				t.Errorf("no start: %+v", got)
			}
			for _, e := range d.Edges {
				if line := core.LineIn(e.Drawn, c.diagram); got.Links[line] == "" {
					t.Errorf("the edge %s --> %s of line %d is not mapped: %+v", e.Src, e.Dst, line, got)
				}
			}
			for _, s := range d.States {
				if got.States[s] == "" {
					t.Errorf("the state %s is not mapped: %+v", s, got)
				}
			}
		})
	}
}
