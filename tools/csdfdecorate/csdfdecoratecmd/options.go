package csdfdecoratecmd

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/decorate"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

type Options struct {
	Common *tools.CommonOptions
	// Glue names the glue; its command lifts the markers of a language
	// other than go, and the Go glue's table those of go as without it.
	Glue  gluelaunch.RenderingGlue
	Input toolinput.FileInput
	Words decorate.Words
	// Dir is the directory the !include lines are read relative to: the
	// file's, else the current one.
	Dir string
	// Includes is the directory the local diagrams of a promoted diagram
	// are written into decorated, or "" to leave them as they are.
	Includes string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfdecorate", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfdecorate [options] [file.puml]

Prints a Composable State Diagram with the label of each edge written for
people in PlantUML's Creole, for drawing: a line each for the event, the
condition, the change and the variables kept, one conjunct to a line, and
each conjunct written as the diagram writes it, a clause of the glue's
conjunction split at it (docs/NO_BUILTIN_SYNTAX.md, Display), and
each variable and field a hole's term names in colour, followed by where
it comes from (before or after the step, or the event). A name written
without $ is the atom's text and is drawn as written, so write a variable
as a hole for it to show, as "$y' is $y". A line declaring a variable of a
state, "s : x ; T", is written with x in the same colour, followed by its
type, "x : T", the line as the parser reads it: one in a CSDF-IGNORE region
stays as it is. Every line stays where it was, so a drawing of the output
maps to the diagram as a drawing of the diagram does.
A file argument, a "-" argument, and standard input are all equivalent.

A diagram holding promotion directives has the edges it writes itself
decorated, and its !include lines left as they are, so its local diagrams
are drawn as written. With -includes, each local diagram it includes,
read relative to the file (to the current directory for standard input),
is written decorated into that directory at the path its !include writes,
and the !include reads it there: the drawing of the output then shows the
local diagrams decorated too, while the directory is there.

`+toolglue.LiftUsage+`Given -evaluator-go, csdfdecorate reads them as without it.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfdecorate -lang ja diagram_ja.puml | plantuml -pipe -tsvg > diagram.svg
  $ csdfreplweb -puml-exec "sh -c 'csdfdecorate diagram_en.puml | plantuml -pipe -tsvg'" diagram_formal.puml > diagram.html
  $ csdfdecorate -lang ja -includes "$(mktemp -d)" OPENCLOSE.puml | plantuml -pipe -tsvg > OPENCLOSE.svg
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		lang := flags.String("lang", "en", "the language of the headings and origins: en or ja")
		includes := flags.String("includes", "", "directory to write the local diagrams a promoted diagram includes into, decorated")

		var glueRaw toolglue.GlueRawOptions
		toolglue.DeclareGlueOptions(flags, &glueRaw)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfdecoratecmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfdecoratecmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}
		glue, err := toolglue.ValidateGlueOptions(&glueRaw)
		if err != nil {
			return nil, fmt.Errorf("csdfdecoratecmd.NewParseOptionsFunc: %w", err)
		}
		words, ok := decorate.WordsOf(*lang)
		if !ok {
			return nil, fmt.Errorf("csdfdecoratecmd.NewParseOptionsFunc: -lang %q: want en or ja", *lang)
		}

		in, err := toolinput.ValidateArgsAsInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdfdecoratecmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		dir := "."
		if args := flags.Args(); len(args) > 0 && args[0] != "-" {
			dir = filepath.Dir(args[0])
		}
		return &Options{Glue: glue, Common: commonOpts, Input: in, Words: words, Dir: dir, Includes: *includes}, nil
	}
}
