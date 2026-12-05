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
// returning nothing. Disables are the file's CSDF-LINT-DISABLE lines, in
// source order.
type Input struct {
	File     string
	Diagram  *core.Diagram
	ParseErr error
	Disables []Disable
}

// Disable is a CSDF-LINT-DISABLE line at Line: it disables Rule on the
// edge at EdgeLine, the next line, for Reason; EdgeLine is 0 when the next
// line is no edge (docs/NO_BUILTIN_SYNTAX.md, Lint suppression).
type Disable struct {
	Line     int
	Rule     string
	Reason   string
	EdgeLine int
}

// NewInput reads .puml text or .png bytes (the embedded PlantUML source is
// extracted from PNG inputs) as one lint input, its clauses as formulas
// (coreio.Lower). The file name is what the findings point at; pass "-"
// for standard input. Each clause's markers are read by lift.
func NewInput(file string, content []byte, lift coreio.Lift) *Input {
	src, err := pngsrc.Extract(content)
	if err != nil {
		return &Input{File: file, ParseErr: fmt.Errorf("lint.NewInput: reading PlantUML source: %w", err)}
	}
	tree, err := csdf.Parse("", src)
	if err != nil {
		return &Input{File: file, ParseErr: fmt.Errorf("lint.NewInput: %w", err)}
	}
	d, err := coreio.Lower(tree, lift)
	if err != nil {
		return &Input{File: file, ParseErr: fmt.Errorf("lint.NewInput: %w", err)}
	}
	return &Input{File: file, Diagram: d, Disables: disablesOf(tree.Body)}
}

// disablesOf is the CSDF-LINT-DISABLE lines of body, each with the line of
// the edge written on the next line, if any.
func disablesOf(body []csdf.Element) []Disable {
	var out []Disable
	for i, e := range body {
		l, ok := e.(*csdf.LintDisableSyntax)
		if !ok {
			continue
		}
		d := Disable{Line: l.Line, Rule: l.Rule, Reason: l.Reason}
		if i+1 < len(body) {
			if edge, ok := body[i+1].(*csdf.EdgeSyntax); ok && edge.Line == l.Line+1 {
				d.EdgeLine = edge.Line
			}
		}
		out = append(out, d)
	}
	return out
}
