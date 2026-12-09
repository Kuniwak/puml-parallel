package csdfircovercmd

import (
	"bytes"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// Description is the overview "csdfircover help" shows.
const Description = `csdfircover prints the input of csdfcoverselect, CSDF-COVER, of a diagram
as csdfpromote -format json prints it (CSDF-IR): "universe" its coverage
items, "traces" the items each trace covers.`

// Subcommands returns the csdfircover commands for tools.NewSubcommandFunc.
func Subcommands() []tools.Subcommand {
	return []tools.Subcommand{
		{Name: "universe", Description: "print the coverage items of the diagram", CommandFunc: tools.NewCommandFunc(parseUniverse(), mainUniverse())},
		{Name: "traces", Description: "print the coverage items each trace covers", CommandFunc: tools.NewCommandFunc(parseTraces(), mainTraces())},
	}
}

// readDiagram reads a diagram as csdfpromote -format json prints it. Its
// clauses are not evaluated, the items and the runs being of its edges and
// the truth structure of its guards only.
func readDiagram(bs []byte) (*core.Diagram, error) {
	d, err := core.ReadDiagram(bytes.NewReader(bs))
	if err != nil {
		return nil, fmt.Errorf("csdfircovercmd.readDiagram: %w", err)
	}
	return d, nil
}
