package pyprotocol

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

// LiftAnswer is the answer to lift of a FORM lifted, nil for an atom kept
// opaque: with its conjuncts (docs/NO_BUILTIN_SYNTAX.md, Requests), each
// an ATOM as the glue writes it, an inner atom as it is and any other
// conjunct by render (csdfbmc.protocol.lift_answer).
func LiftAnswer(lifted any, render func(form any) (any, error)) (*pyvalue.Object, error) {
	if lifted == nil {
		return pyvalue.Obj("lifted", nil), nil
	}
	conjuncts := pyvalue.List{}
	for _, f := range ConjunctsOf(lifted) {
		if o, ok := f.(*pyvalue.Object); ok {
			if atom, ok := o.Get(string(forms.Atom)); ok {
				conjuncts = append(conjuncts, atom)
				continue
			}
		}
		atom, err := render(f)
		if err != nil {
			return nil, err
		}
		conjuncts = append(conjuncts, atom)
	}
	return pyvalue.Obj("lifted", lifted, "conjuncts", conjuncts), nil
}

// ConjunctsOf is the top-level conjuncts of a FORM, those of a nested and
// in their place; a FORM that is no and is its one conjunct
// (csdfbmc.protocol.conjuncts_of). A FORM is an object, and the operand
// of its and a list, as a glue's lift makes them.
func ConjunctsOf(form any) []any {
	and, ok := form.(*pyvalue.Object).Get(string(forms.And))
	if !ok {
		return []any{form}
	}
	var out []any
	for _, f := range and.(pyvalue.List) {
		out = append(out, ConjunctsOf(f)...)
	}
	return out
}
