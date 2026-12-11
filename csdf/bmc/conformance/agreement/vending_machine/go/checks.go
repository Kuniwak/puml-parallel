// Code of the checks data of the Go clauses of vending_machine.puml, as
// examples/csdfswitch/go/module is their checks module: the domains of its
// types, the running totals the diagram does not keep, and the invariants
// relating them to the coins in the machine.

package defs

import (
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

// worth is the yen the coins of cash are worth.
func worth(cash *value.Value) *value.Value {
	return Add(Mul(Int(50), Field(cash, "yen50")), Mul(Int(100), Field(cash, "yen100")))
}

// units is the products in stock.
func units(stock *value.Value) *value.Value { return Sum(Values(stock)) }

// ProductValues is the values of the type Product.
func ProductValues() checks.Domain { return checks.Listed(Str("cola"), Str("tea")) }

// StockValues is the values of the type Stock.
func StockValues() checks.Domain {
	n := upTo(CAPACITY.BigInt().Int64(), 1)
	return checks.Record(checks.Field{Name: "cola", Domain: n}, checks.Field{Name: "tea", Domain: n})
}

// CoinValues is the values of the type Coin.
func CoinValues() checks.Domain { return checks.Listed(Int(50), Int(100)) }

// CashValues is the values of the type Cash.
func CashValues() checks.Domain {
	n := upTo(MAX_COINS.BigInt().Int64(), 1)
	return checks.Record(checks.Field{Name: "yen50", Domain: n}, checks.Field{Name: "yen100", Domain: n})
}

// CountValues is the values of the type Count.
func CountValues() checks.Domain { return checks.Listed(Int(1), Int(2)) }

// AmountValues is the values of the type Amount.
func AmountValues() checks.Domain { return upTo(100*MAX_COINS.BigInt().Int64(), 50) }

// Zero is the initial value of the ghosts, and owed after a cancel or
// the change returned.
func Zero() *value.Value { return Int(0) }

// SoldAfterChoose is sold after product is chosen.
func SoldAfterChoose(sold, product *value.Value) *value.Value {
	return Add(sold, Index(PRICE, product))
}

// SoldUnitsAfterChoose is sold_units after a product is chosen.
func SoldUnitsAfterChoose(sold_units *value.Value) *value.Value { return Add(sold_units, Int(1)) }

// RestockedAfterRestock is restocked_units after stock is restocked.
func RestockedAfterRestock(restocked_units, stock *value.Value) *value.Value {
	return Sub(Add(restocked_units, units(FULL)), units(stock))
}

// CollectedAfterCollect is collected after the 100-yen coins of cash are collected.
func CollectedAfterCollect(collected, cash *value.Value) *value.Value {
	return Add(collected, Mul(Int(100), Field(cash, "yen100")))
}

// RefilledAfterRefill is refilled after count 50-yen coins are refilled.
func RefilledAfterRefill(refilled, count *value.Value) *value.Value {
	return Add(refilled, Mul(Int(50), count))
}

// OwedAfterInsert is owed after coin is inserted.
func OwedAfterInsert(owed, coin *value.Value) *value.Value { return Add(owed, coin) }

// OwedAfterChoose is owed after product is chosen.
func OwedAfterChoose(owed, product *value.Value) *value.Value {
	return Sub(owed, Index(PRICE, product))
}

// CashBalances says no coin appears or disappears.
func CashBalances(cash, refilled, sold, collected, owed *value.Value) bool {
	return Eq(worth(cash), Add(Sub(Add(Add(worth(INITIAL_CASH), refilled), sold), collected), owed))
}

// StockBalances says every product that left was sold, and every one sold was stocked.
func StockBalances(stock, restocked_units, sold_units *value.Value) bool {
	return Eq(units(stock), Sub(Add(units(FULL), restocked_units), sold_units))
}

// ChangePayable says the machine never promises change it cannot pay.
func ChangePayable(cash, change *value.Value) bool { return CanPay(cash, change) }

// CollectedIsSold is broken on purpose, as in the Python twin: a product
// paid in 50-yen coins leaves its price among the change.
func CollectedIsSold(cash, collected, sold, owed *value.Value) bool {
	return Ne(Field(cash, "yen100"), Int(0)) || Ne(owed, Int(0)) || Eq(collected, sold)
}
