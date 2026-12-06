package lint

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
)

// Input is one file, as the rules read it. The source is read once here
// rather than once per rule, so every rule sees the same diagram and the same
// failure.
//
// Diagram is nil exactly when ParseErr is not: a rule that reads transitions
// has nothing to say about a file that does not read, and says so by
// returning nothing. disables are the file's CSDF-LINT-DISABLE lines, in
// source order, set only by NewInput once it has checked them, so an Input
// built by hand disables nothing.
type Input struct {
	File     string
	Diagram  *core.Diagram
	ParseErr error
	disables []Disable
}

// Disable is a CSDF-LINT-DISABLE line bound to the edge it disables a
// rule on (csdf.LintDisable).
type Disable = csdf.LintDisable

// NewInput reads .puml text or .png bytes (the embedded PlantUML source is
// extracted from PNG inputs) as one lint input, its clauses as formulas
// (coreio.ReadBytesTree). The file name is what the findings point at; pass
// "-" for standard input. Each clause's markers are read by lift. A file
// that does not read is an input whose ParseErr says why; a file whose
// CSDF-LINT-DISABLE line names a rule csdflint does not have or
// unused-lint-disable, gives no reason, or is not followed by an edge is
// refused with the error, naming the file and the line.
func NewInput(file string, content []byte, lift coreio.Lift) (*Input, error) {
	src, err := pngsrc.Extract(content)
	if err != nil {
		return &Input{File: file, ParseErr: fmt.Errorf("lint.NewInput: reading PlantUML source: %w", err)}, nil
	}
	tree, err := csdf.Parse("", src)
	if err != nil {
		return &Input{File: file, ParseErr: fmt.Errorf("lint.NewInput: %w", err)}, nil
	}
	return NewInputFrom(file, tree, lift)
}

// NewInputFrom is NewInput of a file already parsed into tree, its clauses
// lowered as formulas (coreio.LowerAccepting) by lift: a tree that does not
// lower is an input whose ParseErr says why, and a malformed
// CSDF-LINT-DISABLE line is refused as NewInput refuses it.
func NewInputFrom(file string, tree *csdf.SyntaxTree, lift coreio.Lift) (*Input, error) {
	d, err := coreio.LowerAccepting(tree, lift, core.AllPostModes)
	if err != nil {
		return &Input{File: file, ParseErr: fmt.Errorf("lint.NewInputFrom: %w", err)}, nil
	}
	in := &Input{File: file, Diagram: d, disables: csdf.LintDisables(tree)}
	if err := checkDisables(in); err != nil {
		return nil, err
	}
	return in, nil
}
