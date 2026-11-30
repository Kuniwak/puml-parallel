package explore

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func load(t *testing.T, path string) *Model {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestLoadReadsTheEdgesOfEachStateWithTheTypesOfTheirFields(t *testing.T) {
	// Execute
	m := load(t, "../../../examples/bmc/printer_formal.json")

	// Assert
	if m.init != "idle" || !slices.Equal(m.vars["printing"], []string{"用紙", "印刷枚数"}) {
		t.Errorf("want the start idle and printing holding 用紙, 印刷枚数, got %q and %v", m.init, m.vars["printing"])
	}
	var got []string
	for _, i := range m.out["idle"] {
		e := m.edges[i]
		got = append(got, e.channel+":"+e.dst+":"+strings.Join(e.fieldTypes, ","))
	}
	if want := []string{"印刷:printing:JobSize", "補充:idle:RefillSize"}; !slices.Equal(want, got) {
		t.Errorf("want %v, got %v", want, got)
	}
	if len(m.atoms) != 7 || m.atoms[0].function != "$_0 == INITIAL" {
		t.Errorf("want 7 atoms, the first $_0 == INITIAL, got %d, %+v", len(m.atoms), m.atoms[0])
	}
}

func TestLoadRefusesADiagramOfFamilies(t *testing.T) {
	// Setup
	data, err := os.ReadFile("../../../examples/bmc/attempts/attempts.json")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = Load(data)

	// Assert
	if err == nil {
		t.Error("want an error")
	}
}
