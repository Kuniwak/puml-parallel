package coreio

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

// ReadTreeDiagram is the diagram tree writes, its clauses read lifted by
// lift: a plain diagram lowered for a reader accepting the post modes
// accept (LowerAccepting), a global one (docs/PROMOTION.md) with each
// !include read by include, as the edges it writes itself, its start
// edge's line among them (ReadPromotionTree). file is the file tree was
// read from, as given, "-" for standard input.
func ReadTreeDiagram(file string, tree *cst.SyntaxTree, include Include, lift Lift, accept core.PostModes) (*core.Diagram, error) {
	if !csdf.HoldsDirectives(tree.Body) {
		return LowerAccepting(file, tree, lift, accept)
	}
	resolved, err := ResolveIncludes(tree, include)
	if err != nil {
		return nil, err
	}
	p, err := ReadPromotionTree(file, resolved, lift, nil)
	if err != nil {
		return nil, err
	}
	return &core.Diagram{Init: p.Init, InitPost: p.InitPost, InitDrawn: core.DrawnAt(file, csdf.StartLine(tree.Body)), Edges: p.Edges, Vars: p.Vars, Language: p.Language, PostMode: p.PostMode}, nil
}
