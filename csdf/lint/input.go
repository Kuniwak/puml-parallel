package lint

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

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
// refused with the error, naming the file and the line. postMode is the
// post mode an option gives, nil for none (core.ResolvePostMode).
func NewInput(file string, content io.Reader, lift coreio.Lift, postMode *core.PostMode) (*Input, error) {
	tree, err := coreio.ParseBytes("", content)
	if err != nil {
		return &Input{File: file, ParseErr: fmt.Errorf("lint.NewInput: %w", err)}, nil
	}
	return NewInputFrom(file, tree, lift, postMode)
}

// NewInputFrom is NewInput of a file already parsed into tree, its clauses
// lowered as formulas (coreio.LowerResolving) by lift: a tree that does not
// lower is an input whose ParseErr says why; a post mode postMode gives
// against the diagram's (core.DirectiveConflict) and a malformed
// CSDF-LINT-DISABLE line are refused as NewInput refuses it.
func NewInputFrom(file string, tree *cst.SyntaxTree, lift coreio.Lift, postMode *core.PostMode) (*Input, error) {
	d, err := coreio.LowerResolving(file, tree, lift, core.AllPostModes, postMode)
	var conflict *core.DirectiveConflict
	if errors.As(err, &conflict) {
		return nil, err
	}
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
// standard input, its content, and the post mode an option gives, nil for
// none.
type Source struct {
	File     string
	Content  []byte
	PostMode *core.PostMode
}

// InputError is an input NewInput refuses: File names it, and Err says
// why.
type InputError struct {
	File string
	Err  error
}

func (e *InputError) Error() string { return e.Err.Error() }
func (e *InputError) Unwrap() error { return e.Err }

// File is a file to lint and its inputs: the file itself, or one input
// per representation of a diagram declaring representations, each as
// csdfswitch prints it and named FILE#NAME (docs/REPRESENTATIONS.md, Other
// tools), in the order declared; a representation csdfswitch refuses is an
// input whose ParseErr says why.
type File struct {
	Name   string
	Inputs []*Input
	// disables are the file's CSDF-LINT-DISABLE lines, those of each input
	// that reads, one of each line: every representation keeps them.
	disables []Disable
}

// ReadFiles are the files of sources, in order, each input read by
// NewInput. It refuses an input NewInput refuses with an *InputError, and a
// file whose markers lift could not read with the *rendering.Error naming
// the file: a run that cannot read the markers has no findings to give.
func ReadFiles(sources []Source, lift coreio.Lift) ([]File, error) {
	files := make([]File, 0, len(sources))
	for _, src := range sources {
		file := File{Name: src.File}
		for _, r := range representations(src) {
			if r.err != nil {
				file.Inputs = append(file.Inputs, &Input{File: r.File, ParseErr: fmt.Errorf("lint.ReadFiles: %w", r.err)})
				continue
			}
			in, err := NewInput(r.File, bytes.NewReader(r.Content), lift, src.PostMode)
			if err != nil {
				return nil, &InputError{File: r.File, Err: err}
			}
			var unlifted *rendering.Error
			if errors.As(in.ParseErr, &unlifted) {
				return nil, &rendering.Error{Err: fmt.Errorf("%s: %w", r.File, in.ParseErr)}
			}
			file.Inputs = append(file.Inputs, in)
			file.addDisables(in.disables)
		}
		files = append(files, file)
	}
	return files, nil
}

// representation is a source of one input of a file, or err, why its
// representation does not read.
type representation struct {
	Source
	err error
}

// representations are the sources of the inputs of src (File): src itself
// when it declares no representations, or does not read, for NewInput to
// say why; else one of each representation (csdf.SwitchEach).
func representations(src Source) []representation {
	text, err := pngsrc.Extract(bytes.NewReader(src.Content))
	if err != nil {
		return []representation{{Source: src}}
	}
	each, err := csdf.SwitchEach(src.File, strings.NewReader(text))
	if err != nil || each == nil {
		return []representation{{Source: src}}
	}
	out := make([]representation, 0, len(each))
	for _, r := range each {
		out = append(out, representation{Source: Source{File: src.File + "#" + r.Name, Content: []byte(r.Source)}, err: r.Err})
	}
	return out
}

// addDisables adds to f's CSDF-LINT-DISABLE lines those of ds it does not
// hold, by line.
func (f *File) addDisables(ds []Disable) {
	for _, d := range ds {
		if !slices.ContainsFunc(f.disables, func(e Disable) bool { return e.Line == d.Line }) {
			f.disables = append(f.disables, d)
		}
	}
}
