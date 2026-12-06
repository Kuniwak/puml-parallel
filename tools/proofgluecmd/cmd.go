// Package proofgluecmd is the commands csdfglue-isabelle and csdfglue-lean,
// the proof glues (csdf/proofglue, docs/GLUE_COMMANDS.md, Proof
// definitions).
package proofgluecmd

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofglue"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Prover is a proof glue's prover (proofglue.Prover).
type Prover = proofglue.Prover

// The provers of the proof glues.
var (
	Isabelle = proofglue.Isabelle
	Lean     = proofglue.Lean
	Provers  = proofglue.Provers
)

// Command is the name of the command of p's proof glue.
func Command(p Prover) string { return "csdfglue-" + p.Name }

// Summary is the line csdfhelp says the command of p in.
func Summary(p Prover) string {
	return "Runs the proof glue of " + p.Title + ", answering defs with its DEFS and define with the atoms' texts and the functions' calls."
}

// Options are the command's.
type Options struct {
	Common *tools.CommonOptions
	// DEFS is the path of the DEFS given, "" for none.
	DEFS string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// NewParseOptionsFunc parses the options of the command of p's proof glue;
// more than one DEFS is a usage error.
func NewParseOptionsFunc(p Prover) cli.ParseOptionsFunc[*Options] {
	name := Command(p)
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: %[1]s [options] [DEFS]

Runs the proof glue of the language %[2]s, speaking the evaluator protocol
(docs/GLUE_CAPABILITIES.md): one JSON request per line on standard input, one
JSON answer per line on standard output. A tool starts it as the command
line of its -prover.

%[3]s

It provides rendering too: it spells each construct as an application of the
skeleton's csdf_* constant and lifts exactly those applications back
(docs/NO_BUILTIN_SYNTAX.md, Proof glues).

Options:
`, name, p.Name, p.Definitions())
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdflivelockfree -target %[1]s -prover '%[2]s %[3]s' -o obligation a.puml
`, p.Name, name, p.File)
		}
		var raw tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &raw)
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("proofgluecmd.NewParseOptionsFunc: parse failed: %w", err)
		}
		common, err := tools.ValidateCommonOptions(&raw)
		if err != nil {
			return nil, fmt.Errorf("proofgluecmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if flags.NArg() > 1 {
			return nil, fmt.Errorf("%s takes at most one DEFS, not %d: %s", name, flags.NArg(), strings.Join(flags.Args(), " "))
		}
		return &Options{Common: common, DEFS: flags.Arg(0)}, nil
	}
}

// NewMainFunc runs p's proof glue on the standard streams; DEFS that
// cannot be read, or whose base name is no name of a theory of p's or a
// reserved one, are exit 2 before hello is answered.
func NewMainFunc(p Prover) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		defs := map[string]string{}
		if opts.DEFS != "" {
			file, err := p.DEFSFile(opts.DEFS)
			if err != nil {
				return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %v", Command(p), err)}
			}
			text, err := proofglue.ReadDEFS(opts.DEFS)
			if err != nil {
				return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: cannot read the DEFS %s: %v", Command(p), opts.DEFS, err)}
			}
			defs[file] = text
		}
		g, err := proofglue.New(p.Name, defs)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		if err := g.Serve(inout.Stdin, inout.Stdout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}
