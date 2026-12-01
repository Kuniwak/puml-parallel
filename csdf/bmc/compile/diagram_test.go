package compile

import (
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/inprocess"
	"github.com/google/go-cmp/cmp"
)

func TestAtomsOfListsEveryAtomOfADiagramWithItsLine(t *testing.T) {
	// Setup
	data, err := os.ReadFile("../explore/testdata/printer_retry_formal.json")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	atoms, err := AtomsOf(data, "p.puml")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	type placed struct {
		Key  string
		Line int
	}
	var got []placed
	for _, a := range atoms {
		if a.File != "p.puml" {
			t.Errorf("file %q, want p.puml", a.File)
		}
		got = append(got, placed{inprocess.Key(a.Wire), a.Line})
	}
	want := []placed{
		{"$_0' == INITIAL", 20}, {"$_0' == 0", 20}, {"$_0' == 0", 20},
		{"$_0 < REFILLS", 22},
	}
	if d := cmp.Diff(want, got[:4]); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
	if last := got[len(got)-1]; last != (placed{"$_0 == 0", 0}) {
		t.Errorf("the atom of the end edge: %v", last)
	}
}
