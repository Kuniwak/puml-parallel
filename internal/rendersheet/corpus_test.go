package rendersheet

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
)

func collect(t *testing.T) []Entry {
	t.Helper()
	entries, err := Collect("../..", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

// TestEveryDiagramIsDrawnWithoutAFault lays out every diagram, as written
// and decorated, both ways, and finds no fault layout.Check knows: no
// state, label or note over another, no line through a label or a state.
func TestEveryDiagramIsDrawnWithoutAFault(t *testing.T) {
	for _, e := range collect(t) {
		t.Run(e.Name(), func(t *testing.T) {
			if e.Refused != nil {
				t.Skip(e.Refused)
			}
			d, err := state.Parse(e.Path, e.Source, e.Include)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			for _, dir := range []state.Direction{state.TopToBottom, state.LeftToRight} {
				doc := layout.Layout(d, layout.Options{Direction: dir})
				if problems := layout.Check(doc); len(problems) > 0 {
					var lines []string
					for _, p := range problems {
						lines = append(lines, p.String())
					}
					t.Errorf("%s: %s", dir, strings.Join(lines, "; "))
				}
			}
		})
	}
}

// TestADiagramRecordingPythonIsDecoratedThroughItsGlue decorates a diagram
// recording the language python through the Python glue, as one recording
// go is decorated by the Go glue's table, rather than refusing it.
func TestADiagramRecordingPythonIsDecoratedThroughItsGlue(t *testing.T) {
	// Setup
	pythontest.Require(t)

	// Execute
	_, err := decorate("../../examples/csdfirbmc/vending_stock_formal.puml", "en", t.TempDir())

	// Assert
	if err != nil {
		t.Errorf("decorate() error = %v, want none", err)
	}
}
