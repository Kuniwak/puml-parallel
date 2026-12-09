// Package composition runs the composing tools' steps through a glue's
// rendering (docs/NO_BUILTIN_SYNTAX.md): it reads the operands' clauses,
// composes, and writes the result as a rendering.Composing says, so that a
// tool only reads its input and prints.
package composition

import (
	"bytes"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/compexpr"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// Compose is the text of the parallel composition of the diagrams at
// paths, synchronised on sync and titled name, its clauses read and written
// as c says: what csdfparallel prints.
func Compose(c rendering.Composing, paths []string, sync []string, name string) (string, error) {
	diagrams, err := coreio.LoadAll(paths, c.Lift)
	if err != nil {
		return "", fmt.Errorf("composition.Compose: %w", err)
	}
	language, err := c.Language(diagrams)
	if err != nil {
		return "", fmt.Errorf("composition.Compose: %w", err)
	}
	composite, err := core.ComposeAll(diagrams, sync)
	if err != nil {
		return "", fmt.Errorf("composition.Compose: %w", err)
	}
	composite.Name = name
	return write(c, composite, language)
}

// ComposeTree is the text of the composition tree expr, its REFER paths
// read relative to baseDir, titled name, its clauses read and written as c
// says: what csdfcompplantuml prints.
func ComposeTree(c rendering.Composing, expr compexpr.Expr, baseDir, name string) (string, error) {
	var operands []*core.Diagram
	load := coreio.FileLoader(baseDir, c.Lift)
	composite, err := coreio.ComposeTree(expr, func(path string) (*core.Diagram, error) {
		d, err := load(path)
		if err == nil {
			operands = append(operands, d)
		}
		return d, err
	})
	if err != nil {
		return "", fmt.Errorf("composition.ComposeTree: %w", err)
	}
	language, err := c.Language(operands)
	if err != nil {
		return "", fmt.Errorf("composition.ComposeTree: %w", err)
	}
	composite.Name = name
	return write(c, composite, language)
}

// Hide is the text of the diagram raw, a .puml text or a .png read from
// file as given, "-" for standard input, with channels hidden, its clauses read and written as c says: what csdfhide
// prints.
func Hide(c rendering.Composing, file string, source io.Reader, channels []string) (string, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return "", fmt.Errorf("composition.Hide: %w", err)
	}
	diagram, err := coreio.ReadBytes(file, bytes.NewReader(raw), c.Lift)
	if err != nil {
		return "", fmt.Errorf("composition.Hide: %w", err)
	}
	language, err := c.Language([]*core.Diagram{diagram})
	if err != nil {
		return "", fmt.Errorf("composition.Hide: %w", err)
	}
	hidden, err := core.Hide(diagram, channels)
	if err != nil {
		return "", fmt.Errorf("composition.Hide: %w", err)
	}
	return write(c, hidden, language)
}

// write is d in its canonical order, recording language, written as
// c says.
func write(c rendering.Composing, d *core.Diagram, language *core.Language) (string, error) {
	written, err := c.Write(d, language)
	if err != nil {
		return "", fmt.Errorf("composition.write: %w", err)
	}
	return coreio.WriteCanonical(written)
}

// Expansion is a diagram tree expanded (coreio.ExpandTree): Read as the
// tools read it, its markers lifted, the language Language its diagrams
// record, and Warnings of the promotion.
type Expansion struct {
	Read     *core.Diagram
	Language *core.Language
	Warnings []core.Warning
}

// Expand is the expansion of tree, read from file as given, "-" for
// standard input, its clauses read as c says, in the post mode given gives
// where tree records none, nil for none: what csdfpromote expands.
func Expand(c rendering.Composing, file string, tree *cst.SyntaxTree, given *core.PostMode) (Expansion, error) {
	d, warnings, err := coreio.ExpandTree(file, tree, c.Lift, given)
	if err != nil {
		return Expansion{}, fmt.Errorf("composition.Expand: %w", err)
	}
	language, err := c.Language([]*core.Diagram{d})
	if err != nil {
		return Expansion{}, fmt.Errorf("composition.Expand: %w", err)
	}
	return Expansion{Read: d, Language: language, Warnings: warnings}, nil
}

// JSON is e as csdfpromote -format json prints it, its clauses written as c
// says.
func (e Expansion) JSON(c rendering.Composing) ([]byte, error) {
	d := *e.Read
	d.Language = e.Language
	raw, err := core.MarshalDiagram(&d)
	if err != nil {
		return nil, fmt.Errorf("composition.Expansion.JSON: %w", err)
	}
	return c.WriteJSON(raw)
}

// PUML is e as csdfpromote prints it, its clauses written as c says.
func (e Expansion) PUML(c rendering.Composing) (string, error) {
	written, err := c.Write(e.Read, e.Language)
	if err != nil {
		return "", fmt.Errorf("composition.Expansion.PUML: %w", err)
	}
	return coreio.Write(written)
}

// Glossed is PUML with the constructs of each edge glossed by ts, as they
// are read.
func (e Expansion) Glossed(c rendering.Composing, ts coreio.Templates) (string, error) {
	written, err := c.Write(e.Read, e.Language)
	if err != nil {
		return "", fmt.Errorf("composition.Expansion.Glossed: %w", err)
	}
	return coreio.WriteGlossedAs(written, e.Read, ts)
}
