package spec

import (
	"errors"
	"fmt"
)

// Kind is the kind of an Error.
type Kind uint8

const (
	// KeyError is a read of an entry a map does not have, or of a field an
	// instance does not have, which stops the check: unlike the Missing of a
	// clause (docs/CLAUSE_DESIGN.md), it does not make anything false.
	KeyError Kind = iota
	// TypeError is an operation on a value of a kind it does not read.
	TypeError
	// ValueError is an operation on a value of the right kind that it is
	// not defined for: a division by zero, an index out of range, the
	// minimum of nothing, a float that is no value.
	ValueError
)

var kindNames = [...]string{KeyError: "KeyError", TypeError: "TypeError", ValueError: "ValueError"}

// String is the name of the kind k.
func (k Kind) String() string { return kindNames[k] }

// KindNamed is the kind of the name String gives; ok is false of a name
// of no kind.
func KindNamed(name string) (k Kind, ok bool) {
	for k, n := range kindNames {
		if n == name {
			return Kind(k), true
		}
	}
	return 0, false
}

// Error is what a function of this package panics with when it cannot
// give a value: its kind and what went wrong.
type Error struct {
	Kind Kind
	Msg  string
}

func (e *Error) Error() string { return e.Kind.String() + ": " + e.Msg }

// throw panics with the Error of kind k and the message format makes of
// args.
func throw(k Kind, format string, args ...any) {
	panic(&Error{Kind: k, Msg: fmt.Sprintf(format, args...)})
}

// Catch, deferred, turns a panic with an Error into *err and leaves any
// other panic to go on: a function that calls this package gives back what
// it raised as an error.
func Catch(err *error) {
	r := recover()
	if r == nil {
		return
	}
	var e *Error
	if re, ok := r.(error); ok && errors.As(re, &e) {
		*err = e
		return
	}
	panic(r)
}

// CatchAll, deferred, turns any panic into *err, an error saying where it
// happened and what panicked: the compiled adapter of an atom calls the
// atom so, where naming the atom and its source position. An Error stays
// an Error underneath (IsKind).
func CatchAll(err *error, where string) {
	r := recover()
	if r == nil {
		return
	}
	if re, ok := r.(error); ok {
		*err = fmt.Errorf("%s: %w", where, re)
		return
	}
	*err = fmt.Errorf("%s: %v", where, r)
}

// IsKind says whether err is an Error of kind k.
func IsKind(err error, k Kind) bool {
	var e *Error
	return errors.As(err, &e) && e.Kind == k
}
