package lint

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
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
	// diagramFile is the file of the diagram the input is a
	// representation of, "" for an input of its own file (ReadInputs).
	diagramFile string
}

// Disable is a CSDF-LINT-DISABLE line bound to the edge it disables a
// rule on (cst.LintDisable).
type Disable = cst.LintDisable

// NewInput reads .puml text or .png bytes (the embedded PlantUML source is
// extracted from PNG inputs) as one lint input, its clauses as formulas
// (coreio.ReadBytesTree). The file name is what the findings point at; pass
// "-" for standard input. Each clause's markers are read by lift. A file
// that does not read is an input whose ParseErr says why; a file whose
// CSDF-LINT-DISABLE line names a rule csdflint does not have or
// unused-lint-disable, gives no reason, or is not followed by an edge is
// refused with the error, naming the file and the line.
func NewInput(file string, content []byte, lift coreio.Lift) (*Input, error) {
	tree, err := coreio.ParseBytes("", content)
	if err != nil {
		return &Input{File: file, ParseErr: fmt.Errorf("lint.NewInput: %w", err)}, nil
	}
	return NewInputFrom(file, tree, lift)
}

// NewInputFrom is NewInput of a file already parsed into tree, its clauses
// lowered as formulas (coreio.LowerAccepting) by lift: a tree that does not
// lower is an input whose ParseErr says why, and a malformed
// CSDF-LINT-DISABLE line is refused as NewInput refuses it.
func NewInputFrom(file string, tree *cst.SyntaxTree, lift coreio.Lift) (*Input, error) {
	d, err := coreio.LowerAccepting(tree, lift, core.AllPostModes)
	if err != nil {
		return &Input{File: file, ParseErr: fmt.Errorf("lint.NewInputFrom: %w", err)}, nil
	}
	in := &Input{File: file, Diagram: d, disables: cst.LintDisables(tree)}
	if err := checkDisables(in); err != nil {
		return nil, err
	}
	return in, nil
}

// Source is a file to lint: the name the findings point at, "-" for
// standard input, and its content.
type Source struct {
	File    string
	Content []byte
	// diagramFile is the file of the diagram the source is a
	// representation of, "" for a file of its own.
	diagramFile string
}

// InputError is an input NewInput refuses: File names it, and Err says
// why.
type InputError struct {
	File string
	Err  error
}

func (e *InputError) Error() string { return e.Err.Error() }
func (e *InputError) Unwrap() error { return e.Err }

// ReadInputs are the inputs of sources, in order, each read by NewInput;
// a source declaring representations is read as one input per
// representation, in the order it declares them, each as csdfswitch
// prints it and named FILE#NAME (docs/REPRESENTATIONS.md, Other tools).
// It refuses an input NewInput refuses with an *InputError, and a file
// whose markers lift could not read with the *rendering.Error naming the
// file: a run that cannot read the markers has no findings to give.
func ReadInputs(sources []Source, lift coreio.Lift) ([]*Input, error) {
	inputs := make([]*Input, 0, len(sources))
	for _, src := range expandRepresentations(sources) {
		in, err := NewInput(src.File, src.Content, lift)
		if err != nil {
			return nil, &InputError{File: src.File, Err: err}
		}
		in.diagramFile = src.diagramFile
		var unlifted *rendering.Error
		if errors.As(in.ParseErr, &unlifted) {
			return nil, &rendering.Error{Err: fmt.Errorf("%s: %w", src.File, in.ParseErr)}
		}
		inputs = append(inputs, in)
	}
	return inputs, nil
}

// expandRepresentations is sources, each declaring representations
// replaced by a source of each representation (csdf.Switch), named
// FILE#NAME. A source that does not read, or that csdf.Switch refuses in a
// representation, is left as given, for NewInput to say why it does not
// read.
func expandRepresentations(sources []Source) []Source {
	var out []Source
	for _, src := range sources {
		out = append(out, representationsOf(src)...)
	}
	return out
}

// representationsOf is src as expandRepresentations reads it.
func representationsOf(src Source) []Source {
	text, err := pngsrc.Extract(src.Content)
	if err != nil {
		return []Source{src}
	}
	tree, err := csdf.ParseRepresentations(src.File, text)
	if err != nil {
		return []Source{src}
	}
	names := cst.Representations(tree)
	if names == nil {
		return []Source{src}
	}
	out := make([]Source, 0, len(names))
	for _, name := range names {
		switched, err := csdf.Switch(src.File, text, name)
		if err != nil {
			return []Source{src}
		}
		out = append(out, Source{File: src.File + "#" + name, Content: []byte(switched), diagramFile: src.File})
	}
	return out
}

// of is the file of the diagram of in: diagramFile, else File.
func (in *Input) of() string {
	if in.diagramFile != "" {
		return in.diagramFile
	}
	return in.File
}
