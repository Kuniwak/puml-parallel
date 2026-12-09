package csdfircovercmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtrees"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/quoted"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

type universeOptions struct {
	Common  *tools.CommonOptions
	Glue    gluelaunch.RenderingGlue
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
  start-end  the start edge, "[*] --> init (L<n>)", and every end edge,
             "src --> [*] (L<n>)", or "src --> [*] (#<i>)", i its index in
             the diagram's list of end edges, when it records no line
  refusal    each visible event a stable state (one with no tau edge) has
             no edge for, "state refuses event", an event per shape
             spelled and sorted as csdfevents -fields spells them, then
             ✓ for a stable state with no end edge
  guard      with a glue (-evaluator or -evaluator-module) answering
             boundaries, each leaf of the truth structure of each conjunct
             of each guard, true and false, named "edge / conjunct <i> /
             <path> : true|false", edge as the edge criterion names it, i
             counting from 0, and path the steps "or.<i>", "and.<i>" and
             "not" to the leaf joined by "/", "leaf" for a conjunct of one
             condition; a conjunct the glue does not read is one leaf, and
             so is one that is not an atom, such as an ∃, not asked of
             the glue and warned of on standard error. A
             leaf is covered true (false) when it is true (false) and
             determines the guard (masking MC/DC); csdfircover traces does
             not judge these items yet

Without a glue there are no guard items; a glue that does not answer
boundaries is refused with exit status 2.

Edges identical but for where they were written (the line, the position,
the origins of a promoted edge) are one edge, a choice between two equal
branches being one branch: they are one item, named by the first, which
covers them all, and each such group is warned of on standard error, the
name of every edge in it given.

A file argument, a "-" argument, and standard input are all equivalent.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfpromote -evaluator-go -format json d.puml | csdfircover universe > universe.jsonl
  $ csdfircover universe -evaluator-module "csdfbmc.python_glue defs.py" d.json > universe.jsonl
`)
		}
		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		var glueRawOpts toolglue.GlueRawOptions
		toolglue.DeclareGlueOptions(flags, &glueRawOpts)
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
		g, err := toolglue.ValidateGlueOptions(&glueRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseUniverse: validate glue options failed: %w", err)
		}
		bs, err := toolinput.ValidateArgsAsFilePath(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseUniverse: validate arguments failed: %w", err)
		}
		d, err := readDiagram(bs)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseUniverse: read the diagram failed: %w", err)
		}
		return &universeOptions{Common: commonOpts, Glue: g, Diagram: d}, nil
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
		if opts.Glue.Given() {
			guards, err := guardTrees(opts.Glue, opts.Diagram, inout)
			if err != nil {
				return err
			}
			items = ircover.NewWithGuards(opts.Diagram, guards)
		}
		for _, names := range items.Same() {
			fmt.Fprintf(inout.Stderr, "warning: edges %s are the same edge; counted as one item\n", quoted.Sentence(names))
		}
		if err := cover.WriteKeys(inout.Stdout, items.Universe()); err != nil {
			return fmt.Errorf("csdfircovercmd.mainUniverse: %w", err)
		}
		return nil
	}
}

// guardTrees are the truth structures of the guards of d as the glue g
// names answers them (guardtrees.TreesFromGlue), its warnings printed; an
// error ends the tool with exit 2.
func guardTrees(g gluelaunch.RenderingGlue, d *core.Diagram, inout *cli.ProcInout) ([][]guardtree.Tree, error) {
	guards, warnings, err := guardtrees.TreesFromGlue(g, inout.Env, inout.Stderr, d)
	if err != nil {
		return nil, &tools.ExitStatusError{Status: 2, Message: tools.UserFacingError(err, false)}
	}
	for _, w := range warnings {
		fmt.Fprintf(inout.Stderr, "warning: %s\n", w)
	}
	return guards, nil
}
