// Package module is the checks module of the Go clauses of
// vending_machine.puml: the domains of its types.
package module

import (
	. "csdfgo/defs"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// upTo lists the integers from 0 to n, stepping by step.
func upTo(n, step int64) checks.Domain {
	var vs []*value.Value
	for i := int64(0); i <= n; i += step {
		vs = append(vs, Int(i))
	}
	return checks.Listed(vs...)
}

// Module gives the tables of the checks module.
func Module() checks.Module {
	units := upTo(CAPACITY.BigInt().Int64(), 1)
	coins := upTo(MAX_COINS.BigInt().Int64(), 1)
	return checks.Module{
		Types: map[string]checks.Domain{
			"Product": checks.Listed(Str("cola"), Str("tea")),
			"Stock":   checks.Record(checks.Field{Name: "cola", Domain: units}, checks.Field{Name: "tea", Domain: units}),
			"Coin":    checks.Listed(Int(50), Int(100)),
			"Cash":    checks.Record(checks.Field{Name: "yen50", Domain: coins}, checks.Field{Name: "yen100", Domain: coins}),
			"Count":   checks.Listed(Int(1), Int(2)),
			"Amount":  upTo(100*MAX_COINS.BigInt().Int64(), 50),
		},
	}
}
