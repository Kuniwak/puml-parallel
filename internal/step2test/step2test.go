// Package step2test reads diagrams whose clauses are written in the grammar of
// step 2 of docs/NO_BUILTIN_SYNTAX.md, the tools' own @ builtins and
// @exists, into the trees the tools read: what a test writes a construct
// in. No tool reads that grammar but csdflint -rewrite.
package step2test

import (
	"fmt"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
)

// Read is coreio.Read of source written in the grammar of step 2.
func Read(source string) (*core.Diagram, error) {
	tree, err := csdf.ParseStep2("", source)
	if err != nil {
		return nil, fmt.Errorf("step2.Read: %w", err)
	}
	return coreio.Lower(tree, coreio.NoLift)
}

// MustRead is Read of source, failing t when it cannot be read.
func MustRead(t *testing.T, source string) *core.Diagram {
	t.Helper()
	d, err := Read(source)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// ReadBytes is coreio.ReadBytes of raw written in the grammar of step 2,
// each clause's markers read by lift.
func ReadBytes(raw []byte, lift coreio.Lift) (*core.Diagram, error) {
	src, err := pngsrc.Extract(raw)
	if err != nil {
		return nil, fmt.Errorf("step2.ReadBytes: %w", err)
	}
	tree, err := csdf.ParseStep2("", src)
	if err != nil {
		return nil, fmt.Errorf("step2.ReadBytes: %w", err)
	}
	return coreio.Lower(tree, lift)
}

// ReadExpandedBytes is coreio.ReadExpandedBytes of raw written in the
// grammar of step 2; the files include gives are read in it too.
func ReadExpandedBytes(raw []byte, include coreio.Include, lift coreio.Lift) (*core.Diagram, []core.Warning, error) {
	src, err := pngsrc.Extract(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("step2.ReadExpandedBytes: %w", err)
	}
	parsed, err := csdf.ParseStep2("", src)
	if err != nil {
		return nil, nil, fmt.Errorf("step2.ReadExpandedBytes: %w", err)
	}
	tree, err := coreio.ResolveIncludesWith(parsed, include, csdf.ParseStep2)
	if err != nil {
		return nil, nil, fmt.Errorf("step2.ReadExpandedBytes: %w", err)
	}
	return coreio.ExpandTree(tree, lift)
}

// Load is coreio.Load of the file at path written in the grammar of step 2.
func Load(path string, lift coreio.Lift) (*core.Diagram, error) {
	src, err := pngsrc.ReadFile(path)
	if err != nil {
		return nil, err
	}
	tree, err := csdf.ParseStep2(path, src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return coreio.Lower(tree, lift)
}

// Clause is the formula of text written in the grammar of step 2.
func Clause(text string) (clause.And, error) { return clause.ParseStep2(text) }

// Diagram is the syntax tree of source written in the grammar of step 2,
// read from path.
func Diagram(path, source string) (*csdf.SyntaxTree, error) { return csdf.ParseStep2(path, source) }
