package compile

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers/markerstest"
	"github.com/google/go-cmp/cmp"
)

func TestAtomsOfListsEveryAtomOfADiagramWithItsLine(t *testing.T) {
	// Setup
	data, err := os.ReadFile("../bmc/explore/testdata/printer_retry_formal.json")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	atoms, err := AtomsOf(bytes.NewReader(markerstest.Unrecorded(t, data)))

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
		if a.File != "printer_retry_formal.puml" {
			t.Errorf("file %q, want printer_retry_formal.puml, where the diagram was drawn", a.File)
		}
		got = append(got, placed{inprocess.Key(a.Wire), a.Line})
	}
	want := []placed{
		{"$_0' == INITIAL", 21}, {"$_0' == 0", 21}, {"$_0' == 0", 21},
		{"$_0 < REFILLS", 24},
	}
	if d := cmp.Diff(want, got[:4]); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
	if last := got[len(got)-1]; last != (placed{"$_0 == 0", 33}) {
		t.Errorf("the atom of the tau edge into the end state: %v", last)
	}
}

func TestInputsOfListsEachInputFunctionOnceAtItsFirstEdge(t *testing.T) {
	// Execute
	got, err := InputsOf(bytes.NewReader(coretest.TwoArities(t, "n")))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]Input{{Function: "Jobs", Inputs: 1, File: "d.puml", Line: 7}}, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestInputsOfReadsADiagramBindingByAnExistsMarker(t *testing.T) {
	// Setup
	data, err := os.ReadFile("../bmc/explore/testdata/HIDDEN.json")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := InputsOf(bytes.NewReader(markerstest.Marked(t, data)))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]Input{{Function: "Jobs", Inputs: 1, File: "HIDDEN.puml", Line: 7}}, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestInputsOfRefusesAnInputFunctionGivenTwoNumbersOfInputs(t *testing.T) {
	// Execute
	_, err := InputsOf(bytes.NewReader(coretest.TwoArities(t, "n", "m")))

	// Assert
	want := "d.puml:8: the input function Jobs is given 2 inputs, and 1 at d.puml:7; a Go function takes one number of arguments"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("InputsOf: %v, want %q", err, want)
	}
}
