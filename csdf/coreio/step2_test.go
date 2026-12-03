package coreio

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
)

// The readers below are those of the package for a source written in the
// grammar of step 2 (csdf.ParseStep2), whose @ builtins these tests write
// the constructs in; an included file is read in it too.

func readStep2(source string) (*core.Diagram, error) {
	tree, err := csdf.ParseStep2("", source)
	if err != nil {
		return nil, fmt.Errorf("coreio.Read: %w", err)
	}
	return Lower(tree, NoLift)
}

func readAuthoredStep2(source string) (*core.Diagram, error) {
	tree, err := csdf.ParseStep2("", source)
	if err != nil {
		return nil, fmt.Errorf("coreio.ReadAuthored: %w", err)
	}
	return LowerAuthored(tree)
}

func readPromotionStep2(source string, include Include) (core.Promotion, error) {
	parsed, err := csdf.ParseStep2("", source)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.ReadPromotion: %w", err)
	}
	tree, err := ResolveIncludesWith(parsed, include, csdf.ParseStep2)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.ReadPromotion: %w", err)
	}
	p, err := ReadPromotionTree(tree, NoLift)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.ReadPromotion: %w", err)
	}
	return p, nil
}

func loadStep2(path string, lift Lift) (*core.Diagram, error) {
	src, err := pngsrc.ReadFile(path)
	if err != nil {
		return nil, err
	}
	tree, err := csdf.ParseStep2(path, src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return Lower(tree, lift)
}

func resolveIncludesStep2(tree *csdf.SyntaxTree, include Include) (*csdf.SyntaxTree, error) {
	return ResolveIncludesWith(tree, include, csdf.ParseStep2)
}
