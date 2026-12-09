package checks

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestGoExprWritesADomainAsTheGoCallsThatBuildIt(t *testing.T) {
	cases := map[string]struct {
		d    Domain
		want string
	}{
		"listed":           {Listed(value.Int(1), value.String("a")), `checks.Listed(value.Int(1), value.String("a"))`},
		"sample":           {Sample(Listed(value.Int(0)), Listed(value.Int(2))), "checks.Sample(checks.Listed(value.Int(0)), checks.Listed(value.Int(2)))"},
		"record":           {Record(Field{"n", Listed(value.Null)}), `checks.Record(checks.Field{Name: "n", Domain: checks.Listed(value.Null)})`},
		"on_demand_record": {OnDemandRecord(Field{"n", Listed()}), `checks.OnDemandRecord(checks.Field{Name: "n", Domain: checks.Listed()})`},
		"partial_map":      {PartialMap(Listed(value.Int(1)), Listed(value.Bool(true)), -1), "checks.PartialMap(checks.Listed(value.Int(1)), checks.Listed(value.Bool(true)), -1)"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := c.d.GoExpr(); got != c.want {
				t.Errorf("GoExpr() = %s, want %s", got, c.want)
			}
		})
	}
}
