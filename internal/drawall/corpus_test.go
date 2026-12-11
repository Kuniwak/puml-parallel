package drawall

import (
	"bytes"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/leanglue/leangluetest"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/layoutcheck"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/google/go-cmp/cmp"
)

func collect(t *testing.T) []Entry {
	t.Helper()
	var stderr strings.Builder
	entries, err := Collect("../..", t.TempDir(), os.Getenv, &stderr)
	if err != nil {
		t.Fatalf("%v: %s", err, stderr.String())
	}
	return entries
}

// TestEveryDiagramIsDrawnWithoutAFault lays out every diagram, as written
// and decorated, both ways, and finds no fault layoutcheck.Check knows: no
// state, label or note over another, no line through a label or a state.
func TestEveryDiagramIsDrawnWithoutAFault(t *testing.T) {
	for _, e := range collect(t) {
		t.Run(e.Name(), func(t *testing.T) {
			if e.Refused != nil {
				t.Skip(e.Refused)
			}
			d, err := state.Parse(e.Path, bytes.NewReader(e.Source), e.Include)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			for _, dir := range []state.Direction{state.TopToBottom, state.LeftToRight} {
				doc := layout.Layout(d, layout.Options{Direction: dir})
				if problems := layoutcheck.Check(doc); len(problems) > 0 {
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
		lean         bool
		wantVariants []string
	}{
		"a diagram recording python, once":             {path: "examples/csdfirbmc/vending_stock_formal.puml", lang: "en", wantVariants: []string{"decorated, en"}},
		"a diagram declaring representations, in each": {path: "examples/csdfswitch/vending_machine.puml", lang: "ja", lean: true, wantVariants: []string{"decorated, ja, en", "decorated, ja, ja", "decorated, ja, go", "decorated, ja, lean"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			pythontest.Require(t)
			path := glueEnv["PATH"]
			if tt.lean {
				path += string(os.PathListSeparator) + leanGlueDir(t)
			}
			getenv := func(name string) string {
				if name == "PATH" {
					return path
				}
				return os.Getenv(name)
			}

			// Execute
			entries := decoratedEntries(filepath.Join("../..", tt.path), tt.path, tt.lang, t.TempDir(), getenv, io.Discard)

			// Assert
			var variants []string
			for _, e := range entries {
				variants = append(variants, e.Variant)
				if e.Refused != nil {
					t.Errorf("%s: refused: %v", e.Name(), e.Refused)
				}
			}
			if !slices.Equal(variants, tt.wantVariants) {
				t.Errorf("variants (-want +got):\n%s", cmp.Diff(tt.wantVariants, variants))
			}
		})
	}
}

// TestDecoratedEntriesRefuseADiagramWhoseRepresentationsCannotBeRead
// refuses a diagram whose CSDF-REPRESENTATIONS line cannot be read for
// that reason, not as a diagram declaring none.
func TestDecoratedEntriesRefuseADiagramWhoseRepresentationsCannotBeRead(t *testing.T) {
	// Setup
	path := filepath.Join(t.TempDir(), "d.puml")
	src := "@startuml\n' CSDF-REPRESENTATIONS ja ja\nstate \"S\" as s\n[*] --> s\n' CSDF-POST-MODE ja predicate\n' CSDF-POST-MODE ja predicate\n@enduml\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	_, want := csdf.ParseRepresentations(path, strings.NewReader(src))
	if want == nil {
		t.Fatal("csdf.ParseRepresentations read the representations; the test needs a line it refuses")
	}

	// Execute
	entries := decoratedEntries(path, "d.puml", "ja", t.TempDir(), os.Getenv, io.Discard)

	// Assert
	if len(entries) != 1 || entries[0].Variant != "decorated, ja" || entries[0].Refused == nil || entries[0].Refused.Error() != want.Error() {
		t.Errorf("entries = %+v, want one decorated, ja refused by %v", entries, want)
	}
}

// leanGlueDir is a directory holding the Lean glue (leangluetest.Glue) as
// csdfglue-lean, the default glue of a representation recording lean.
// Without the glue built t is skipped, or fails as leangluetest.Glue says.
func leanGlueDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Symlink(leangluetest.Glue(t), filepath.Join(dir, "csdfglue-lean")); err != nil {
		t.Fatal(err)
	}
	return dir
}
