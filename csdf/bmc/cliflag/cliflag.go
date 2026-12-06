// Package cliflag is csdfirbmc's --env NAME=true|false as the Go command
// lines take it: csdfirbmc go (csdf/bmc/gocheck), the Go driver of
// emitted models (csdf/bmc/godriver) and the REPL family's -env (tools).
package cliflag

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// EnvUsage is the help text of --env, as csdfirbmc's (csdfbmc/cli.py).
const EnvUsage = "give the function of the environment NAME, which the checks module's ENVIRONMENT declares, the value true or false (repeatable)"

// ParseBinding reads word, given to the flag flagName (such as --env), as
// csdfirbmc reads --env: NAME=true or NAME=false, the name everything
// before the last "=" and not empty; its error is csdfirbmc's.
func ParseBinding(flagName, word string) (name string, v bool, err error) {
	i := strings.LastIndex(word, "=")
	if i <= 0 || (word[i+1:] != "true" && word[i+1:] != "false") {
		return "", false, fmt.Errorf("%s expects NAME=true or NAME=false, not %s", flagName, value.PythonQuote(word))
	}
	return word[:i], word[i+1:] == "true", nil
}

// Env is --env, repeatable, as a flag.Value filling the map: the truth
// value of each function of the environment it names, the last given of
// a name winning, as in csdfirbmc.
type Env map[string]bool

func (e Env) String() string { return "" }

func (e Env) Set(word string) error {
	name, v, err := ParseBinding("--env", word)
	if err != nil {
		return err
	}
	e[name] = v
	return nil
}
