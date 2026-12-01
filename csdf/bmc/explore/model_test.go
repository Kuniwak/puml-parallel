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

func TestLoadRefusesAnInputFunction(t *testing.T) {
	// Execute
	_, err := Load([]byte(`{"version":3,"name":"D","states":["a"],"labels":{},"vars":{"a":[{"name":"n","type":"N"}]},"channels":{"start":["Job"]},"init":"a","init_post":[],"init_line":3,"edges":[{"src":"a","dst":"a","channel":"start","fields":[{"dir":"?","name":"job"}],"label":"start?job","guard":[{"kind":"builtin","op":"inputs","function":"Jobs","inputs":1,"args":[{"kind":"free","name":"n"},{"kind":"free","name":"job"}]}],"post":[],"line":7}],"ends":[],"assumes":[],"families":[]}`))

	// Assert
	want := "a --> a : start?job (line 7): the input function Jobs is not supported by the Go walk yet"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("Load: got %v, want %q", err, want)
	}
}
