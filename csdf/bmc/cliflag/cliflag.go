// Package cliflag is how the Go command lines read csdfirbmc's arguments:
// its --env NAME=true|false, as csdfirbmc go (csdf/bmc/gocheck), the Go
// driver of emitted models (csdf/bmc/godriver) and the REPL family's -env
// (tools) take it, and its flags among the positional arguments
// (ParseInterspersed), and the options of each Go driver, refusing by name
// every option of csdfirbmc it does not take (ParseCheck, ParseWitness).
package cliflag

import (
	"flag"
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

// ParseInterspersed parses args by fs, the flags before, between and
// after the positional arguments, which it gives in order.
func ParseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return positional, nil
		}
		positional = append(positional, fs.Arg(0))
		args = fs.Args()[1:]
	}
}
