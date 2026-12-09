package compile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEmitNamesTheModelByTheIdentityOfWhatItIsMadeOf(t *testing.T) {
	// Setup
	b := builder(t, t.TempDir())
	b.Glue = "csdfglue-go 1"
	other := b
	other.Glue = "csdfglue-go 2"
	defs := filepath.Join(t.TempDir(), "defs.go")
	write := func(text string) {
		if err := os.WriteFile(defs, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	in := EmitInputs{Diagram: inputs(t, exampleDiagram, "").Diagram, Defs: []string{defs}, Checks: NoChecks}
	identity := func(b Builder) string {
		t.Helper()
		files, err := b.Emit(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		return string(files[IdentityFile])
	}

	// Execute
	write("package defs\n")
	first, again, ofOtherGlue := identity(b), identity(b), identity(other)
	write("package defs\n\nfunc F() {}\n")
	ofOtherDefs := identity(b)

	// Verify
	if first == "" || first != again {
		t.Errorf("the identity of the same inputs = %q, then %q; want one, the same", first, again)
	}
	if ofOtherGlue == first || ofOtherDefs == first {
		t.Errorf("the identity of another glue, of other definitions = %q, %q; want each other than %q", ofOtherGlue, ofOtherDefs, first)
	}
}
