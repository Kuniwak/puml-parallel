package csdfpromotecmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

// Output is what the expansion is written as.
type Output int

const (
	// OutputPUML writes the expansion as PlantUML, which every other tool
	// reads.
	OutputPUML Output = iota
	// OutputJSON writes the expansion as core.DiagramDoc, which csdfirbmc
	// reads.
	OutputJSON
)

// The names of the Outputs, as -format takes them.
const (
	OutputNamePUML = "puml"
	OutputNameJSON = "json"
)

// ParseOutput returns the Output named name.
func ParseOutput(name string) (Output, error) {
	switch name {
	case OutputNamePUML:
		return OutputPUML, nil
	case OutputNameJSON:
		return OutputJSON, nil
	}
	return 0, fmt.Errorf("unknown output %q (want %s or %s)", name, OutputNamePUML, OutputNameJSON)
}

type Options struct {
	Common   *tools.CommonOptions
	Template string
	Werror   bool
	LintOnly bool
	Output   Output
	Args     []string
	// Path is the file the diagram was read from, "-" for standard input.
	Path string
	// Base is the directory the relative paths of !include lines are
	// resolved against.
	Base  coreio.Base
	Bytes []byte
	// Glue names the glue the expansion reads and writes constructs
	// through.
	Glue gluelaunch.RenderingGlue
	// PostMode is the post mode -post-mode gives the promotion, nil when
	// it is not given; a global diagram recording another is refused
	// (core.ResolvePostMode).
	PostMode *core.PostMode
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfpromote", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfpromote [options] [file.puml|file.png]

Expands the promotion directives of a global Composable State Diagram: every
local diagram named by a <<promote>> block becomes self-loops on the state the
block was written in, carrying the map the family of instances lives in. The
result is plain PlantUML, which every other tool reads; each <<promote>>
block is kept as a <<family>> block, which says what an instance of its map
is and expands nothing. A diagram with no directive is printed as it is, its
end edges included.
A file argument, a "-" argument, and standard input are all equivalent.

Relative paths of !include lines are resolved against the directory of the
file, or against the current directory for standard input. Use -base to
override. JSON, such as the syntax tree csdfparse prints, is refused.

Every predicate of the expansion is its clauses joined by the connective " ∧ ":
the generated ones are builtins (@in, @notin, @at, @frame, @update, @empty,
@eq, @ne, @exists), and the author's are copied with each local variable v of
the instance x of the map m written into their holes as ${m[x].v}. Warnings
are printed on stderr at their level (warning, info).

With -template, the constructs of each edge are glossed in a line comment above
it, by templates named after the builtin words (see
examples/csdfpromote/templates/ja.tmpl).

A glue providing rendering is required, and its absence exits 2. The
markers of the glue in the diagrams are read as the constructs they spell,
an author-written exists marker binding its name, a diagram recording
another language is refused with exit 2, and every construct of the
expansion, the generated ones among them, is written as a marker of the
glue, recording its language (docs/NO_BUILTIN_SYNTAX.md); -template glosses
the constructs the markers spell.

A promotion has one post mode: that its global diagram records by
CSDF-POST-MODE or -post-mode gives, next-state-func when neither does; a
global diagram recording another mode than -post-mode exits 2, and a local
diagram recording another mode than the global diagram is refused. The
expansion records the mode. In next-state-func mode each local edge is
promoted into one next-state term, promote, create or remove, wrapping its
next-state function with its local states, written as the glue's marker;
the controller's next-state functions return its own variables, and the
maps start empty. A sync of next-state functions is refused until step S6,
and a local tau edge is refused, how it keeps its instance being open.

-format json prints the expansion as JSON (core.DiagramDoc, version 6), its
clauses as formulas, with the local states of each family and the
variables each holds, which an instance in the map is: the shape csdfirbmc
reads. -template is refused with it.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfpromote -evaluator-go path/to/GLOBAL.puml
  $ csdfpromote -evaluator-go -lint-only -Werror path/to/GLOBAL.puml
  $ csdfpromote -evaluator-go -template examples/csdfpromote/templates/ja.tmpl path/to/GLOBAL.puml
  $ csdfpromote -evaluator-go path/to/GLOBAL.puml | csdflivelockfree -
  $ csdfpromote -evaluator-go -format json path/to/GLOBAL.puml
  $ csdfpromote -evaluator-go -base path/to < path/to/GLOBAL.puml

See examples/csdfpromote/ for diagrams to run it on.
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		var glueRawOpts toolglue.GlueRawOptions
		toolglue.DeclareGlueOptions(flags, &glueRawOpts)
		templatePath := flags.String("template", "", "file of templates glossing the builtins of each edge in a line comment (default: none)")
		werror := flags.Bool("Werror", false, "treat warnings as errors")
		lintOnly := flags.Bool("lint-only", false, "check the directives without printing the expansion")
		base := flags.String("base", "", `directory the paths of !include lines are resolved against (default: the directory of the diagram file, or "." for standard input)`)
		var postMode tools.PostModeFlag
		flags.Var(&postMode, "post-mode", "read the global diagram and its local diagrams in this post mode, predicate or next-state-func, where the global diagram records none; one recording another is refused (docs/DIRECTIVES.md)")
		var format string
		flags.StringVar(&format, "format", OutputNamePUML, "what the expansion is written as: puml (for the other tools) or json (core.DiagramDoc, for a program such as csdfirbmc)")

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfpromotecmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfpromotecmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		output, err := ParseOutput(format)
		if err != nil {
			return nil, fmt.Errorf("csdfpromotecmd.NewParseOptionsFunc: %w", err)
		}

		in, err := toolinput.ValidateArgsAsInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdfpromotecmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}

		glue, err := toolglue.ValidateGlueOptions(&glueRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfpromotecmd.NewParseOptionsFunc: %w", err)
		}

		return &Options{
			Common:   commonOpts,
			Glue:     glue,
			PostMode: postMode.Mode,
			Template: *templatePath,
			Werror:   *werror,
			LintOnly: *lintOnly,
			Output:   output,
			Args:     args,
			Path:     in.Name,
			Base:     tools.BaseOption(flags, *base),
			Bytes:    in.Bytes,
		}, nil
	}
}
