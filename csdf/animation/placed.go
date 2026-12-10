package animation

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Placed is err, values refused for p's target, with the conjunct false of
// them (RefusedValuesError.False) named by its place as d shows it
// (docs/NO_BUILTIN_SYNTAX.md, Display): the guard or the post and its
// index, from 1, among the lines of that clause, quoted as its line shows
// it (guard_conjunct_false, post_conjunct_false); a conjunct shown on the kept row by the variable it
// keeps (kept_changed). Any other err is err as it is; a conjunct d shows
// on no line, which d and p of one diagram never have, is an error that is
// no refusal.
func (d *Display) Placed(p Pending, err error) error {
	var refused *RefusedValuesError
	if !errors.As(err, &refused) || refused.False == nil {
		return err
	}
	f := refused.False.Formula
	guard, frame := d.PendingConjuncts(p)
	conjuncts := guard
	if refused.False.Role == core.RolePost {
		if b, ok := f.(clause.Builtin); ok && b.Op == clause.OpEq && keeps(b.Args[0], b.Args[1]) {
			name := b.Args[0].(clause.Free).Name
			return &RefusedValuesError{
				Reason: fmt.Sprintf("the post keeps %s, which these values change", name),
				Code:   "kept_changed",
				Args:   map[string]string{"variable": name},
				False:  refused.False,
			}
		}
		conjuncts = frame.Rest
	}
	for i, c := range conjuncts {
		for _, r := range clause.Flat(c.Read) {
			if !reflect.DeepEqual(r, f) {
				continue
			}
			index, line := strconv.Itoa(i+1), ClauseText(c.Shown)
			return &RefusedValuesError{
				Reason: fmt.Sprintf("conjunct %s of the %s does not hold of these values: %s", index, refused.False.Role, line),
				Code:   string(refused.False.Role) + "_conjunct_false",
				Args:   map[string]string{"clause": string(refused.False.Role), "index": index, "conjunct": line},
				False:  refused.False,
			}
		}
	}
	return fmt.Errorf("animation.Display.Placed: no line of the %s shows the conjunct false: %v", refused.False.Role, err)
}

// PendingConjuncts are the guard's conjuncts, with the formulas each reads,
// and the post's frame of the edge p follows, as Pending gives their lines.
func (d *Display) PendingConjuncts(p Pending) ([]core.Conjunct, Frame) {
	if p.Prev == nil {
		return nil, d.InitPost
	}
	edge := d.Edge(p.Prev.ID, p.Edge)
	return edge.Guard, edge.PostFrame
}

// EnterValues is s.EnterValues of encoded, values refused named by the
// place d shows the conjunct false of them at (Placed): what every display
// tool enters values by.
func (d *Display) EnterValues(s *Session, encoded string) (State, error) {
	p := s.Pending()
	state, err := s.EnterValues(encoded)
	return state, d.Placed(p, err)
}
