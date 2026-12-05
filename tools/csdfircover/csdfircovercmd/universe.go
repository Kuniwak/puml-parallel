package csdfircovercmd

import (
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

type universeOptions struct {
	Common  *tools.CommonOptions
	Glue    csdfbmc.RenderingGlue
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
  guard      with a glue (-evaluator or -evaluator-module) answering
             boundaries, each leaf of the truth structure of each conjunct
             of each guard, true and false, named "edge / conjunct <i> /
             <path> : true|false", edge as the edge criterion names it, i
             counting from 0, and path the steps "or.<i>", "and.<i>" and
             "not" to the leaf joined by "/", "leaf" for a conjunct of one
             condition; a conjunct the glue does not read is one leaf. A
             leaf is covered true (false) when it is true (false) and
             determines the guard (masking MC/DC); csdfircover traces does
             not judge these items yet

Without a glue there are no guard items; a glue that does not answer
boundaries is refused with exit status 2.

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
  $ csdfircover universe -evaluator-module "csdfbmc.python_glue defs.py" d.json > universe.jsonl
`)
		}
		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		var glueRawOpts tools.GlueRawOptions
		tools.DeclareGlueOptions(flags, &glueRawOpts)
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
		g, err := tools.ValidateGlueOptions(&glueRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseUniverse: validate glue options failed: %w", err)
		}
		bs, err := tools.ValidateArgsAsFilePath(flags.Args(), inout)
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
		guards, err := guardTrees(opts.Glue, opts.Diagram, inout)
		if err != nil {
			return err
		}
		items := ircover.NewWithGuards(opts.Diagram, guards)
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

// guardTrees are, per edge of d, the truth structures of the conjuncts of
// its guard as the glue g names answers them, a conjunct it does not read
// or that is no atom one leaf; nil when g names no glue. A glue that does
// not start or answer boundaries ends the tool with exit 2.
func guardTrees(g csdfbmc.RenderingGlue, d *core.Diagram, inout *cli.ProcInout) ([][]ircover.Tree, error) {
	if !g.Given() {
		return nil, nil
	}
	if g.Go {
		return nil, &tools.ExitStatusError{Status: 2, Message: "the Go glue does not answer boundaries, which the guard criterion needs"}
	}
	c, err := csdfbmc.StartGlue(g.Command, inout.Env, inout.Stderr)
	if err != nil {
		return nil, &tools.ExitStatusError{Status: 2, Message: tools.UserFacingError(err, false)}
	}
	defer c.Close()
	if !c.Supports("boundaries") {
		return nil, &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("the %s glue does not answer boundaries, which the guard criterion needs", c.Language())}
	}
	guards := make([][]ircover.Tree, len(d.Edges))
	for i, e := range d.Edges {
		for _, f := range e.Guard.Conjuncts {
			t, err := conjunctTree(c, f)
			if err != nil {
				return nil, &tools.ExitStatusError{Status: 2, Message: tools.UserFacingError(err, false)}
			}
			guards[i] = append(guards[i], t)
		}
	}
	return guards, nil
}

// conjunctTree is the truth structure of the guard conjunct f as c answers
// it: one leaf for a conjunct that is no atom or that c does not read.
func conjunctTree(c *glue.Client, f clause.Formula) (ircover.Tree, error) {
	leaf := ircover.Tree{Leaf: true}
	a, ok := f.(clause.Atom)
	if !ok {
		return leaf, nil
	}
	w, _, err := clause.Wire(a)
	if err != nil {
		return ircover.Tree{}, fmt.Errorf("csdfircovercmd.conjunctTree: %w", err)
	}
	t, err := c.Boundaries(w)
	if err != nil {
		return ircover.Tree{}, fmt.Errorf("csdfircovercmd.conjunctTree: %w", err)
	}
	if t == nil {
		return leaf, nil
	}
	return fromGlue(*t), nil
}

// fromGlue is the truth structure t, as a glue answers it, without the
// points of its leaves.
func fromGlue(t glue.Tree) ircover.Tree {
	subs := func(ts []glue.Tree) []ircover.Tree {
		var out []ircover.Tree
		for _, s := range ts {
			out = append(out, fromGlue(s))
		}
		return out
	}
	out := ircover.Tree{Or: subs(t.Or), And: subs(t.And), Leaf: t.Leaf != nil}
	if t.Not != nil {
		n := fromGlue(*t.Not)
		out.Not = &n
	}
	return out
}
