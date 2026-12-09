package rewrite

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/pumlline"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// variables are the variables a post may leave free, by the state that
// holds them, each with the type written, in the order declared: every
// variable of a plain diagram's states, and every variable of a global
// diagram's modes but its maps, which every mode holds and promotion keeps
// (docs/NO_BUILTIN_SYNTAX.md, Posts and Migration step 4). In the post
// mode next-state-func a post leaves none free, and there are none.
//
// They are not core.Diagram.Vars, which post-leaves-variable-free reads:
// a rewrite edits the posts as written, before promotion, where a mode's
// post says nothing of the maps; Diagram.Vars is of the promoted diagram,
// whose modes hold the maps too. Both read a post's free variables by
// core.UnnamedAfter.
type variables map[string][]*cst.StateVarSyntax

// variablesOf are the variables of tree; a <<promote>> block whose title
// names no map is an error, since its map cannot be told from the
// controller's own variables.
func variablesOf(tree *cst.SyntaxTree) (variables, error) {
	for _, e := range tree.Body {
		if m, ok := e.(*cst.PostModeSyntax); ok && m.Mode == core.PostModeNextStateFunc.String() {
			return variables{}, nil
		}
	}
	maps := map[string]bool{}
	modes := map[string]bool{}
	vs := variables{}
	var walk func(body []cst.Element, depth int) error
	walk = func(body []cst.Element, depth int) error {
		for _, e := range body {
			switch e := e.(type) {
			case *cst.StateSyntax:
				if e.Stereotype == "promote" {
					t, ok := pumlline.ParsePromoteTitle(e.Label)
					if !ok {
						return fmt.Errorf("line %d: the <<promote>> block %s has the title %q, which names no map; give it a title \"<map> : (<ID> : <Key>) ⇸ <Type>\"", e.Line, e.ID, e.Label)
					}
					maps[t.Map] = true
					continue
				}
				if depth == 0 {
					modes[e.ID] = true
				}
				if err := walk(e.Body, depth+1); err != nil {
					return err
				}
			case *cst.StateVarSyntax:
				vs[e.State] = append(vs[e.State], e)
			}
		}
		return nil
	}
	if err := walk(tree.Body, 0); err != nil {
		return nil, err
	}
	// Every mode, a state of the global diagram itself, holds every map.
	for s := range vs {
		if !modes[s] {
			continue
		}
		vs[s] = slices.DeleteFunc(vs[s], func(v *cst.StateVarSyntax) bool { return maps[v.Name] })
	}
	return vs, nil
}

// anyValues are the any_value of every variable of the state dst that the
// post f does not name after the step (core.UnnamedAfter, as
// post-leaves-variable-free reads it), in the order declared; a variable
// of no type is an error, since its any_value cannot name one.
func (vs variables) anyValues(dst string, f clause.And) ([]clause.Formula, error) {
	names := make([]string, len(vs[dst]))
	for i, v := range vs[dst] {
		names[i] = v.Name
	}
	var out []clause.Formula
	for _, name := range core.UnnamedAfter(f, names) {
		v := vs[dst][slices.Index(names, name)]
		if v.Type == "" {
			return nil, fmt.Errorf("the variable %s of %s has no type, so the post leaving it free cannot say it takes any value of its type: declare it as %s : %s ; <type>", v.Name, dst, dst, v.Name)
		}
		t, err := types.Parse(v.Type)
		if err != nil {
			return nil, fmt.Errorf("the variable %s of %s: %w", v.Name, dst, err)
		}
		out = append(out, clause.AnyValue{Var: clause.Free{Name: v.Name, Primed: true}, Type: t.String()})
	}
	return out, nil
}

// unwrittenPosts are the edits writing a post on every edge in body
// written with none, start edges included, whose target has variables
// (vars): the any_value of each, spelled through g, the post appended to
// the edge's line. An edge whose label goes on past its line, such as by
// a block comment, is an error, to be rewritten by hand.
func unwrittenPosts(source string, g rendering.Glue, body []cst.Element, vars variables) ([]edit, error) {
	var edits []edit
	add := func(line, endLine int, dst string, prefix string) error {
		free, err := vars.anyValues(dst, clause.And{})
		if err != nil || len(free) == 0 {
			return err
		}
		if endLine != 0 && endLine != line {
			return fmt.Errorf("line %d: the edge to %s writes no post, and its label goes on past its line: write its post by hand", line, dst)
		}
		written, err := rendering.WriteClause(g, clause.And{Conjuncts: free}, core.RolePost)
		if err != nil {
			return fmt.Errorf("line %d: %w", line, err)
		}
		text, err := clause.Print(written)
		if err != nil {
			return fmt.Errorf("line %d: %w", line, err)
		}
		start, err := csdf.Offset(source, cst.Pos{Line: line, Col: 1})
		if err != nil {
			return err
		}
		end := lineEnd(source, start)
		// The spaces ending the line are replaced, a CR kept.
		rest := strings.TrimSuffix(source[start:end], "\r")
		at := start + len(strings.TrimRight(rest, " \t"))
		edits = append(edits, edit{start: at, end: start + len(rest), text: prefix + text, marks: true})
		return nil
	}
	var walk func(body []cst.Element) error
	walk = func(body []cst.Element) error {
		for _, e := range body {
			var err error
			switch e := e.(type) {
			case *cst.StartEdgeSyntax:
				if !written(e.Post()) {
					prefix := " : "
					if e.WritesPostSeparator() {
						prefix = " "
					}
					err = add(e.Line, e.EndLine, e.Dst, prefix)
				}
			case *cst.EdgeSyntax:
				if !written(e.Post()) {
					prefix := " ; ; "
					switch {
					case e.WritesPostSeparator():
						prefix = " "
					case e.WritesGuardSeparator():
						prefix = " ; "
					}
					err = add(e.Line, e.EndLine, e.Dst, prefix)
				}
			case *cst.StateSyntax:
				err = walk(e.Body)
			}
			if err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(body); err != nil {
		return nil, err
	}
	return edits, nil
}

// written says whether c is a clause written with some text, not left out
// or left empty.
func written(c *cst.ClauseSyntax) bool {
	return c != nil && strings.TrimSpace(c.Text) != ""
}
