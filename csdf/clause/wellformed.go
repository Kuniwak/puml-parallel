package clause

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// WellFormed reports, as an error, what keeps f from being a clause the
// surface syntax can write: a name that is no identifier, an empty atom or
// text, an ∃ with no body, a builtin outside its table, or an index no
// binder binds. Print prints only well-formed formulas.
func WellFormed(f Formula) error {
	if err := wellFormed(f); err != nil {
		return fmt.Errorf("clause.WellFormed: %w", err)
	}
	return LocallyClosed(f)
}

func wellFormed(f Formula) error {
	switch f := f.(type) {
	case And:
		for _, c := range f.Conjuncts {
			if err := wellFormed(c); err != nil {
				return err
			}
		}
		return nil
	case Exists:
		if f.Hint != "" {
			if err := ident.Check(f.Hint); err != nil {
				return fmt.Errorf("the hint of an ∃: %w", err)
			}
		}
		if _, err := types.Parse(f.Type); err != nil {
			return fmt.Errorf("the type of the ∃ %s: %w", f.Hint, err)
		}
		if len(f.Body.Conjuncts) == 0 {
			return fmt.Errorf("the ∃ %s has an empty body", f.Hint)
		}
		return wellFormed(f.Body)
	case Atom:
		if len(f.Parts) == 0 {
			return fmt.Errorf("an empty atom")
		}
		for _, p := range f.Parts {
			switch p := p.(type) {
			case Text:
				if p == "" {
					return fmt.Errorf("empty text in an atom")
				}
			case Hole:
				if err := wellFormedTerm(p.Term); err != nil {
					return err
				}
			}
		}
		return nil
	case Builtin:
		return wellFormedBuiltin(f)
	case Apply:
		return wellFormedApply(f)
	case Promote:
		return wellFormedPromote(f)
	case AnyValue:
		if v, ok := f.Var.(Free); !ok || !v.Primed {
			return fmt.Errorf("an any_value of %#v, not a variable after the step", f.Var)
		}
		if _, err := types.Parse(f.Type); err != nil {
			return fmt.Errorf("the type of an any_value: %w", err)
		}
		return nil
	}
	return fmt.Errorf("an unknown formula %#v", f)
}

// bindable says whether an apply may bind a key to t: a variable, after
// the step or a sent field, or, as promotion writes it, the variable of an
// entry of a map after the step, m'[k].v (docs/NEXT_STATE_FUNCTIONS.md,
// Promotion).
func bindable(t Term) bool {
	switch t := t.(type) {
	case Free:
		return true
	case Field:
		i, ok := t.Of.(Index)
		if !ok {
			return false
		}
		m, ok := i.Map.(Free)
		return ok && m.Primed
	}
	return false
}

// wellFormedApply refuses an apply whose atom is not well formed or reads
// a primed hole, whose outputs are not distinct variables under distinct
// keys, whose hints name a variable that is not one before the
// step, or whose reads name a key it does not bind.
func wellFormedApply(f Apply) error {
	if err := wellFormed(f.Post); err != nil {
		return fmt.Errorf("the post of an apply: %w", err)
	}
	for _, t := range f.Post.Args() {
		if v, ok := t.(Free); ok && v.Primed {
			return fmt.Errorf("the post of an apply reads %s', a variable after the step", v.Name)
		}
	}
	keys := map[string]bool{}
	for _, o := range f.Out {
		if !bindable(o.Var) {
			return fmt.Errorf("an apply binds %#v to the key %q, not a variable after the step, a sent field or the variable of an entry of a map after the step", o.Var, o.Key)
		}
		if o.Key == "" || keys[o.Key] {
			return fmt.Errorf("an apply binds the key %q twice or empty", o.Key)
		}
		keys[o.Key] = true
	}
	var hinted []Term
	hinted = append(hinted, f.Unchanged...)
	for _, c := range f.Copies {
		hinted = append(hinted, c.To, c.From)
	}
	for _, t := range hinted {
		if v, ok := t.(Free); !ok || v.Primed {
			return fmt.Errorf("an apply hints %#v, not a variable before the step", t)
		}
	}
	for _, r := range f.Reads {
		if !keys[r.Key] {
			return fmt.Errorf("an apply declares the reads of the key %q, which it does not bind", r.Key)
		}
	}
	return nil
}

