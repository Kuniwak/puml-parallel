package core

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// Identity is the variables the post of e keeps as the identity when d's
// posts are next-state functions and e omits its post
// (docs/NEXT_STATE_FUNCTIONS.md, An omitted post): those of e's target, in
// the order it declares them; none when d's posts are predicates or e
// writes its post. Such an edge is refused, naming it, when its target
// holds a variable its source does not, to which the identity gives no
// value, and when its event sends a field naming no state variable, which
// the identity does not give.
func (d *Diagram) Identity(e Edge) ([]string, error) {
	return Identity(d.PostMode, d.Vars, e)
}

// Identity is Diagram.Identity of an edge e of a diagram in the post mode
// mode whose states hold vars.
func Identity(mode PostMode, vars map[string][]string, e Edge) ([]string, error) {
	if mode != PostModeNextStateFunc || len(e.Post.Conjuncts) > 0 {
		return nil, nil
	}
	src, dst := vars[e.Src], vars[e.Dst]
	var missing []string
	for _, v := range dst {
		if !slices.Contains(src, v) {
			missing = append(missing, v)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("%s: an omitted post keeps the variables of the target, and %s holds %s, which %s does not", e.Name(), e.Dst, strings.Join(missing, ", "), e.Src)
	}
	for _, f := range e.Event.Fields {
		if f.Send && !slices.Contains(src, f.Name) && !slices.Contains(dst, f.Name) {
			return nil, fmt.Errorf("%s: an omitted post gives no sent field, and %s names no state variable", e.Name(), f.Name)
		}
	}
	return dst, nil
}

// CheckInitPost refuses, when d's posts are next-state functions, a start
// edge omitting its post to a state holding a variable: there is no state
// before the start for an identity to keep (docs/NEXT_STATE_FUNCTIONS.md,
// An omitted post).
func (d *Diagram) CheckInitPost() error {
	return CheckInitPost(d.PostMode, d.Vars, d.Init, d.InitPost)
}

// CheckInitPost is Diagram.CheckInitPost of a diagram in the post mode
// mode whose states hold vars, started in init by post.
func CheckInitPost(mode PostMode, vars map[string][]string, init string, post clause.And) error {
	if mode != PostModeNextStateFunc || len(post.Conjuncts) > 0 || len(vars[init]) == 0 {
		return nil
	}
	return fmt.Errorf("the start edge to %s: an omitted post keeps nothing at the start, and %s holds %s", init, init, strings.Join(vars[init], ", "))
}
