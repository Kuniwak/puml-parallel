package tools

import (
	"errors"
	"flag"
	"fmt"
)

// DefsOptions are the options of a glue command (docs/GLUE_COMMANDS.md):
// the common options and DEFS, the paths given.
type DefsOptions struct {
	Common *CommonOptions
	DEFS   []string
}

// CommonOptions returns the parsed common options.
func (o *DefsOptions) CommonOptions() *CommonOptions { return o.Common }

// ParseDefsOptions parses args by flags, into which it declares the common
// options, the arguments DEFS.
func ParseDefsOptions(flags *flag.FlagSet, args []string) (*DefsOptions, error) {
	var raw CommonRawOptions
	DeclareCommonOptions(flags, &raw)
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
	return &DefsOptions{Common: common, DEFS: flags.Args()}, nil
}
