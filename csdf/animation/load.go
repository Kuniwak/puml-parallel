package animation

import (
	"bytes"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

// ReadDiagram reads the diagram a session explores, source, a .puml text
// or a .png, as coreio.ReadExpandedBytes reads it: a promotion is explored as its expansion, families included,
// each !include resolved by include, and the warnings of the promotion are
// returned, each clause's markers read by lift. A clause of the old syntax
// is refused with coreio's error. file is the file source was read from,
// as given, "-" for standard input.
func ReadDiagram(file string, source []byte, include coreio.Include, lift coreio.Lift) (*core.Diagram, []core.Warning, error) {
	d, warnings, err := coreio.ReadExpandedBytes(file, bytes.NewReader(source), include, lift)
	if err != nil {
		return nil, nil, fmt.Errorf("animation.ReadDiagram: %w", err)
	}
	return d, warnings, nil
}
