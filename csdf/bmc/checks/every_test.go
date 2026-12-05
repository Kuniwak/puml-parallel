package checks

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestEveryListsTheValuesOfATypeOnlyWhenItListsThemAll(t *testing.T) {
	cases := map[string]struct {
		name string
		want *value.Value // nil: not every value is listed
	}{
		"listed":              {"ID", value.Tuple(value.String("a"), value.String("b"))},
		"a record of listed":  {"R", value.Tuple(value.Map(value.Entry{Key: value.String("id"), Val: value.String("a")}, value.Entry{Key: value.String("n"), Val: value.Int(0)}), value.Map(value.Entry{Key: value.String("id"), Val: value.String("b")}, value.Entry{Key: value.String("n"), Val: value.Int(0)}))},
		"a sample":            {"N", nil},
		"an on_demand_record": {"Big", nil},
	}
	m := aModule()
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := m.Types[c.name].Every()

			// Assert
			if c.want == nil {
				if ok {
					t.Errorf("Every() = %v, true; want not every value", got)
				}
				return
			}
			if !ok || !value.Equal(value.Tuple(got...), c.want) {
				t.Errorf("Every() = %v, %v; want %v", got, ok, c.want)
			}
		})
	}
}
