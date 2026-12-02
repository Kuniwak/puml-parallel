package gomarkers_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
	"github.com/google/go-cmp/cmp"
)

// diagramsWithBuiltins are the diagram JSONs of the walk's tests and of the
// examples that record no language: their builtins and ∃ are the tools'
// syntax.
func diagramsWithBuiltins(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, pattern := range []string{"../explore/testdata/*.json", "../../../examples/bmc/*.json", "../../../examples/bmc/*/*.json", "../compile/testdata/*/diagram.json"} {
		paths, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range paths {
			if diagramOf(t, read(t, p)).Language == nil {
				out = append(out, p)
			}
		}
	}
	if len(out) < 15 {
		t.Fatalf("found only %v", out)
	}
	return out
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func diagramOf(t *testing.T, data []byte) *core.Diagram {
	t.Helper()
	d, err := core.UnmarshalDiagram(data)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// conjunctKinds are the kinds of the conjuncts at the top of d's clauses.
func conjunctKinds(d *core.Diagram) map[string]bool {
	kinds := map[string]bool{}
	add := func(f clause.And) {
		for _, c := range f.Conjuncts {
			switch c.(type) {
			case clause.Atom:
				kinds["atom"] = true
			case clause.Builtin:
				kinds["builtin"] = true
			case clause.Exists:
				kinds["exists"] = true
			}
		}
	}
	add(d.InitPost)
	for _, e := range d.Edges {
		add(e.Guard)
		add(e.Post)
	}
	for _, e := range d.Ends {
		add(e.Guard)
	}
	return kinds
}

func TestEveryDiagramMarkedReadsBackAsTheSameDiagram(t *testing.T) {
	for _, path := range diagramsWithBuiltins(t) {
		t.Run(path, func(t *testing.T) {
			// Setup
			data := read(t, path)
			marked, err := gomarkers.Marked(data)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			lifted, err := gomarkers.Lifted(marked)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if kinds := conjunctKinds(diagramOfMarked(t, marked)); kinds["builtin"] || kinds["exists"] {
				t.Errorf("Marked left %v", kinds)
			}
			want, got := diagramOf(t, data), diagramOf(t, lifted)
			if got.Language == nil || *got.Language != (core.Language{Name: "go", Version: "1"}) {
				t.Errorf("the language recorded is %v", got.Language)
			}
			got.Language = want.Language
			if d := cmp.Diff(want, got); d != "" {
				t.Errorf("(-builtins +markers lifted):\n%s", d)
			}
		})
	}
}

// diagramOfMarked is the diagram of marked, a diagram Marked wrote: one
// binding a name by a marker reads that name as a variable nothing
// binds, which a diagram refuses, so its ∃ are read as given here only.
func diagramOfMarked(t *testing.T, marked []byte) *core.Diagram {
	t.Helper()
	d, err := core.UnmarshalDiagram(marked)
	if err != nil {
		if strings.Contains(string(marked), "csdfbuiltin.Exists") {
			return &core.Diagram{}
		}
		t.Fatal(err)
	}
	return d
}

func TestADiagramHoldingNoMarkerIsGivenBackAsItIs(t *testing.T) {
	// Setup
	data := read(t, "../explore/testdata/BOUND.json")

	// Execute
	got, err := gomarkers.Lifted(data)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(data) {
		t.Error("the diagram changed")
	}
}

// withAtom is the diagram printer_retry_go with the first conjunct of its
// first edge's post the atom of text, and the language language
// (none for "").
func withAtom(t *testing.T, text, language string) []byte {
	t.Helper()
	d := diagramOf(t, read(t, "../../../examples/bmc/printer_retry_go/printer_retry_go.json"))
	f, err := clause.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	d.Edges[0].Post.Conjuncts[0] = f.Conjuncts[0]
	if language != "" {
		name, version, _ := strings.Cut(language, " ")
		d.Language = &core.Language{Name: name, Version: version}
	}
	data, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestAMarkerIsReadAsTheBuiltinOfItsConstruct(t *testing.T) {
	// Setup
	data := withAtom(t, "csdfbuiltin.Eq($用紙', Int(4))", "go 1")

	// Execute
	lifted, err := gomarkers.Lifted(data)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want, err := clause.Parse("@eq(用紙', 4)")
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(want.Conjuncts[0], diagramOf(t, lifted).Edges[0].Post.Conjuncts[0]); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestADiagramTheGoGlueCannotReadIsRefused(t *testing.T) {
	tests := map[string]struct {
		text, language, said string
	}{
		"a marker but no language":           {"csdfbuiltin.Eq($用紙', $用紙)", "", "records no language"},
		"another language":                   {"Eq($用紙', Int(4))", "python 1", "records the language python 1"},
		"another version":                    {"Eq($用紙', Int(4))", "go 2", "records the language go 2"},
		"a construct no builtin reads yet":   {"csdfbuiltin.Remove($用紙', $用紙)", "go 1", "does not read the construct remove"},
		"a term of the glue's language":      {"csdfbuiltin.Eq($用紙', Add($用紙, Int(1)))", "go 1", "a term of the glue's language"},
		"a bound name that is a value after": {`csdfbuiltin.Exists("Nat", $用紙', Gt($用紙', Int(0)))`, "go 1", "which is no name"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			data := withAtom(t, tt.text, tt.language)

			// Execute
			_, err := gomarkers.Lifted(data)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.said) {
				t.Errorf("got %v, want an error saying %q", err, tt.said)
			}
		})
	}
}
