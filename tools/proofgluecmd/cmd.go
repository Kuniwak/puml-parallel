// Package proofgluecmd is the commands csdfglue-isabelle and csdfglue-lean,
// the proof glues (csdf/proofglue, docs/GLUE_COMMANDS.md, Proof
// definitions).
package proofgluecmd

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofglue"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Prover is a proof glue's prover: Name its language, Title how it is
// named in prose, Text what its DEFS is and File a name of one.
type Prover struct {
	Name, Title, Text, File string
}

// The provers of the proof glues.
var (
	Isabelle = Prover{Name: "isabelle", Title: "Isabelle", Text: "theory text with no header", File: "defs.thy"}
	Lean     = Prover{Name: "lean", Title: "Lean", Text: "Lean text with no import", File: "defs.lean"}
)

// Provers are the provers of the proof glues, in the order csdfhelp lists
// them.
var Provers = []Prover{Isabelle, Lean}

// Command is the name of the command of p's proof glue.
func Command(p Prover) string { return "csdfglue-" + p.Name }

// Summary is the line csdfhelp says the command of p in.
func Summary(p Prover) string {
	return "Runs the proof glue of " + p.Title + ", answering prelude with its DEFS and define with the atoms' texts and the functions' calls."
}

// Definitions says what the DEFS of p's proof glue are.
func Definitions(p Prover) string {
	return `DEFS is at most one file, ` + p.Text + `, such as ` + p.File + `,
written by the user. The glue answers prelude with it verbatim, the empty
text without it, which the tool puts after the skeleton's value type and
builtins; it does not parse it, the prover does. A name of the skeleton
begins csdf_, and val, Val and the other names of the value type and the
builtins are reserved: DEFS defines none of them. define answers an atom by
its text and a function by its call, the function of DEFS of that name
applied to the parameters; a type stays declared. DEFS that cannot be read
is refused with exit 2 before hello is answered.`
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
`, name, p.Name, Definitions(p))
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdflivelockfree -target %[1]s -prover '%[2]s %[3]s' a.puml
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
// cannot be read are exit 2 before hello is answered.
func NewMainFunc(p Prover) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		prelude := ""
		if opts.DEFS != "" {
			text, err := readDEFS(opts.DEFS)
			if err != nil {
				return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: cannot read the DEFS %s: %v", Command(p), opts.DEFS, err)}
			}
			prelude = text
		}
		g, err := proofglue.New(p.Name, prelude)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		if err := g.Serve(inout.Stdin, inout.Stdout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}

// readDEFS is the text of the file path, UTF-8, each line ending in \n
// whatever it ended in.
func readDEFS(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		var pe *os.PathError
		if errors.As(err, &pe) {
			return "", pe.Err
		}
		return "", err
	}
	if !utf8.Valid(data) {
		return "", errors.New("it is not UTF-8")
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n"), nil
}
