// Package cliflag is how the Go command lines read csdfirbmc's arguments:
// its flags among the positional arguments (ParseInterspersed), as
// csdfirbmc go next (csdf/bmc/gocheck) and the Go driver of emitted models
// (csdf/bmc/godriver) take them, and the options of each Go driver, refusing by name
// every option of csdfirbmc it does not take (ParseCheck, ParseWitness).
package cliflag

import (
	"flag"
)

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
