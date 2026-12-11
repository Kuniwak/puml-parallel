// Package lift lifts a diagram's csdfir and its checks data to csdfbmcir,
// the one place the checks data enters bounded model checking: it checks
// the checks data against the diagram's signature and shrinks the diagram
// by the reductions chosen.
package lift

import (
	"bytes"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/bmcir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/shrink"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Lift is the csdfbmcir of the diagram's JSON raw, as csdfpromote -format
// json prints it, and the checks data checksRaw: the diagram shrunk by r,
// each reduction decided by p (shrink.Shrink), as it is when r chooses
// none. Checks data that does not fit the diagram (bmcir.Fit) is refused.
func Lift(raw, checksRaw []byte, r shrink.Reductions, p shrink.Properties) ([]byte, error) {
	d, err := core.ReadDiagramLenient(raw)
	if err != nil {
		return nil, err
	}
	data, err := checks.ReadData(bytes.NewReader(checksRaw))
	if err != nil {
		return nil, err
	}
	if err := bmcir.Fit(d, data); err != nil {
		return nil, err
	}
	if r != (shrink.Reductions{}) {
		if raw, err = shrink.Shrink(raw, r, p); err != nil {
			return nil, err
		}
	}
	return bmcir.Marshal(bytes.TrimSpace(raw), bytes.TrimSpace(checksRaw))
}
