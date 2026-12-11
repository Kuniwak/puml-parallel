package builtins_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/builtins"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestFieldReadsAFieldAsTheWalkReadsIt(t *testing.T) {
	members := builtins.Observed{"none": {}, "active": {"n"}, "suspended": {"why"}}
	n := value.Entry{Key: value.String("n"), Val: value.Int(2)}
	why := value.Entry{Key: value.String("why"), Val: value.String("late")}
	cases := map[string]struct {
		r       *value.Value
		name    string
		family  builtins.Observed
		want    *value.Value
		missing bool
		errs    bool
	}{
		"an instance's field its state observes":           {value.Rec("active", value.Map(n)), "n", members, value.Int(2), false, false},
		"an instance's field another state observes":       {value.Rec("suspended", value.Map(why)), "n", members, nil, true, false},
		"an instance's field no state observes":            {value.Rec("active", value.Map(n)), "age", members, nil, false, true},
		"an instance's field its state observes but lacks": {value.Rec("active", value.Map()), "n", members, nil, false, true},
		"a record of no family, by its key":                {value.Rec("active", value.Map(n)), "n", nil, value.Int(2), false, false},
		"a map, by its key":                                {value.Map(n), "n", nil, value.Int(2), false, false},
		"a map without the key":                            {value.Map(why), "n", nil, nil, false, true},
		"a value that is no record":                        {value.Int(1), "n", nil, nil, false, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup: c.

			// Execute
			got, ok, err := builtins.Field(c.r, c.name, c.family)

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
