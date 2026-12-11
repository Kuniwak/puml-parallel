package emitted

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/builtins"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestFieldReadsAFieldAsTheWalkReadsIt(t *testing.T) {
	members := builtins.Observed{"none": {}, "active": {"n"}, "suspended": {"why"}}
	observed := map[string]builtins.Observed{"none": members, "active": members, "suspended": members}
	n := value.Entry{Key: value.String("n"), Val: value.Int(2)}
	why := value.Entry{Key: value.String("why"), Val: value.String("late")}
	cases := map[string]struct {
		r       *value.Value
		name    string
		want    *value.Value
		missing bool
		errs    bool
	}{
		"the field its state observes":            {value.Rec("active", value.Map(n)), "n", value.Int(2), false, false},
		"a field another state observes":          {value.Rec("suspended", value.Map(why)), "n", nil, true, false},
		"a field no state of its family observes": {value.Rec("active", value.Map(n)), "age", nil, false, true},
		"a field its state observes but it lacks": {value.Rec("active", value.Map()), "n", nil, false, true},
		"a field of a map, by its key":            {value.Map(n), "n", value.Int(2), false, false},
		"a field a map has no key of":             {value.Map(why), "n", nil, false, true},
		"a field of a value that is no record":    {value.Int(1), "n", nil, false, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			calls := Calls{observed: observed}

			// Execute
			got, ok, err := calls.Field(c.r, c.name)

			// Assert
			if (err != nil) != c.errs {
				t.Fatalf("err = %v, want an error: %t", err, c.errs)
			}
			if c.errs {
				return
			}
			if ok == c.missing {
				t.Fatalf("ok = %t, want %t", ok, !c.missing)
			}
			if ok && !value.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
