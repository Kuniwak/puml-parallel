package compile

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/inprocess"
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

// twoInputs is a diagram whose edges from a, holding n, and from b,
// holding n and m, both give job by Jobs, of the inputs second gives on
// the second.
func twoInputs(second string) []byte {
	edge := func(src, dst, ins string, line int) string {
		return `{"src":"` + src + `","dst":"` + dst + `","channel":"start","fields":[{"dir":"?","name":"job"}],"label":"start?job","guard":[` +
			`{"kind":"builtin","op":"inputs","function":"Jobs","inputs":` + strconv.Itoa(strings.Count(ins, "free")) + `,"args":[` + ins + `{"kind":"free","name":"job"}]}],"post":[],"line":` + strconv.Itoa(line) + `}`
	}
	return []byte(`{"version":3,"name":"D","states":["a","b"],"labels":{},"vars":{"a":[{"name":"n","type":"N"}],"b":[{"name":"n","type":"N"},{"name":"m","type":"N"}]},` +
		`"channels":{"start":["Job"]},"init":"a","init_post":[],"init_line":3,"edges":[` +
		edge("a", "b", `{"kind":"free","name":"n"},`, 7) + "," + edge("b", "a", second, 8) + `],"ends":[],"assumes":[],"families":[]}`)
}

func TestInputsOfListsEachInputFunctionOnceAtItsFirstEdge(t *testing.T) {
	// Execute
	got, err := InputsOf(twoInputs(`{"kind":"free","name":"n"},`), "d.puml")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]Input{{Function: "Jobs", Inputs: 1, File: "d.puml", Line: 7}}, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestInputsOfRefusesAnInputFunctionGivenTwoNumbersOfInputs(t *testing.T) {
	// Execute
	_, err := InputsOf(twoInputs(`{"kind":"free","name":"n"},{"kind":"free","name":"m"},`), "d.puml")

	// Assert
	want := "d.puml:8: the input function Jobs is given 2 inputs, and 1 at d.puml:7; a Go function takes one number of arguments"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("InputsOf: %v, want %q", err, want)
	}
}
