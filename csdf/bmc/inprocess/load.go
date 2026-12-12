package inprocess

import (
	"bytes"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
)

// load is the model of diagram, as csdfpromote -format json prints it,
// its markers of the Go glue lifted (markers.Lifted).
func load(diagram []byte) (*explore.Model, error) {
	d, err := markers.Diagram(bytes.NewReader(diagram))
	if err != nil {
		return nil, err
	}
	return explore.LoadDiagram(d)
}
