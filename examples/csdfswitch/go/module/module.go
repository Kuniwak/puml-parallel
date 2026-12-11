// Package module is the checks module of the Go clauses of
// vending_machine.puml, as examples/csdfirbmc/vending_stock_formal_defs.py is of
// the Python ones: the domains of its types, the running totals the diagram
// does not keep, and the invariants relating them to the coins in the
// machine.
package module

import (
	. "csdfgo/defs"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// upTo lists the integers from 0 to n, stepping by step.
func upTo(n, step int64) checks.Domain {
	var vs []*value.Value
	for i := int64(0); i <= n; i += step {
		vs = append(vs, Int(i))
	}
	return checks.Listed(vs...)
}

// worth is the yen the coins of cash are worth.
func worth(cash *value.Value) *value.Value {
	return Add(Mul(Int(50), Field(cash, "yen50")), Mul(Int(100), Field(cash, "yen100")))
}

// units is the products in stock.
func units(stock *value.Value) *value.Value { return Sum(Values(stock)) }

// Module gives the tables of the checks module.
func Module() checks.Module {
	stockUnits := upTo(CAPACITY.BigInt().Int64(), 1)
	coins := upTo(MAX_COINS.BigInt().Int64(), 1)
	return checks.Module{
		Types: map[string]checks.Domain{
			"Product": checks.Listed(Str("cola"), Str("tea")),
			"Stock":   checks.Record(checks.Field{Name: "cola", Domain: stockUnits}, checks.Field{Name: "tea", Domain: stockUnits}),
			"Coin":    checks.Listed(Int(50), Int(100)),
			"Cash":    checks.Record(checks.Field{Name: "yen50", Domain: coins}, checks.Field{Name: "yen100", Domain: coins}),
			"Count":   checks.Listed(Int(1), Int(2)),
			"Amount":  upTo(100*MAX_COINS.BigInt().Int64(), 50),
		},
		// "owed" is the customer's money in the machine: the credit while
		// paying, then the change until it is paid.
		Ghosts: []checks.Ghost{
			{Name: "sold", Initial: Int(0), Updates: map[string]checks.Update{
				"choose": {Reads: []string{"sold", "product"}, Fn: func(b protocol.Binding) *value.Value { return Add(b["sold"], Index(PRICE, b["product"])) }},
			}},
			{Name: "sold_units", Initial: Int(0), Updates: map[string]checks.Update{
				"choose": {Reads: []string{"sold_units"}, Fn: func(b protocol.Binding) *value.Value { return Add(b["sold_units"], Int(1)) }},
			}},
			{Name: "restocked_units", Initial: Int(0), Updates: map[string]checks.Update{
				"restock": {Reads: []string{"restocked_units", "stock"}, Fn: func(b protocol.Binding) *value.Value {
					return Sub(Add(b["restocked_units"], units(FULL)), units(b["stock"]))
				}},
			}},
			{Name: "collected", Initial: Int(0), Updates: map[string]checks.Update{
				"collect": {Reads: []string{"collected", "cash"}, Fn: func(b protocol.Binding) *value.Value {
					return Add(b["collected"], Mul(Int(100), Field(b["cash"], "yen100")))
				}},
			}},
			{Name: "refilled", Initial: Int(0), Updates: map[string]checks.Update{
				"refillChange": {Reads: []string{"refilled", "count"}, Fn: func(b protocol.Binding) *value.Value { return Add(b["refilled"], Mul(Int(50), b["count"])) }},
			}},
			{Name: "owed", Initial: Int(0), Updates: map[string]checks.Update{
				"insert":       {Reads: []string{"owed", "coin"}, Fn: func(b protocol.Binding) *value.Value { return Add(b["owed"], b["coin"]) }},
				"cancel":       {Reads: []string{"owed"}, Fn: func(protocol.Binding) *value.Value { return Int(0) }},
				"choose":       {Reads: []string{"owed", "product"}, Fn: func(b protocol.Binding) *value.Value { return Sub(b["owed"], Index(PRICE, b["product"])) }},
				"returnChange": {Reads: []string{"owed"}, Fn: func(protocol.Binding) *value.Value { return Int(0) }},
			}},
		},
		Invariants: []checks.Invariant{
			{
				// No coin appears or disappears.
				Name:  "cash = initial + refilled + sold - collected + owed",
				Reads: []string{"cash", "refilled", "sold", "collected", "owed"},
				Holds: func(b protocol.Binding) bool {
					return Eq(worth(b["cash"]), Add(Sub(Add(Add(worth(INITIAL_CASH), b["refilled"]), b["sold"]), b["collected"]), b["owed"]))
				},
			},
			{
				// Every product that left was sold, and every one sold was stocked.
				Name:  "stock = full + restocked - sold",
				Reads: []string{"stock", "restocked_units", "sold_units"},
				Holds: func(b protocol.Binding) bool {
					return Eq(units(b["stock"]), Sub(Add(units(FULL), b["restocked_units"]), b["sold_units"]))
				},
			},
			{
				// The machine never promises change it cannot pay.
				Name:  "the change owed can be paid",
				Reads: []string{"cash", "change"},
				Holds: func(b protocol.Binding) bool { return CanPay(b["cash"], b["change"]) },
			},
			{
				// Broken on purpose, as in the Python twin: a product paid in
				// 50-yen coins leaves its price among the change.
				Name:  "collected = sold, once no 100-yen coin and no customer's money is left",
				Reads: []string{"cash", "collected", "sold", "owed"},
				Holds: func(b protocol.Binding) bool {
					return Ne(Field(b["cash"], "yen100"), Int(0)) || Ne(b["owed"], Int(0)) || Eq(b["collected"], b["sold"])
				},
			},
		},
	}
}
