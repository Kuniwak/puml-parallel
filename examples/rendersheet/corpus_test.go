package rendersheet

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/puml/layout"
	"github.com/Kuniwak/puml-parallel/v11/puml/state"
)

func collect(t *testing.T) []Entry {
	t.Helper()
	entries, err := Collect("../..", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) < 200 {
		t.Fatalf("want every diagram of the repository, got %d entries", len(entries))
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
