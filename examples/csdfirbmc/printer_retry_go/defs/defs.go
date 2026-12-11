// Package defs names the constants and the function the atoms of
// printer_retry_go.puml use, and the functions its checks data
// (checks.json) names: each reads the names of its parameters.
package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

var (
	// LIMIT is the most sheets a job prints.
	LIMIT = Int(3)
	// BASE_WASTE is the sheets a job wastes before any retry.
	BASE_WASTE = Int(1)
	// RETRIES bounds the retries: the assume note, as a bound.
	RETRIES = Int(2)
	// REFILLS is how many refills the scenario allows.
	REFILLS = Int(2)
	// INITIAL is the sheets in the tray at the start.
	INITIAL = Int(4)
)

// Waste is the sheets a job wastes after retries retries: each retry jams
// one more sheet.
func Waste(retries *value.Value) *value.Value { return Add(BASE_WASTE, retries) }

// The updates of the running totals the diagram does not keep.

// AddRefill is 総補充 after a refill of 補充数 sheets.
func AddRefill(総補充, 補充数 *value.Value) *value.Value { return Add(総補充, 補充数) }

// AddPrinted is 総印刷 after a job of 印刷枚数 sheets.
func AddPrinted(総印刷, 印刷枚数 *value.Value) *value.Value {
	return Add(総印刷, 印刷枚数)
}

// AddWasted is 総損紙 after a job retried 再試行回数 times.
func AddWasted(総損紙, 再試行回数 *value.Value) *value.Value {
	return Add(総損紙, Waste(再試行回数))
}

// AddRecovered is 回収済み損紙 after 未回収損紙 sheets are cleared.
func AddRecovered(回収済み損紙, 未回収損紙 *value.Value) *value.Value {
	return Add(回収済み損紙, 未回収損紙)
}

// The invariants.

// TrayBalance is that a job takes its sheets plus the jammed ones, and a
// refill adds its sheets as is.
func TrayBalance(用紙, 総補充, 総印刷, 総損紙, 回収済み損紙 *value.Value) bool {
	return Eq(用紙, Add(Sub(Sub(Add(INITIAL, 総補充), 総印刷), 総損紙), 回収済み損紙))
}

// BalanceOnceRecovered is that once every jam is cleared and re-fed, the
// tray is refills minus printed sheets.
func BalanceOnceRecovered(用紙, 未回収損紙, 総補充, 総印刷 *value.Value) bool {
	return Ne(未回収損紙, Int(0)) || Eq(用紙, Sub(Add(INITIAL, 総補充), 総印刷))
}

// WithinLimit is that the job in progress is within the limit.
func WithinLimit(印刷枚数 *value.Value) bool { return Le(印刷枚数, LIMIT) }

// JobSize is the values of the type JobSize.
func JobSize() checks.Domain { return checks.Listed(Int(1), Int(2), Int(3)) }

// RefillSize is the values of the type RefillSize.
func RefillSize() checks.Domain { return checks.Listed(Int(1), Int(2)) }

// Zero is the initial value of the ghosts.
func Zero() *value.Value { return Int(0) }
