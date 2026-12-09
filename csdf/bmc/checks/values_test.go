package checks

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestValuesAreTheValuesOfATypeItsSampleOrWideWithTheValuesBeyondIt(t *testing.T) {
	m := aModule()
	cases := map[string]struct {
		name string
		wide bool
		want []*value.Value
	}{
		"listed":         {"ID", false, []*value.Value{value.String("a"), value.String("b")}},
		"listed, wide":   {"ID", true, []*value.Value{value.String("a"), value.String("b")}},
		"a sample":       {"N", false, []*value.Value{value.Int(0), value.Int(1)}},
		"a sample, wide": {"N", true, []*value.Value{value.Int(0), value.Int(1), value.Int(2)}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := m.Values(c.name, c.wide)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got, cmp.Comparer(value.Equal)); diff != "" {
				t.Errorf("Values(%s, %t) (-want +got):\n%s", c.name, c.wide, diff)
			}
		})
	}
}

func TestValuesRefuseATypeTheyCannotList(t *testing.T) {
	m := aModule()
	t.Run("an on_demand_record, as ErrNotListed", func(t *testing.T) {
		// Execute
		_, err := m.Values("Big", false)

		// Verify
		if !errors.Is(err, ErrNotListed) {
			t.Errorf("Values(Big) error = %v, want ErrNotListed", err)
		}
	})
	t.Run("a type TYPES has not", func(t *testing.T) {
		// Execute
		_, err := m.Values("Lane", false)

		// Verify
		if err == nil || errors.Is(err, ErrNotListed) {
			t.Errorf("Values(Lane) error = %v, want one naming no type", err)
		}
	})
}

func TestSampledSaysWhetherATypeIsOrIsBuiltOfASample(t *testing.T) {
	for name, c := range map[string]struct {
		types map[string]Domain
		want  bool
	}{
		"a sample":           {map[string]Domain{"N": Sample(Listed(value.Int(0)), Listed(value.Int(1)))}, true},
		"a map of a sample":  {map[string]Domain{"M": PartialMap(ids(), Sample(Listed(value.Int(0)), Listed(value.Int(1))), -1)}, true},
		"listed types alone": {map[string]Domain{"ID": ids()}, false},
	} {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := Module{Types: c.types}.Sampled()

			// Verify
			if got != c.want {
				t.Errorf("Sampled() = %t, want %t", got, c.want)
			}
		})
	}
}

func TestNeedsAreTheFunctionsOfTheEnvironmentAndThoseLeftToEnv(t *testing.T) {
	// Execute
	declared, left := aModule().Needs()

	// Verify
	if diff := cmp.Diff([]string{"$_0 holds", "f($_0)", "it rains", "it snows"}, declared); diff != "" {
		t.Errorf("declared (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"it snows"}, left); diff != "" {
		t.Errorf("left (-want +got):\n%s", diff)
	}
}