func wellFormedBuiltin(b Builtin) error {
	spec, ok := b.Op.Spec()
	if !ok {
		return fmt.Errorf("an unknown builtin @%s", b.Op)
	}
	if len(b.Args) < spec.Terms || (!spec.Variadic && len(b.Args) > spec.Terms) {
		return fmt.Errorf("@%s takes %d terms, not %d", b.Op, spec.Terms, len(b.Args))
	}
	if err := wellFormedInputs(b); err != nil {
		return err
	}
	if !spec.State && len(b.States) > 0 {
		return fmt.Errorf("@%s: the states %s, but it takes none", b.Op, strings.Join(b.States, ", "))
	}
	for _, s := range b.States {
		if err := ident.Check(s); err != nil {
			return fmt.Errorf("@%s: the state: %w", b.Op, err)
		}
	}
	if spec.State {
		if err := CheckStates(b.States); err != nil {
			return fmt.Errorf("@%s: %w", b.Op, err)
		}
	}
	for _, t := range b.Args {
		if err := wellFormedTerm(t); err != nil {
			return err
		}
	}
	return nil
}

// wellFormedInputs refuses an @inputs whose function is no name or that
// gives no field, and a function or inputs on another builtin.
func wellFormedInputs(b Builtin) error {
	if b.Op != OpInputs {
		if b.Function != "" || b.Inputs != 0 {
			return fmt.Errorf("@%s: the function %s, but it takes none", b.Op, b.Function)
		}
		return nil
	}
	if err := ident.Check(b.Function); err != nil {
		return fmt.Errorf("@%s: the function: %w", b.Op, err)
	}
	if b.Inputs < 0 || b.Inputs >= len(b.Args) {
		return fmt.Errorf("@%s of %s gives no field", b.Op, b.Function)
	}
	return nil
}

func wellFormedTerm(t Term) error {
	switch t.(type) {
	case Index, Field:
		switch Root(t).(type) {
		case Free, Bound:
		default:
			return fmt.Errorf("a path starts from a variable, not from %#v", Root(t))
		}
	}
	switch t := t.(type) {
	case Free:
		if err := ident.Check(t.Name); err != nil {
			return fmt.Errorf("the variable: %w", err)
		}
	case Lit:
		lit, err := ParseLiteral(t.Text)
		if err != nil {
			return err
		}
		if lit.Text != t.Text {
			return fmt.Errorf("the literal %s is not in its canonical form %s", t.Text, lit.Text)
		}
	case Bound:
		if t.Index < 0 {
			return fmt.Errorf("a negative index %d", t.Index)
		}
	case Index:
		if err := wellFormedTerm(t.Map); err != nil {
			return err
		}
		return wellFormedTerm(t.Key)
	case Field:
		if err := ident.Check(t.Name); err != nil {
			return fmt.Errorf("the field: %w", err)
		}
		return wellFormedTerm(t.Of)
	case App:
		if err := ident.Check(t.Fn); err != nil {
			return fmt.Errorf("the function: %w", err)
		}
		for _, a := range t.Args {
			if err := wellFormedTerm(a); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("an unknown term %#v", t)
	}
	return nil
}

// shaped reports, as an error, a formula, part or term of f that is none of
// the cases this package defines, nil included. The traversals panic on one,
// so every operation that takes a formula from outside checks this first.
func shaped(f Formula) error {
	switch f := f.(type) {
	case And:
		for _, c := range f.Conjuncts {
			if err := shaped(c); err != nil {
				return err
			}
		}
		return nil
	case Exists:
		return shaped(f.Body)
	case Atom:
		for _, p := range f.Parts {
			switch p := p.(type) {
			case Text:
			case Hole:
				if err := shapedTerm(p.Term); err != nil {
					return err
				}
			default:
				return fmt.Errorf("an unknown part %#v", p)
			}
		}
		return nil
	case Builtin:
		for _, t := range f.Args {
			if err := shapedTerm(t); err != nil {
				return err
			}
		}
		return nil
	case AnyValue:
		return shapedTerm(f.Var)
	case Apply:
		for _, t := range applyTerms(f) {
			if err := shapedTerm(t); err != nil {
				return err
			}
		}
		return shaped(f.Post)
	case Promote:
		for _, t := range []Term{f.Map, f.Key} {
			if err := shapedTerm(t); err != nil {
				return err
			}
		}
		return shaped(f.Body)
	}
	return fmt.Errorf("an unknown formula %#v", f)
}

func shapedTerm(t Term) error {
	switch t := t.(type) {
	case Free, Bound, Lit:
		return nil
	case Index:
		if err := shapedTerm(t.Map); err != nil {
			return err
		}
		return shapedTerm(t.Key)
	case Field:
		return shapedTerm(t.Of)
	case App:
		for _, a := range t.Args {
			if err := shapedTerm(a); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("an unknown term %#v", t)
}
