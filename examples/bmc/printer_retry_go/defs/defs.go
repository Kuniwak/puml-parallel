// Package defs names the constants and the function the atoms of
// printer_retry_go.puml use.
package defs

import (
	. "github.com/Kuniwak/puml-parallel/v10/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/value"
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
