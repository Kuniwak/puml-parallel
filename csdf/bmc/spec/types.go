package spec

import (
	"errors"
	"sync"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
)

// Types gives the values of the type of TYPES it is given the name of, or
// the Error saying why it cannot.
type Types func(name string) (*value.Value, error)

var (
	typesMu sync.RWMutex
	types   Types
)

// UseTypes makes TypeValues read the types of TYPES by t, and gives back
// the function that makes it read them as it did before. The checker calls
// it with the types of the checks module before it calls any atom or
// function of the definitions, which cannot import the checks module.
func UseTypes(t Types) (restore func()) {
	typesMu.Lock()
	defer typesMu.Unlock()
	before := types
	types = t
	return func() {
		typesMu.Lock()
		defer typesMu.Unlock()
		types = before
	}
}

// TypeValues is type_values("T") of csdfbmc.python_glue: the tuple of the
// values of the type name of TYPES, as the checker enumerates them (its
// sample, where TYPES gives one; docs/NEXT_STATE_FUNCTIONS.md). A type
// TYPES has not is a KeyError; one whose values are not listed, an
// on_demand_record, a TypeError; a call before the checker gave the types
// a ValueError.
func TypeValues(name string) *value.Value {
	typesMu.RLock()
	t := types
	typesMu.RUnlock()
	if t == nil {
		throw(ValueError, "TypeValues(%q): no types of TYPES are given; the checker gives them before it calls a function of the definitions", name)
	}
	vs, err := t(name)
	if err != nil {
		var e *Error
		if errors.As(err, &e) {
			panic(e)
		}
		throw(ValueError, "TypeValues(%q): %v", name, err)
	}
	return vs
}
