package tools

import (
	"errors"
	"flag"
	"fmt"
	"github.com/Kuniwak/puml-parallel/v14/cli"
)

// DefsOptions are the options of a glue command (docs/GLUE_COMMANDS.md):
// the common options, DEFS, the paths given, and whether it is asked to
// print the name of the file of its convention.
type DefsOptions struct {
	Common     *CommonOptions
	DEFS       []string
	Convention bool
}

// CommonOptions returns the parsed common options.
func (o *DefsOptions) CommonOptions() *CommonOptions { return o.Common }

// ParseDefsOptions parses args by flags, into which it declares the common
// options and -convention, the arguments DEFS.
func ParseDefsOptions(flags *flag.FlagSet, args []string) (*DefsOptions, error) {
	var raw CommonRawOptions
	DeclareCommonOptions(flags, &raw)
	var opts DefsOptions
	flags.BoolVar(&opts.Convention, "convention", false, "print the name of the file of the convention, nothing for none, and exit without serving")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return &DefsOptions{Common: CommonOptionsHelp}, nil
		}
		return nil, fmt.Errorf("parse failed: %w", err)
	}
	common, err := ValidateCommonOptions(&raw)
	if err != nil {
		return nil, fmt.Errorf("validate common options failed: %w", err)
	}
	opts.Common, opts.DEFS = common, flags.Args()
	return &opts, nil
}

// Convention is the name of the file of a glue's convention
// (docs/GLUE_COMMANDS.md, Definitions), "" for a glue reading no
// definitions. The glue does not read it: csdfiremit finds it by
// --convention and names it to the glue as DEFS (docs/COMPILED_MODEL.md).
type Convention string

// Print prints c for -convention, saying the glue is done; asked for
// nothing else, it prints nothing and the glue serves.
func (c Convention) Print(opts *DefsOptions, inout *cli.ProcInout) (done bool) {
	if !opts.Convention {
		return false
	}
	if c != "" {
		fmt.Fprintln(inout.Stdout, c)
	}
	return true
}
