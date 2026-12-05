package csdfircovercmd

import (
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

type universeOptions struct {
	Common  *tools.CommonOptions
	Diagram *core.Diagram
}

// CommonOptions returns the parsed common options.
func (o *universeOptions) CommonOptions() *tools.CommonOptions { return o.Common }

func parseUniverse() cli.ParseOptionsFunc[*universeOptions] {
	return func(args []string, inout *cli.ProcInout) (*universeOptions, error) {
		flags := flag.NewFlagSet("csdfircover universe", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfircover universe [options] [diagram.json]

Prints the coverage items of a diagram, as csdfpromote -format json prints
it, as CSDF-COVER JSON Lines of {"criterion", "item"}: csdfcoverselect's
-universe. The criteria are:

  edge       every edge, named "src --> dst : label (L<n>)", n the line
             it was read at, or "src --> dst : label (#<i>)", i its index
             in the diagram's list of edges, when it records no line
  start-end  the start edge, "[*] --> init (L<n>)", and the end edges of
             each state with any, "src --> [*]": an end edge records no
             line, so the end edges of a state are one item
  refusal    each visible event a stable state (one with no tau edge) has
             no edge for, "state refuses label", events of one shape one
             event named by the label of the first edge for it

Edges identical but for the line or the position they were written at are
one edge, a choice between two equal branches being one branch: they are
one item, named by the first, and each such group is warned of on standard
error.

A file argument, a "-" argument, and standard input are all equivalent.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfpromote -evaluator-go -format json d.puml | csdfircover universe > universe.jsonl
`)
		}
		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &universeOptions{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfircovercmd.parseUniverse: parse failed: %w", err)
		}
		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseUniverse: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &universeOptions{Common: tools.CommonOptionsVersion}, nil
		}
		bs, err := tools.ValidateArgsAsFilePath(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseUniverse: validate arguments failed: %w", err)
		}
		d, err := readDiagram(bs)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseUniverse: read the diagram failed: %w", err)
		}
		return &universeOptions{Common: commonOpts, Diagram: d}, nil
	}
}

func mainUniverse() cli.MainFunc[*universeOptions] {
	return func(opts *universeOptions, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		items := ircover.New(opts.Diagram)
		for _, names := range items.Same() {
			fmt.Fprintf(inout.Stderr, "warning: edges %s are the same edge; counted as one item\n", quotedList(names))
		}
		if err := cover.WriteKeys(inout.Stdout, items.Universe()); err != nil {
			return fmt.Errorf("csdfircovercmd.mainUniverse: %w", err)
		}
		return nil
	}
}

// quotedList is names quoted and joined as "a", "b" and "c".
func quotedList(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = strconv.Quote(n)
	}
	last := len(quoted) - 1
	return strings.Join(quoted[:last], ", ") + " and " + quoted[last]
}
