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

// Key is the one key of a form or a term: the name of a construct, or one
// of the keys below.
type Key string

// The keys of the forms and the terms that are no construct of the table
// (csdfbmc/constructs), and of the two constructs a term may be.
const (
	// And is the form of a conjunction, its value the forms it conjoins.
	And Key = "and"
	// Atom is the form of an atom the markers do not read.
	Atom Key = "atom"
	// Arg is the term of an argument, its value the argument's index.
	Arg Key = "arg"
	// Value is the term of a literal, its value the literal.
	Value Key = "value"
	// Term is the term of an atom the markers do not read.
	Term Key = "term"
	// Index is the term reading a map at a key.
	Index Key = "index"
	// Field is the term reading a field of a record.
	Field Key = "field"
)

// Of is the form or the term of the one key k, whose value is v.
func Of(k Key, v any) Form { return Form{string(k): v} }

// OnlyKey is the one key of form, a form or a term, and the value under
// it; any other value is an error.
func OnlyKey(form any) (Key, any, error) {
	obj, ok := form.(map[string]any)
	if !ok || len(obj) != 1 {
		return "", nil, fmt.Errorf("a form or a term is an object of one key, not %v", form)
	}
	for k, v := range obj {
		return Key(k), v, nil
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

// ConjunctsOf is the top-level conjuncts of form, those of a nested and in
// their place; a form that is no and is its one conjunct
// (docs/NO_BUILTIN_SYNTAX.md, Requests). An and whose value is no list of
// forms is an error.
func ConjunctsOf(form Form) ([]Form, error) {
	operands, ok := form[string(And)]
	if !ok {
		return []Form{form}, nil
	}
	list, ok := operands.([]any)
	if !ok {
		return nil, fmt.Errorf("an and conjoins a list of forms, not %v", operands)
	}
	var out []Form
	for _, o := range list {
		f, ok := o.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("an and conjoins forms, not %v", o)
		}
		cs, err := ConjunctsOf(f)
		if err != nil {
			return nil, err
		}
		out = append(out, cs...)
	}
	return out, nil
}
