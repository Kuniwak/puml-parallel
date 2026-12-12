// Package spec is what an atom, a definition or a checks module of the Go
// glue (docs/glues/go.md) is written with: the operations Python gives a
// clause of csdfbmc.python_glue, as functions over the checker's values
// (csdf/bmc/value).
//
// Values keep their kinds: 1, true and 1.0 are three values, and a key a
// map does not have is a KeyError, apart from a key whose value is null. A
// function that cannot give a value panics with an *Error, a KeyError, a
// TypeError or a ValueError, as Python raises KeyError, TypeError and
// ValueError; Catch, deferred, gives it back as an error.
//
// A collection is a map (iterated by its keys), an instance of a family (by
// the keys of its fields), a set, a tuple or a string (by its characters).
// What makes a sequence gives a tuple, so that it is a value like any
// other.
package spec
