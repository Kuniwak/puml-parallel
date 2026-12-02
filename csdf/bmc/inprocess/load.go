package inprocess

import (
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/gomarkers"
)

// load is the model of diagram, as csdfpromote -format json prints it,
// its markers of the Go glue lifted (gomarkers.Lifted).
func load(diagram []byte) (*explore.Model, error) {
	lifted, err := gomarkers.Lifted(diagram)
	if err != nil {
		return nil, err
	}
	return explore.Load(lifted)
}
