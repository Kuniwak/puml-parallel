// Package step2test reads diagrams whose clauses are written in the grammar of
// step 2 of docs/NO_BUILTIN_SYNTAX.md, the tools' own @ builtins and
// @exists, into the trees the tools read: what a test writes a construct
// in. No tool reads that grammar but csdflint -rewrite.
package step2test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
)

// Read is coreio.Read of source, read from file, written in the grammar of
// step 2.
func Read(file, source string) (*core.Diagram, error) {
	tree, err := csdf.ParseStep2(file, strings.NewReader(source))
	if err != nil {
		return nil, fmt.Errorf("step2.Read: %w", err)
	}
	return coreio.Lower(file, tree, coreio.NoLift)
}

// MustRead is Read of source, read from file, failing t when it cannot be
// read.
func MustRead(t *testing.T, file, source string) *core.Diagram {
	t.Helper()
	d, err := Read(file, source)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// ReadBytes is coreio.ReadBytes of raw, read from file, written in the
// grammar of step 2, each clause's markers read by lift.
func ReadBytes(file string, raw []byte, lift coreio.Lift) (*core.Diagram, error) {
	tree, err := coreio.ParseBytesWith(file, bytes.NewReader(raw), csdf.ParseStep2)
	if err != nil {
		return nil, fmt.Errorf("step2.ReadBytes: %w", err)
	}
	return coreio.Lower(file, tree, lift)
}

// ReadExpandedBytes is coreio.ReadExpandedBytes of raw, read from file,
// written in the grammar of step 2; the files include gives are read in it
// too.
func ReadExpandedBytes(file string, raw []byte, include coreio.Include, lift coreio.Lift) (*core.Diagram, []core.Warning, error) {
	parsed, err := coreio.ParseBytesWith(file, bytes.NewReader(raw), csdf.ParseStep2)
	if err != nil {
		return nil, nil, fmt.Errorf("step2.ReadExpandedBytes: %w", err)
	}
	tree, err := ResolveIncludes(parsed, include)
	if err != nil {
		return nil, nil, fmt.Errorf("step2.ReadExpandedBytes: %w", err)
	}
	return coreio.ExpandTree(file, tree, lift)
}

// Load is coreio.Load of the file at path written in the grammar of step 2.
func Load(path string, lift coreio.Lift) (*core.Diagram, error) {
	src, err := pngsrc.ReadFile(path)
	if err != nil {
		return nil, err
	}
	tree, err := csdf.ParseStep2(path, strings.NewReader(src))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return coreio.Lower(path, tree, lift)
}

// Clause is the formula of text written in the grammar of step 2.
func Clause(text string) (clause.And, error) { return clause.ParseStep2(text) }

// Diagram is the syntax tree of source written in the grammar of step 2,
// read from path.
func Diagram(path, source string) (*cst.SyntaxTree, error) {
	return csdf.ParseStep2(path, strings.NewReader(source))
}

// ReadAuthored is coreio.ReadAuthored of source, read from file, written in
// the grammar of step 2.
func ReadAuthored(file, source string) (*core.Diagram, error) {
	tree, err := csdf.ParseStep2(file, strings.NewReader(source))
	if err != nil {
		return nil, fmt.Errorf("step2.ReadAuthored: %w", err)
	}
	return coreio.LowerAuthored(file, tree)
}

// ReadPromotion is coreio.ReadPromotion of source, read from file, written
// in the grammar of step 2; the files include gives are read in it too.
func ReadPromotion(file, source string, include coreio.Include) (core.Promotion, error) {
	parsed, err := csdf.ParseStep2(file, strings.NewReader(source))
	if err != nil {
		return core.Promotion{}, fmt.Errorf("step2.ReadPromotion: %w", err)
	}
	tree, err := ResolveIncludes(parsed, include)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("step2.ReadPromotion: %w", err)
	}
	p, err := coreio.ReadPromotionTree(file, tree, coreio.NoLift)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("step2.ReadPromotion: %w", err)
	}
	return p, nil
}

// ResolveIncludes is coreio.ResolveIncludes of tree, the files include gives
// read in the grammar of step 2.
func ResolveIncludes(tree *cst.SyntaxTree, include coreio.Include) (*cst.SyntaxTree, error) {
	return coreio.ResolveIncludesWith(tree, include, csdf.ParseStep2)
}
