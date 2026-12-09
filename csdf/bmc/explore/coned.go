package explore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// ConeAnnotation is the name of the annotation Coned writes
// (core.Diagram.Annotations): {"removed": [the variables it removed]}.
const ConeAnnotation = "csdfircone"

// Coned is the diagram's JSON raw, as csdfpromote -format json prints it,
// without the state variables outside the cone of influence of checks
// (LeftOut), the pass csdfircone: each is removed from the states holding
// it, with the conjuncts of the posts giving it a value, an equality of
// it after the step to a term, a frame or an update of it, and the
// annotation ConeAnnotation lists them, in order. Every other part of
// raw, a key this release does not read among them, is written as it is
// read. An equality gives one value, so the steps a post allows are those
// it allowed; any other conjunct giving a removed variable could allow
// none, and is refused, as a property reading any name is.
func Coned(raw []byte, checks glue.Checks) ([]byte, error) {
	out, err := coned(raw, checks)
	if err != nil {
		return nil, fmt.Errorf("explore.Coned: %w", err)
	}
	return out, nil
}

func coned(raw []byte, checks glue.Checks) ([]byte, error) {
	var doc core.DiagramDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	d, err := doc.Diagram()
	if err != nil {
		return nil, err
	}
	m, err := LoadDiagram(d)
	if err != nil {
		return nil, err
	}
	removed, err := leftOut(m, checks)
	if err != nil {
		return nil, err
	}
	gone := setOf(removed)
	dropInit, err := dropped(d.InitPost, gone, "the start edge")
	if err != nil {
		return nil, err
	}
	dropEdges := make([][]int, len(d.Edges))
	for i, e := range d.Edges {
		if dropEdges[i], err = dropped(e.Post, gone, fmt.Sprintf("%s --> %s : %s", e.Src, e.Dst, e.Event.Label())); err != nil {
			return nil, err
		}
	}
	var tree map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&tree); err != nil {
		return nil, err
	}
	if err := removeVars(tree, gone); err != nil {
		return nil, err
	}
	if tree["init_post"], err = without(tree["init_post"], dropInit); err != nil {
		return nil, err
	}
	edges, ok := tree["edges"].([]any)
	if !ok || len(edges) != len(dropEdges) {
		return nil, errors.New("the edges are not a list of the edges read")
	}
	for i, e := range edges {
		edge, ok := e.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("the edge %d is not an object", i)
		}
		if edge["post"], err = without(edge["post"], dropEdges[i]); err != nil {
			return nil, err
		}
	}
	return annotated(tree, ConeAnnotation, map[string]any{"removed": append([]string{}, removed...)})
}

// annotated is the JSON of the diagram tree with the annotation of the
// pass named pass, body, written among its annotations, any other kept.
func annotated(tree map[string]any, pass string, body any) ([]byte, error) {
	annotations := map[string]any{}
	if a, ok := tree["annotations"]; ok {
		if annotations, ok = a.(map[string]any); !ok {
			return nil, errors.New("the annotations are not an object")
		}
	}
	annotations[pass] = body
	tree["annotations"] = annotations
	return json.Marshal(tree)
}

// removeVars removes the variables of gone from the vars of each state of
// the diagram tree, refusing a variable that is not an object with a name.
func removeVars(tree map[string]any, gone map[string]bool) error {
	vars, ok := tree["vars"].(map[string]any)
	if !ok {
		return errors.New("the vars are not an object")
	}
	for s, vs := range vars {
		list, ok := vs.([]any)
		if !ok {
			return fmt.Errorf("the vars of %s are not a list", s)
		}
		kept := []any{}
		for _, v := range list {
			doc, ok := v.(map[string]any)
			name, named := doc["name"].(string)
			if !ok || !named {
				return fmt.Errorf("a variable of %s is not an object with a name", s)
			}
			if !gone[name] {
				kept = append(kept, v)
			}
		}
		vars[s] = kept
	}
	return nil
}

// without is the list post without the elements at the places drop.
func without(post any, drop []int) (any, error) {
	list, ok := post.([]any)
	if !ok {
		return nil, errors.New("a post is not a list")
	}
	out := []any{}
	for i, c := range list {
		if !slices.Contains(drop, i) {
			out = append(out, c)
		}
	}
	return out, nil
}

// dropped are the places of the conjuncts of post giving a variable of
// gone a value, each an equality to a term, a frame or an update of it;
// another conjunct giving one is refused, where naming the post.
func dropped(post clause.And, gone map[string]bool, where string) ([]int, error) {
	var out []int
	for i, c := range post.Conjuncts {
		if x, ok := givenOne(c); ok && gone[x] {
			out = append(out, i)
			continue
		}
		one := clause.And{Conjuncts: []clause.Formula{c}}
		for _, n := range clause.PrimedNames(one) {
			if gone[n] {
				text, err := clause.Print(one)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", where, err)
				}
				return nil, fmt.Errorf("%s: %s gives %s', outside the cone of influence, by something other than an equality, a frame or an update, which may allow no step; removing it would allow one", where, text, n)
			}
		}
	}
	return out, nil
}

// givenOne is x when c gives the variable x one value after the step and
// reads nothing else after it: x' = t or t = x' (an equality), @frame(x',
// …) or @update(x', …).
func givenOne(c clause.Formula) (string, bool) {
	b, ok := c.(clause.Builtin)
	if !ok {
		return "", false
	}
	var after clause.Term
	var rest []clause.Term
	switch b.Op {
	case clause.OpEq:
		for i := range 2 {
			if f, ok := b.Args[i].(clause.Free); ok && f.Primed {
				after, rest = f, []clause.Term{b.Args[1-i]}
				break
			}
		}
	case clause.OpFrame, clause.OpUpdate:
		after, rest = b.Args[0], b.Args[1:]
	}
	f, ok := after.(clause.Free)
	if !ok || !f.Primed {
		return "", false
	}
	for _, v := range clause.FreeVarsOfTerms(rest) {
		if v.Primed {
			return "", false
		}
	}
	return f.Name, true
}
