package csdfcompplantumlcmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

type Options struct {
	Common *tools.CommonOptions
	// Glue is the glue the composite's constructs are written through.
	Glue gluelaunch.RenderingGlue
	// BaseDir is the directory the paths of REFER expressions are resolved against.
	BaseDir string
	Bytes   []byte
	// Args is the raw command line, kept to record the command that generated
	// the composed diagram.
	Args []string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfcompplantuml", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfcompplantuml [options] [tree.json]

Composes the Composable State Diagrams referred to by a composition tree,
following CSP interface parallel and hiding semantics, and prints the result
as PlantUML. The tree is a JSON process expression built from REFER, HIDE and
INTERFACE_PARALLEL nodes (see docs/COMPOSITION_TREE.md).
A file argument, a "-" argument, and standard input are all equivalent.

Relative paths of REFER expressions are resolved against the directory of the
tree file, or against the current directory when the tree is read from
standard input. Use -base to override.

A glue providing rendering is required, and its absence exits 2. The
operands' markers of the glue are read as the constructs they spell, an
operand recording another language is refused with exit 2, and every
construct of the composite is written as a marker of the glue, recording its
language (docs/NO_BUILTIN_SYNTAX.md).

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfcompplantuml -evaluator-go path/to/tree.json
  $ csdfcompplantuml -evaluator-go -base path/to < path/to/tree.json
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		var glueRaw toolglue.GlueRawOptions
		toolglue.DeclareGlueOptions(flags, &glueRaw)
		baseFlag := flags.String("base", "", `directory the paths of REFER expressions are resolved against (default: the directory of the tree file, or "." for standard input)`)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfcompplantumlcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfcompplantumlcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		treePath, bs, err := toolinput.ValidateArgsAsFileInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdfcompplantumlcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}

		glue, err := toolglue.ValidateGlueOptions(&glueRaw)
		if err != nil {
			return nil, fmt.Errorf("csdfcompplantumlcmd.NewParseOptionsFunc: %w", err)
		}

		baseDir := *baseFlag
		if baseDir == "" {
			baseDir = csdf.BaseDirOf(treePath)
		}

		return &Options{
			Common:  commonOpts,
			Glue:    glue,
			BaseDir: baseDir,
			Bytes:   bs,
			Args:    args,
		}, nil
	}
}
