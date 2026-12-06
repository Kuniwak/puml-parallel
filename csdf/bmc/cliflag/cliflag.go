// Package cliflag is the flags csdfirbmc's command lines share: those of
// csdfirbmc go (csdf/bmc/gocheck) and of the Go driver of emitted models
// (csdf/bmc/godriver).
package cliflag

import (
	"fmt"
	"strings"
)

// Env is csdfirbmc's --env NAME=true|false, repeatable, as a flag.Value
// filling the map: the truth value of each function of the environment
// it names.
type Env map[string]bool

func (e Env) String() string { return "" }

func (e Env) Set(s string) error {
	name, b, ok := strings.Cut(s, "=")
	if !ok || name == "" || (b != "true" && b != "false") {
		return fmt.Errorf("%q is not NAME=true|false", s)
	}
	e[name] = b == "true"
	return nil
}
