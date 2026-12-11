package clause

import (
	"fmt"
	"slices"
)

// PromoteOp names a term of promotion in next-state-func mode
// (docs/NEXT_STATE_FUNCTIONS.md, Next-state terms).
type PromoteOp string

const (
	// OpPromote is @promote(T | m, k, source, target): the instance k of
	// m steps by T from source to target.
	OpPromote PromoteOp = "promote"
	// OpCreate is @create(T | m, k, target): the instance k is inserted
	// into m at target, its variables by T.
	OpCreate PromoteOp = "create"
	// OpRemove is @remove(m, k, source): the instance k at source is
	// removed from m.
	OpRemove PromoteOp = "remove"
)

// Promote is a term of promotion in next-state-func mode: Body, T, the
// local next-state function, empty for a removal or for an omitted local
// post, which is the identity; Map and Key, the entry it writes; Source and
// Target, the local states of the edge promoted, "" where Op carries none.
// Locals are the local variable names the term binds in Body, read from
// and written to the entry by T's names. Only csdfpromote writes it, and a
// glue spells it (docs/NO_BUILTIN_SYNTAX.md, Constructs).
type Promote struct {
	Op             PromoteOp
	Body           And
	Map, Key       Term
	Source, Target string
	Locals         []string
}

func (Promote) isFormula() {}

// binds says whether p binds the variable v in its body.
func (p Promote) binds(v Term) bool {
	fv, ok := v.(Free)
	return ok && slices.Contains(p.Locals, fv.Name)
}

// mapPromote is p with its map, its key and every name of its body it does
// not bind mapped through leaf.
func mapPromote(p Promote, depth int, leaf func(v Term, depth int) Term) Promote {
	out := p
	out.Map, out.Key = MapTerm(p.Map, depth, leaf), MapTerm(p.Key, depth, leaf)
	out.Body = mapAnd(p.Body, depth, func(v Term, d int) Term {
		if p.binds(v) {
			return v
		}
		return leaf(v, d)
	})
	out.Locals = slices.Clone(p.Locals)
	return out
}

// wellFormedPromote refuses a promote naming no term, carrying a local state
// its op does not or missing one it does, or whose body is neither one
// well-formed apply, the atom written that the reader makes one, nor empty
// where an omitted post may stand; a removal has no body.
func wellFormedPromote(p Promote) error {
	var source, target, body bool // what the op carries
	switch p.Op {
	case OpPromote:
		source, target, body = true, true, true
	case OpCreate:
		target, body = true, true
	case OpRemove:
		source = true
	default:
		return fmt.Errorf("a promote of the op %q, which names no term", p.Op)
	}
	if (p.Source != "") != source || (p.Target != "") != target {
		return fmt.Errorf("a %s carrying the source %q and the target %q", p.Op, p.Source, p.Target)
	}
	switch n := len(p.Body.Conjuncts); {
	case n == 0:
		return nil
	case !body:
		return fmt.Errorf("a %s with a body", p.Op)
	case n > 1:
		return fmt.Errorf("a %s whose body is %d conjuncts, not one apply", p.Op, n)
	}
	switch b := p.Body.Conjuncts[0].(type) {
	case Apply:
		return wellFormedApply(b)
	case Atom:
		return wellFormed(b)
	}
	return fmt.Errorf("a %s whose body is %#v, neither the atom written nor the apply it is", p.Op, p.Body.Conjuncts[0])
}

// Written is p as a glue reads it back: its body the atom of its apply,
// binding nothing, the reader of a promotion rebuilding the rest
// (docs/NEXT_STATE_FUNCTIONS.md, Promotion).
func (p Promote) Written() Promote {
	out := p
	out.Locals = nil
	out.Body = And{}
	for _, c := range p.Body.Conjuncts {
		if a, ok := c.(Apply); ok {
			c = a.Post
		}
		out.Body.Conjuncts = append(out.Body.Conjuncts, c)
	}
	return out
}

// Written is f with each next-state term as a glue reads it back
// (Promote.Written).
func Written(f And) And {
	out := And{}
	for _, c := range f.Conjuncts {
		if p, ok := c.(Promote); ok {
			c = p.Written()
		}
		out.Conjuncts = append(out.Conjuncts, c)
	}
	return out
}

// OnePromote is the next-state term post is, when post is that one term
// and nothing else.
func OnePromote(post And) (Promote, bool) {
	if len(post.Conjuncts) != 1 {
		return Promote{}, false
	}
	t, ok := post.Conjuncts[0].(Promote)
	return t, ok
}

// PromoteOps are the ops of the next-state terms of promotion, in the order
// the table of the constructs gives them.
var PromoteOps = []PromoteOp{OpPromote, OpCreate, OpRemove}

// Valid says whether op names a next-state term of promotion.
func (op PromoteOp) Valid() bool { return slices.Contains(PromoteOps, op) }
