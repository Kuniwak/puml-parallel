package coreio

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// ReadSourceDiagram is the diagram source writes, read by ReadTreeDiagram
// from its syntax tree (csdf.Parse).
func ReadSourceDiagram(source string, include Include, lift Lift) (*core.Diagram, error) {
	tree, err := csdf.Parse("", source)
	if err != nil {
		return nil, err
	}
	return ReadTreeDiagram(tree, include, lift)
}

// ReadTreeDiagram is the diagram tree writes, its clauses read lifted by
// lift: a plain diagram lowered (Lower), a global one (docs/PROMOTION.md)
// with each !include read by include, as the edges it writes itself, its
// start edge's line among them (ReadPromotionTree).
func ReadTreeDiagram(tree *csdf.SyntaxTree, include Include, lift Lift) (*core.Diagram, error) {
	if !csdf.HoldsDirectives(tree.Body) {
		return Lower(tree, lift)
	}
	resolved, err := ResolveIncludes(tree, include)
	if err != nil {
		return nil, err
	}
	p, err := ReadPromotionTree(resolved, lift)
	if err != nil {
		return nil, err
	}
	return &core.Diagram{Init: p.Init, InitPost: p.InitPost, InitLine: csdf.StartLine(tree.Body), Edges: p.Edges, Vars: p.Vars, Language: p.Language}, nil
}
