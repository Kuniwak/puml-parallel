package web

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svg"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// TestMapSVGReadsTheDrawingPumllayoutsvgWrites maps a drawing pumllayout and
// pumllayoutsvg make as it maps PlantUML's, so the animator highlights on it:
// every edge its link, every state its entity, and for a promoted diagram
// every local state and edge of each family.
func TestMapSVGReadsTheDrawingPumllayoutsvgWrites(t *testing.T) {
	for _, file := range []string{
		"../../../examples/csdfparallel/vending_machine.puml",
		"../../../docs/tutorial/ja/diagrams/7_composed.puml",
		"../../../examples/csdfpromote/OPENCLOSE.puml",
		"../../../examples/csdfpromote/RECEIPTS.puml",
		"../../../csdf/testdata/promote/MODES.puml",
	} {
		t.Run(filepath.Base(file), func(t *testing.T) {
			var source string
			var includes map[string]string
			var d *core.Diagram
			gluetest.WithLift(t, glueEnv, func(lift coreio.Lift) error {
				var err error
				source, includes, d, err = ReadDiagramLifted(file, lift)
				return err
			})
			drawn, err := state.Parse("", strings.NewReader(source), state.MapIncluder(includes))
			if err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(layout.Layout(drawn, layout.Options{}))
			if err != nil {
				t.Fatal(err)
			}
			entry, err := svg.WriteScript(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			var stderr strings.Builder
			drawing, err := svg.RenderBy([]string{"node"}, entry, &stderr)(raw)
			if err != nil {
				t.Fatalf("%v: %s", err, stderr.String())
			}
			h, err := MapSVG(file, bytes.NewReader(drawing), d)
			if err != nil {
				t.Fatal(err)
			}
			if h.Start == "" || h.States[d.Init] == "" {
				t.Errorf("no start: %+v", h)
			}
			for _, e := range d.Edges {
				line := core.LineIn(e.Drawn, file)
				if line == 0 {
					continue
				}
				if h.Links[line] == "" || h.States[e.Src] == "" || h.States[e.Dst] == "" {
					t.Errorf("the edge of line %d is not mapped: %+v", line, h)
				}
			}
			for _, f := range d.Families {
				fh, ok := h.Families[f.Map]
				if !ok || fh.Block == "" || fh.Start == "" {
					t.Errorf("the family %s is not mapped: %+v", f.Map, h.Families)
					continue
				}
				for _, s := range f.States {
					if fh.States[s] == "" {
						t.Errorf("the local state %s of %s is not mapped", s, f.Map)
					}
				}
			}
			for _, e := range d.Edges {
				for _, m := range e.Moves {
					if h.Families[m.Map].Edges[m.Edge] == "" {
						t.Errorf("the local edge %d of %s is not mapped", m.Edge, m.Map)
					}
				}
			}
		})
	}
}
