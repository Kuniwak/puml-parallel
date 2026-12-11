package tools

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

// DefsOptions are the options of a glue command (docs/GLUE_COMMANDS.md):
// the common options, DEFS, the paths given, and whether it is asked to
// print the name of the file of its convention; Command the command the
// glue runs, as its own option names it (ParseDefsCommandOptions), empty
// for a glue taking none.
type DefsOptions struct {
	Common     *CommonOptions
	DEFS       []string
	Convention bool
	Command    string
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

// CommandOption is the option of a glue naming the command it runs, such
// as csdfglue-python's --python: Name, the Default it runs unless told
// otherwise, and its Usage.
type CommandOption struct {
	Name, Default, Usage string
}

// Flag is the option as a command line spells it, such as --python.
func (c CommandOption) Flag() string { return "--" + c.Name }

// ParseDefsCommandOptions is ParseDefsOptions with the option c declared,
// naming DefsOptions.Command; an empty one is refused, a glue naming no
// command to run.
func ParseDefsCommandOptions(flags *flag.FlagSet, args []string, c CommandOption) (*DefsOptions, error) {
	command := flags.String(c.Name, c.Default, c.Usage)
	opts, err := ParseDefsOptions(flags, args)
	if err != nil {
		return nil, err
	}
	if *command == "" && !opts.Common.Help {
		return nil, fmt.Errorf("%s names no command", c.Flag())
	}
	opts.Command = *command
	return opts, nil
}

// Convention is the name of the file of a glue's convention
// (docs/GLUE_COMMANDS.md, Definitions), "" for a glue reading no
// definitions. The glue does not read it: csdfiremit finds it by
// --convention and names it to the glue as DEFS (docs/COMPILED_MODEL.md).
type Convention string

// Print prints c to w when asked, by -convention, saying the glue is
// done; not asked, it prints nothing and the glue serves.
func (c Convention) Print(asked bool, w io.Writer) (done bool) {
	if !asked {
		return false
	}
	if c != "" {
		fmt.Fprintln(w, c)
	}
	return true
}
