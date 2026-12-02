package spec

import (
	"errors"
	"sync"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/value"
)

// Types gives the values of the type of TYPES it is given the name of, or
// the Error saying why it cannot.
type Types func(name string) (*value.Value, *Error)

var (
	typesMu sync.Mutex
	types   Types
	// listed are the values TypeValues gave of each type, so that a type
	// is listed once, when first asked for.
	listed map[string]*value.Value
)

// ErrTypesGiven is UseTypes called again in a process that was given its
// types.
var ErrTypesGiven = errors.New("spec.UseTypes: the types of TYPES are given once per process")

// UseTypes makes TypeValues read the types of TYPES by t, once per
// process: a process walks one checks module (docs/GO_GLUE.md,
// TypeValues). The checker calls it before it calls any atom or function
// of the definitions, which cannot import the checks module. A second
// call is ErrTypesGiven.
func UseTypes(t Types) error {
	typesMu.Lock()
	defer typesMu.Unlock()
	if types != nil {
		return ErrTypesGiven
	}
	types, listed = t, map[string]*value.Value{}
	return nil
}

// TypeValues is type_values("T") of csdfbmc.python_glue: the tuple of the
// values of the type name of TYPES, as the checker enumerates them (its
// sample, where TYPES gives one; docs/NEXT_STATE_FUNCTIONS.md). It raises
// what the types given raise of name, and a ValueError when none are
// given. The types given list a type when it is first asked for, once.
func TypeValues(name string) *value.Value {
	typesMu.Lock()
	defer typesMu.Unlock()
	if types == nil {
		throw(ValueError, "TypeValues(%q): no types of TYPES are given; the checker gives them before it calls a function of the definitions", name)
	}
	if vs, ok := listed[name]; ok {
		return vs
	}
	vs, err := types(name)
	if err != nil {
		panic(err)
	}
	listed[name] = vs
	return vs
}
