// Package nlgluecmd is the commands csdfglue-ja and csdfglue-en, the
// natural-language glues (csdf/bmc/nlglue, docs/GLUE_COMMANDS.md).
package nlgluecmd

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/nlglue"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the name of the command of the glue of language.
func Name(language string) string { return "csdfglue-" + language }

// titles are the names in English of the languages of the glues.
var titles = map[string]string{"ja": "Japanese", "en": "English"}

// Summary is the line csdfhelp says the command of the glue of language in.
func Summary(language string) string {
	if titles[language] == "" {
		panic(fmt.Sprintf("nlgluecmd: no name in English of the language %q", language))
	}
	return "Runs the glue rendering constructs in " + titles[language] + ", speaking the evaluator protocol."
}

// Options are the command's.
type Options struct {
	Common *tools.CommonOptions
	// DEFS are the paths given, which the glue refuses.
	DEFS []string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// NewParseOptionsFunc parses the options of the command of the glue of
// language.
func NewParseOptionsFunc(language string) cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(Name(language), flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: %[1]s [options]

Runs the glue of the language %[2]s, speaking the evaluator protocol
(docs/GLUE_CAPABILITIES.md): one JSON request per line on standard input, one
JSON answer per line on standard output. A tool starts it as the command
line of its -evaluator.

The glue provides rendering only (docs/NO_BUILTIN_SYNTAX.md,
Natural-language glues): it renders each construct as its phrase in
%[3]s and lifts exactly those phrases back. Rendering reads no
definitions, so any DEFS is refused with exit 2.

Options:
`, Name(language), language, titles[language])
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfhide -evaluator '%s' -channels 'sync' a.puml
`, Name(language))
		}
		var raw tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &raw)
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("nlgluecmd.NewParseOptionsFunc: parse failed: %w", err)
		}
		common, err := tools.ValidateCommonOptions(&raw)
		if err != nil {
			return nil, fmt.Errorf("nlgluecmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		return &Options{Common: common, DEFS: flags.Args()}, nil
	}
}

// NewMainFunc runs the glue of language on the standard streams; any DEFS
// is exit 2 before hello is answered.
func NewMainFunc(language string) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		if len(opts.DEFS) > 0 {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: takes no DEFS, as it provides rendering only, which reads none; given %s",
				Name(language), strings.Join(opts.DEFS, " "))}
		}
		g, err := nlglue.New(language)
		if err != nil {
			return fmt.Errorf("nlgluecmd.NewMainFunc: %w", err)
		}
		if err := g.Serve(inout.Stdin, inout.Stdout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}
