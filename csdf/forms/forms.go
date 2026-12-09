// Package forms is the FORM of the rendering protocol as Go reads it
// (docs/NO_BUILTIN_SYNTAX.md, Requests): a JSON object of one key, the
// construct's name, whose value is its arguments.
package forms

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
)

// Form is a FORM of render and lift, as encoding/json decodes it with
// UseNumber: an object of one key. A lift gives the indices of arguments
// as int, a literal's numbers as json.Number, an atom as {"text":
// []string, "holes": []int, "primed": []bool}; a render reads those and
// what encoding/json decodes too.
type Form = map[string]any

// OnlyKey is the one key of form, a form or a term, and the value under
// it; any other value is an error.
func OnlyKey(form any) (string, any, error) {
	obj, ok := form.(map[string]any)
	if !ok || len(obj) != 1 {
		return "", nil, fmt.Errorf("a form or a term is an object of one key, not %v", form)
	}
	for k, v := range obj {
		return k, v, nil
	}
	panic("unreachable")
}

// Equal says whether the forms a and b are the same JSON; a form that is
// no JSON is an error.
func Equal(a, b any) (bool, error) {
	na, err := normal(a)
	if err != nil {
		return false, fmt.Errorf("forms.Equal: %w", err)
	}
	nb, err := normal(b)
	if err != nil {
		return false, fmt.Errorf("forms.Equal: %w", err)
	}
	return reflect.DeepEqual(na, nb), nil
}

// normal is x as JSON decodes it with UseNumber.
func normal(x any) (any, error) {
	data, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var out any
	if err := d.Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}
