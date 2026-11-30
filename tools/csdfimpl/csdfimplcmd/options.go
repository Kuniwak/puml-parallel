package csdfimplcmd

import (
	"errors"
	"flag"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v9/cli"
	"github.com/Kuniwak/puml-parallel/v9/tools"
)

// Options are the options of csdfimpl: Lang, the language of the program;
// Package, the name of its package; Bytes, the diagram.
type Options struct {
	Common  *tools.CommonOptions
	Lang    string
	Package string
	Bytes   []byte
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// languages are the languages csdfimpl writes a program in.
var languages = []string{"go"}

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfimpl", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfimpl -lang go [options] [file.puml|file.png]

Prints a program that implements a Composable State Diagram: a process
taking the events of the diagram, in the language -lang gives. Only go is
written yet.

The Go program is one file. The function Start<Name>, Name the diagram's
name, starts the process in a goroutine and gives the party of its
environment, which takes part in every event of the process but tau. Events
happen through the runtime the file carries (Network, Party, Offer): a party
offers a choice of events and blocks until one happens, and an event happens
when every party of its channel offers it with values every one of them
admits, so a guard reading a field received is kept as the diagram keeps it.
A field an offer sends is Is(value), one it receives Any. The values of the
types the diagram names (a state variable's, a field's) are the Go types of
those names, which another file of the package declares; any is any, and
K ⇸ V is map[K]V.

A guard and a post are translated when they are formal: @eq and @ne, a post
each of whose conjuncts gives a variable after the step its value. A
variable a post leaves free keeps its value.

A file argument, a "-" argument, and standard input are all equivalent.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfimpl -lang go -package clock clock.puml > clock.go
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		lang := flags.String("lang", "", "the language of the program: go")
		pkg := flags.String("package", "main", "the name of the package of the program")

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfimplcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfimplcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		if !slices.Contains(languages, *lang) {
			return nil, languageError{lang: *lang}
		}

		bs, err := tools.ValidateArgsAsFilePath(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdfimplcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}

		return &Options{Common: commonOpts, Lang: *lang, Package: *pkg, Bytes: bs}, nil
	}
}

// languageError says -lang names no language csdfimpl writes.
type languageError struct{ lang string }

func (e languageError) Error() string {
	if e.lang == "" {
		return "-lang is required: go"
	}
	return fmt.Sprintf("-lang %s: csdfimpl writes no program in %s yet (only go)", e.lang, e.lang)
}
func (languageError) UserFacing() {}
