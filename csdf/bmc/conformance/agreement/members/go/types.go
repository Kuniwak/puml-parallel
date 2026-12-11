// Code of the types the checks data names: the IDs are a sample of the
// members, m1 to m3, and m4 is one more.

package defs

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	. "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
)

// MemberIdValues is the values of the type MemberId.
func MemberIdValues() checks.Domain {
	return checks.Sample(checks.Listed(Str("m1"), Str("m2"), Str("m3")), checks.Listed(Str("m4")))
}

// SuspendReasonValues is the values of the type SuspendReason.
func SuspendReasonValues() checks.Domain { return checks.Listed(Str("延滞"), Str("規約違反")) }
