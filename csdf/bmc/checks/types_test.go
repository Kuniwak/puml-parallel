package checks

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/value"
)

func TestTypeValuesIsTheTupleOfTheValuesOfATypeAsTheWalkEnumeratesThem(t *testing.T) {
	m := aModule()
	cases := map[string]struct {
		name string
		want *value.Value
	}{
		"listed":   {"ID", value.Tuple(value.String("a"), value.String("b"))},
		"a sample": {"N", value.Tuple(value.Int(0), value.Int(1))},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := m.TypeValues(c.name)

			// Assert
			if err != nil || !value.Equal(got, c.want) {
				t.Errorf("TypeValues(%s) = %v, %v, want %v", c.name, got, err, c.want)
			}
		})
	}
}

func TestTypeValuesIsAnErrorOfAPythonKindOfATypeItCannotList(t *testing.T) {
	m := aModule()
	cases := map[string]struct {
		name string
		kind spec.Kind
	}{
		"a type TYPES has not": {"Lane", spec.KeyError},
		"an on_demand_record":  {"Big", spec.TypeError},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := m.TypeValues(c.name)

			// Assert
			if !spec.IsKind(err, c.kind) || !strings.Contains(err.Error(), c.name) {
				t.Errorf("TypeValues(%s) = %v, want a %v naming it", c.name, err, c.kind)
			}
		})
	}
}
