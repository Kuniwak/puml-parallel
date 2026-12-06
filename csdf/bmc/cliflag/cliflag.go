// Package cliflag is csdfirbmc's --env NAME=true|false as the Go command
// lines take it: csdfirbmc go (csdf/bmc/gocheck), the Go driver of
// emitted models (csdf/bmc/godriver) and the REPL family's -env (tools).
package cliflag

import (
	"fmt"
	"strings"
)

// EnvUsage is the help text of --env.
const EnvUsage = "give the function NAME of the environment the value true or false (repeatable)"

// ParseBinding reads NAME=true or NAME=false as csdfirbmc reads --env: the
// name is everything before the last "=", and is not empty.
func ParseBinding(word string) (name string, value bool, err error) {
	i := strings.LastIndex(word, "=")
	if i <= 0 || (word[i+1:] != "true" && word[i+1:] != "false") {
		return "", false, fmt.Errorf("NAME=true or NAME=false expected, not %q", word)
	}
	return word[:i], word[i+1:] == "true", nil
}

// Env is --env, repeatable, as a flag.Value filling the map: the truth
// value of each function of the environment it names.
type Env map[string]bool

func (e Env) String() string { return "" }

func (e Env) Set(word string) error {
	name, value, err := ParseBinding(word)
	if err != nil {
		return err
	}
	e[name] = value
	return nil
}
