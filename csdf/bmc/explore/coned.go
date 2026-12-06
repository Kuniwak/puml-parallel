package explore

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// ConeAnnotation is the name of the annotation Coned writes
// (core.Diagram.Annotations): {"removed": [the variables it removed]}.
const ConeAnnotation = "csdfircone"

// coneAnnotation is the annotation Coned writes.
type coneAnnotation struct {
	Removed []string `json:"removed"`
}

// Coned is d without the state variables outside the cone of influence
// of checks (LeftOut), the pass csdfircone: each is removed from the
// states holding it, with the conjuncts of the posts giving it a value,
// an equality of it after the step to a term, a frame or an update of
// it, and the annotation ConeAnnotation lists them, in order. An
// equality gives one value, so the steps a post allows are those it
// allowed; any other conjunct giving a removed variable could allow none,
// and is refused, as a property reading any name is. d is not changed.
func Coned(d *core.Diagram, checks glue.Checks) (*core.Diagram, error) {
	m, err := LoadDiagram(d)
	if err != nil {
		return nil, fmt.Errorf("explore.Coned: %w", err)
	}
	removed, err := leftOut(m, checks)
	if err != nil {
		return nil, fmt.Errorf("explore.Coned: %w", err)
	}
	gone := setOf(removed)
	out := *d
	out.Vars = make(map[string][]string, len(d.Vars))
	for s, vs := range d.Vars {
		out.Vars[s] = slices.DeleteFunc(slices.Clone(vs), func(v string) bool { return gone[v] })
	}
	out.Types = maps.Clone(d.Types)
	for _, v := range removed {
		delete(out.Types, v)
	}
	if out.InitPost, err = withoutGiving(d.InitPost, gone, "the start edge"); err != nil {
		return nil, fmt.Errorf("explore.Coned: %w", err)
	}
	out.Edges = slices.Clone(d.Edges)
	for i := range out.Edges {
		e := &out.Edges[i]
		if e.Post, err = withoutGiving(e.Post, gone, fmt.Sprintf("%s --> %s : %s", e.Src, e.Dst, e.Event.Label())); err != nil {
			return nil, fmt.Errorf("explore.Coned: %w", err)
		}
	}
	annotation, err := json.Marshal(coneAnnotation{Removed: append([]string{}, removed...)})
	if err != nil {
		return nil, fmt.Errorf("explore.Coned: %w", err)
	}
	out.Annotations = maps.Clone(d.Annotations)
	if out.Annotations == nil {
		out.Annotations = map[string]json.RawMessage{}
	}
	out.Annotations[ConeAnnotation] = annotation
	return &out, nil
}

// withoutGiving is post without its conjuncts giving a variable of gone a
// value, each an equality to a term, a frame or an update of it; another
// conjunct giving one is refused, where naming the post.
func withoutGiving(post clause.And, gone map[string]bool, where string) (clause.And, error) {
	var kept []clause.Formula
	for _, c := range post.Conjuncts {
		x, ok := givenOne(c)
		if ok && gone[x] {
			continue
		}
		for _, n := range clause.PrimedNames(clause.And{Conjuncts: []clause.Formula{c}}) {
			if gone[n] {
				text, _ := clause.Print(clause.And{Conjuncts: []clause.Formula{c}})
				return clause.And{}, fmt.Errorf("%s: %s gives %s', outside the cone of influence, by something other than an equality, a frame or an update, which may allow no step; removing it would allow one", where, text, n)
			}
		}
		kept = append(kept, c)
	}
	return clause.And{Conjuncts: kept}, nil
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
