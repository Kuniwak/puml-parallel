// Package constructs holds the table of the constructs
// (docs/NO_BUILTIN_SYNTAX.md, Constructs) that every glue's markers read:
// each construct's name, the shapes of its arguments, the shape of the
// rest and how many at least, the keys of its FORM's object, whether a
// glue can evaluate it, its spelling in each glue, and its template phrase
// in each natural language (csdfbmc.nl_glue). The Python glue
// (csdfbmc.python_markers) reads constructs.json beside its package; the
// Go glue (csdf/bmc/gomarkers) reads JSON.
package constructs

import _ "embed"

// JSON is constructs.json.
//
//go:embed constructs.json
var JSON []byte
