package explore

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
)

func load(t *testing.T, path string) *Model {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m, err := Load(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestLoadReadsTheEdgesOfEachStateWithTheTypesOfTheirFields(t *testing.T) {
	// Execute
	m := load(t, "testdata/printer_formal.json")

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

// inputsDiagram is a diagram of one edge from a, holding n, to a, of the
// fields fields of the types fieldTypes, under guard, at line 7.
func inputsDiagram(t *testing.T, fields []core.Field, fieldTypes []string, guard ...clause.Formula) []byte {
	return coretest.JSON(t, map[string][]string{"a": {"n"}}, []string{"a"}, fieldTypes, coretest.Edge{Src: "a", Dst: "a", Fields: fields, Guard: guard, Line: 7})
}

func TestLoadRefusesAnInputFunctionGivingWhatIsNoInputFromTheEnvironment(t *testing.T) {
	job, prio := coretest.Recv("job"), coretest.Recv("prio")
	tests := map[string]struct {
		diagram []byte
		want    string
	}{
		"a field the edge sends": {inputsDiagram(t, []core.Field{coretest.Send("job")}, []string{"Job"}, coretest.Inputs("Jobs", []string{"n"}, "job")),
			"a --> a : start!job (d.puml:L7): the input function Jobs gives the field job of the channel start, which another process sends; an input function gives only an input from the environment"},
		"no field of the event": {inputsDiagram(t, []core.Field{job}, []string{"Job"}, coretest.Inputs("Jobs", nil, "n")),
			"a --> a : start?job (d.puml:L7): the input function Jobs gives n, which is no field of the event"},
		"a field the inputs of another read": {inputsDiagram(t, []core.Field{job, prio}, []string{"Job", "Prio"},
			coretest.Inputs("Jobs", []string{"n"}, "job"), coretest.Inputs("More", []string{"job"}, "prio")),
			"a --> a : start?job?prio (d.puml:L7): the inputs of the input function More read job, which the input function Jobs gives; an input function is asked per value of the fields its inputs read"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Load(bytes.NewReader(tc.diagram))

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Load: got %v, want %q", err, tc.want)
			}
		})
	}
}
