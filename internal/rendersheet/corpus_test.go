package rendersheet

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/google/go-cmp/cmp"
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

// TestDecoratedEntriesDecorateEachRepresentation decorates a diagram once,
// through the glue of its language, and one declaring representations
// once in each, as csdfswitch prints it, rather than refusing it.
func TestDecoratedEntriesDecorateEachRepresentation(t *testing.T) {
	tests := map[string]struct {
		path, lang   string
		wantVariants []string
	}{
		"a diagram recording python, once":             {path: "examples/csdfirbmc/vending_stock_formal.puml", lang: "en", wantVariants: []string{"decorated, en"}},
		"a diagram declaring representations, in each": {path: "examples/csdfswitch/vending_machine.puml", lang: "ja", wantVariants: []string{"decorated, ja, en", "decorated, ja, ja", "decorated, ja, go", "decorated, ja, lean"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			pythontest.Require(t)

			// Execute
			entries := decoratedEntries(filepath.Join("../..", tt.path), tt.path, tt.lang, t.TempDir())

			// Assert
			var variants []string
			for _, e := range entries {
				variants = append(variants, e.Variant)
				if e.Refused != nil {
					t.Errorf("%s: refused: %v", e.Name(), e.Refused)
				}
			}
			if d := cmp.Diff(tt.wantVariants, variants); d != "" {
				t.Errorf("variants (-want +got):\n%s", d)
			}
		})
	}
}
