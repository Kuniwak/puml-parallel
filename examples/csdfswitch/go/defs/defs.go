// Package defs names the constants and the functions the Go clauses of
// vending_machine.puml use. Change is paid greedily, 100-yen coins first,
// which is exact for these two coins.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

var (
	// PRICE is the price of each product.
	PRICE = Dict(Str("cola"), Int(100), Str("tea"), Int(150))
	// CAPACITY is the most units of a product the machine holds.
	CAPACITY = Int(2)
	// FULL is the stock after a restock.
	FULL = Dict(Str("cola"), CAPACITY, Str("tea"), CAPACITY)
	// KEY is the field of the cash a coin is kept in.
	KEY = Dict(Int(50), Str("yen50"), Int(100), Str("yen100"))
	// MAX_COINS is the most coins of a kind the machine holds.
	MAX_COINS = Int(4)
	// INITIAL_CASH is the change the machine starts with.
	INITIAL_CASH = Dict(Str("yen50"), Int(1), Str("yen100"), Int(0))
	// LIMIT is the most credit a customer may put in.
	LIMIT = Int(200)
)

// Plus is the map m with n added to its entry at key.
func Plus(m, key, n *value.Value) *value.Value {
	return DictOf(Keys(m), func(k *value.Value) (*value.Value, *value.Value) {
		if Eq(k, key) {
			return k, Add(Index(m, k), n)
		}
		return k, Index(m, k)
	})
}

// HundredsPaid is how many 100-yen coins paying amount from cash takes.
func HundredsPaid(cash, amount *value.Value) *value.Value {
	return Min(Tup(Field(cash, "yen100"), FloorDiv(amount, Int(100))))
}

// CanPay says whether cash can pay amount.
func CanPay(cash, amount *value.Value) bool {
	return Le(Sub(amount, Mul(Int(100), HundredsPaid(cash, amount))), Mul(Int(50), Field(cash, "yen50")))
}

// Pay is cash after paying amount.
func Pay(cash, amount *value.Value) *value.Value {
	hundreds := HundredsPaid(cash, amount)
	return Dict(
		Str("yen100"), Sub(Field(cash, "yen100"), hundreds),
		Str("yen50"), Sub(Field(cash, "yen50"), FloorDiv(Sub(amount, Mul(Int(100), hundreds)), Int(50))),
	)
}
