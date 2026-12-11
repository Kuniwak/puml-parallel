package emitted

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/builtins"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// The meaning of a read is builtins.Field's (builtins/field_test.go):
// these tell only which family Calls.Field reads it of.
func TestFieldReadsOfTheFamilyOfTheInstancesState(t *testing.T) {
	// A field another state of the family observes is missing of its
	// family; read of no family, it is the record's own.
	members := builtins.Observed{"active": {"n"}, "suspended": {"why"}}
	n := value.Entry{Key: value.String("n"), Val: value.Int(2)}
	cases := map[string]struct {
		state   string
		missing bool
	}{
		"a state of a known family": {"suspended", true},
		"a state in no family":      {"elsewhere", false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			calls := Calls{observed: map[string]builtins.Observed{"active": members, "suspended": members}}

			// Execute
			got, ok, err := calls.Field(value.Rec(c.state, value.Map(n)), "n")

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if ok == c.missing {
				t.Fatalf("ok = %t, want %t", ok, !c.missing)
			}
			if ok && !value.Equal(got, value.Int(2)) {
				t.Errorf("got %v, want 2", got)
			}
		})
	}
}
