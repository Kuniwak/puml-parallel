package explore

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v11/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

// candidateTexts are cs as csdfbmc next prints their params and values.
func candidateTexts(cs []Candidate) []string {
	var out []string
	for _, c := range cs {
		var b strings.Builder
		for _, p := range c.Params {
			b.WriteString(p.Name + "=")
			value.WriteJSON(&b, p.Value)
			b.WriteString(" ")
		}
		b.WriteString("[")
		for i, v := range c.Values {
			if i > 0 {
				b.WriteString(", ")
			}
			value.WriteJSON(&b, v)
		}
		b.WriteString("]")
		out = append(out, b.String())
	}
	return out
}

func TestInitialIsTheValuesOfTheStartStateTheStartPostAdmits(t *testing.T) {
	// Setup
	m := load(t, "../../../examples/bmc/printer_formal.json")
	checks, side := printerSide()

	// Execute
	got, err := Initial(m, checks, side, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]string{"[3]"}, candidateTexts(got)); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestNextIsTheValuesAfterTheEdgePerValueOfTheFields(t *testing.T) {
	tests := map[string]struct {
		edge int
		want []string
	}{
		"the first edge out, 印刷":  {edge: 0, want: []string{"枚数=1 [3, 1]", "枚数=2 [3, 2]", "枚数=3 [3, 3]"}},
		"the second edge out, 補充": {edge: 1, want: []string{"補充数=1 [4]", "補充数=2 [5]"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := load(t, "../../../examples/bmc/printer_formal.json")
			checks, side := printerSide()

			// Execute
			got, err := Next(m, checks, side, nil, "idle", []json.RawMessage{json.RawMessage(`3`)}, tc.edge)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tc.want, candidateTexts(got)); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestNextRefusesAQueryOfNoEdgeOrOfOtherValues(t *testing.T) {
	tests := map[string]struct {
		state  string
		values []json.RawMessage
		edge   int
		want   string
	}{
		"an edge past the last":               {state: "idle", values: []json.RawMessage{json.RawMessage(`3`)}, edge: 2, want: "no edge 2"},
		"a negative edge":                     {state: "idle", values: []json.RawMessage{json.RawMessage(`3`)}, edge: -1, want: "no edge -1"},
		"too many values":                     {state: "idle", values: []json.RawMessage{json.RawMessage(`3`), json.RawMessage(`1`)}, edge: 0, want: "got 2 value(s)"},
		"too many values, past the last edge": {state: "idle", values: []json.RawMessage{json.RawMessage(`3`), json.RawMessage(`1`)}, edge: 2, want: "no edge 2"},
		"a state not there":                   {state: "nowhere", edge: 0, want: "nowhere"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := load(t, "../../../examples/bmc/printer_formal.json")
			checks, side := printerSide()

			// Execute
			_, err := Next(m, checks, side, nil, tc.state, tc.values, tc.edge)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want an error saying %q", err, tc.want)
			}
		})
	}
}

func TestDecodeValuesReadsAValueAsTheMemberOfItsTypeWithTheSameEncoding(t *testing.T) {
	tests := map[string]struct {
		types map[string]glue.Type
		want  *value.Value
	}{
		"a type TYPES lists, of sets": {
			types: map[string]glue.Type{"Nat": {Domain: glue.Domain{Values: &[]*value.Value{value.Set(value.Int(1), value.Int(2))}}}},
			want:  value.Set(value.Int(1), value.Int(2)),
		},
		"a type TYPES does not give": {want: value.Tuple(value.Int(1), value.Int(2))},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := load(t, "../../../examples/bmc/printer_formal.json")

			// Execute
			got, err := DecodeValues(m, glue.Checks{Types: tc.types}, "idle", []json.RawMessage{json.RawMessage(`[1, 2]`)})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || !value.Equal(got[0], tc.want) {
				t.Errorf("got %v, want [%v]", got, tc.want)
			}
		})
	}
}

func TestDecodeValuesRefusesOtherValuesThanTheStateHas(t *testing.T) {
	// Setup
	m := load(t, "../../../examples/bmc/printer_formal.json")

	// Execute
	_, err := DecodeValues(m, glue.Checks{}, "printing", []json.RawMessage{json.RawMessage(`1`)})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "got 1 value(s)") {
		t.Errorf("got %v", err)
	}
}

func TestModelGivesTheVariablesAndTheDestinationsOfTheOutgoingEdgesOfAState(t *testing.T) {
	// Setup
	m := load(t, "../../../examples/bmc/printer_formal.json")

	// Execute
	vars, dsts := m.Vars("printing"), m.OutDsts("idle")

	// Assert
	if d := cmp.Diff([]string{"用紙", "印刷枚数"}, vars); d != "" {
		t.Errorf("vars (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{"printing", "idle"}, dsts); d != "" {
		t.Errorf("destinations (-want +got):\n%s", d)
	}
}
