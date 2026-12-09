package rendering

import (
	"encoding/json"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
)

// AtomOf is the atom an atom form holds, ok false for a form of no atom;
// an atom form holding no atom is an error.
func AtomOf(form forms.Form) (clause.AtomWire, bool, error) {
	inner, ok := form[string(forms.Atom)]
	if !ok {
		return clause.AtomWire{}, false, nil
	}
	data, err := json.Marshal(inner)
	if err != nil {
		return clause.AtomWire{}, false, err
	}
	var w clause.AtomWire
	if err := json.Unmarshal(data, &w); err != nil {
		return clause.AtomWire{}, false, fmt.Errorf("an atom form holds an atom, not %v: %w", inner, err)
	}
	return w, true, nil
}

// ConjunctAtoms is the conjuncts of form, a form lifted of an atom in the
// role with the primed (forms.ConjunctsOf), each an atom as the glue whose
// render is given writes it: an inner atom as it is, any other rendered
// (docs/NO_BUILTIN_SYNTAX.md, Requests).
func ConjunctAtoms(render func(forms.Form, core.Role, []bool) (clause.AtomWire, error), form forms.Form, role core.Role, primed []bool) ([]clause.AtomWire, error) {
	fs, err := forms.ConjunctsOf(form)
	if err != nil {
		return nil, err
	}
	out := make([]clause.AtomWire, len(fs))
	for i, f := range fs {
		w, ok, err := AtomOf(f)
		if err != nil {
			return nil, err
		}
		if !ok {
			if w, err = render(f, role, primed); err != nil {
				return nil, err
			}
		}
		out[i] = w
	}
	return out, nil
}
