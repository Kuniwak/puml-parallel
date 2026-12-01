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

// inputsDiagram is a diagram of one edge of the event label, its fields
// fields, whose guard is guard, JSON conjuncts, from a state holding n.
func inputsDiagram(label, fields, types, guard string) []byte {
	return []byte(`{"version":3,"name":"D","states":["a"],"labels":{},"vars":{"a":[{"name":"n","type":"N"}]},"channels":{"start":[` + types + `]},"init":"a","init_post":[],"init_line":3,` +
		`"edges":[{"src":"a","dst":"a","channel":"start","fields":[` + fields + `],"label":"` + label + `","guard":[` + guard + `],"post":[],"line":7}],"ends":[],"assumes":[],"families":[]}`)
}

// inputsOf is the JSON of @inputs(fn | n | outs).
func inputsOf(fn string, outs ...string) string {
	args := `{"kind":"free","name":"n"}`
	for _, o := range outs {
		args += `,{"kind":"free","name":"` + o + `"}`
	}
	return `{"kind":"builtin","op":"inputs","function":"` + fn + `","inputs":1,"args":[` + args + `]}`
}

func TestLoadRefusesAnInputFunctionGivingWhatIsNoInputFromTheEnvironment(t *testing.T) {
	tests := map[string]struct {
		diagram []byte
		want    string
	}{
		"a field the edge sends": {inputsDiagram("start!job", `{"dir":"!","name":"job"}`, `"Job"`, inputsOf("Jobs", "job")),
			"a --> a : start!job (line 7): the input function Jobs gives the field job of the channel start, which another process sends; an input function gives only an input from the environment"},
		"no field of the event": {inputsDiagram("start?job", `{"dir":"?","name":"job"}`, `"Job"`, `{"kind":"builtin","op":"inputs","function":"Jobs","inputs":0,"args":[{"kind":"free","name":"n"}]}`),
			"a --> a : start?job (line 7): the input function Jobs gives n, which is no field of the event"},
		"a field the inputs of another read": {inputsDiagram("start?job?prio", `{"dir":"?","name":"job"},{"dir":"?","name":"prio"}`, `"Job","Prio"`,
			inputsOf("Jobs", "job")+`,{"kind":"builtin","op":"inputs","function":"More","inputs":1,"args":[{"kind":"free","name":"job"},{"kind":"free","name":"prio"}]}`),
			"a --> a : start?job?prio (line 7): the inputs of the input function More read job, which the input function Jobs gives; an input function is asked per value of the fields its inputs read"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Load(tc.diagram)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Load: got %v, want %q", err, tc.want)
			}
		})
	}
}
