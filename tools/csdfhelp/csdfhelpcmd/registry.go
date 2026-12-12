package csdfhelpcmd

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/nl"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/provermarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfcompplantuml/csdfcompplantumlcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfcoverselect/csdfcoverselectcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfcstinclude/csdfcstincludecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfdeadlockfree/csdfdeadlockfreecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfdecorate/csdfdecoratecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfevents/csdfeventscmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdffailurechk/csdffailurechkcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfglue-go/csdfgluegocmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfhide/csdfhidecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfimpl/csdfimplcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfinvariant/csdfinvariantcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfirbmc/csdfirbmccmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfirbmclift/csdfirbmcliftcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfirbmcshrink/csdfirbmcshrinkcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfircover/csdfircovercmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfiremit/csdfiremitcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdflint/csdflintcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdflivelockfree/csdflivelockfreecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfparallel/csdfparallelcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfparse/csdfparsecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfpromote/csdfpromotecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfrefinement/csdfrefinementcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfrefusals/csdfrefusalscmd"
	replcmd "github.com/Kuniwak/puml-parallel/v14/tools/csdfrepl/csdfreplcmd"
	clientcmd "github.com/Kuniwak/puml-parallel/v14/tools/csdfreplcmd/csdfreplcmdcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfrepld/csdfrepldcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfreplweb/csdfreplwebcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfslice/csdfslicecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfsort/csdfsortcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfswitch/csdfswitchcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracechk/csdftracechkcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftraceconv/csdftraceconvcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracesamp/csdftracesampcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftranstable/csdftranstablecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftutor/csdftutorcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/cspmcsdf/cspmcsdfcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/cspmparse/cspmparsecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/isabellegluecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/leangluecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/nlgluecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/obligationirc/obligationirccmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/provergluecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/pumllayout/pumllayoutcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/pumllayoutsvg/pumllayoutsvgcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/pumllayoutsync/pumllayoutsynccmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolsdoc"
)

// Registry returns every tool csdfhelp bundles, ordered as the README
// introduces them. It is a function rather than a variable so that csdfhelp's
// own entry, whose command function lives in this package, can be built
// without an initialization cycle, and so that no caller can mutate the
// catalog.
func Registry() []toolsdoc.Entry {
	entries := []toolsdoc.Entry{
		{
			Name:    "csdfparse",
			Summary: "Parses a Composable State Diagram and prints its concrete syntax tree as JSON.",
			Run:     tools.NewCommandFunc(csdfparsecmd.NewParseOptionsFunc(), csdfparsecmd.NewMainFunc()),
		},
		{
			Name:    "csdfcstinclude",
			Summary: "Resolves the !include lines of the syntax tree csdfparse prints, putting the tree of each file included in its !include.",
			Run:     tools.NewCommandFunc(csdfcstincludecmd.NewParseOptionsFunc(), csdfcstincludecmd.NewMainFunc()),
		},
		{
			Name:    "cspmparse",
			Summary: "Parses a CSPm script without data and prints its syntax tree as JSON.",
			Run:     tools.NewCommandFunc(cspmparsecmd.NewParseOptionsFunc(), cspmparsecmd.NewMainFunc()),
		},
		{
			Name:    "cspmcsdf",
			Summary: "Writes a process of a CSPm script without data as a Composable State Diagram, explored by the operational semantics of CSP.",
			Run:     tools.NewCommandFunc(cspmcsdfcmd.NewParseOptionsFunc(), cspmcsdfcmd.NewMainFunc()),
		},
		{
			Name:    "csdfevents",
			Summary: "Prints the channels, or the events with their fields, used across one or more Composable State Diagrams.",
			Run:     tools.NewCommandFunc(csdfeventscmd.NewParseOptionsFunc(), csdfeventscmd.NewMainFunc()),
		},
		{
			Name:    "csdfparallel",
			Summary: "Composes Composable State Diagrams in parallel following CSP interface parallel semantics.",
			Run:     tools.NewCommandFunc(csdfparallelcmd.NewParseOptionsFunc(), csdfparallelcmd.NewMainFunc()),
		},
		{
			Name:    "csdfhide",
			Summary: "Hides channels of a Composable State Diagram following CSP hiding semantics.",
			Run:     tools.NewCommandFunc(csdfhidecmd.NewParseOptionsFunc(), csdfhidecmd.NewMainFunc()),
		},
		{
			Name:    "csdfpromote",
			Summary: "Expands the promotion directives of a Composable State Diagram, its !include lines resolved, into plain PlantUML or the JSON csdfirbmc reads.",
			Run:     tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc()),
		},
		{
			Name:    "csdfcompplantuml",
			Summary: "Composes the Composable State Diagrams referred to by a composition tree.",
			Run:     tools.NewCommandFunc(csdfcompplantumlcmd.NewParseOptionsFunc(), csdfcompplantumlcmd.NewMainFunc()),
		},
		{
			Name:    "csdfimpl",
			Summary: "Prints a program, in Go, whose process takes the events of a Composable State Diagram, its formal clauses translated and the others left as stubs.",
			Run:     tools.NewCommandFunc(csdfimplcmd.NewParseOptionsFunc(), csdfimplcmd.NewMainFunc()),
		},
		{
			Name:    "csdfsort",
			Summary: "Prints a Composable State Diagram in canonical order without changing its meaning.",
			Run:     tools.NewCommandFunc(csdfsortcmd.NewParseOptionsFunc(), csdfsortcmd.NewMainFunc()),
		},
		{
			Name:    "csdfswitch",
			Summary: "Prints a Composable State Diagram declaring representations in one of them, a diagram every other tool reads.",
			Run:     tools.NewCommandFunc(csdfswitchcmd.NewParseOptionsFunc(), csdfswitchcmd.NewMainFunc()),
		},
		{
			Name:    "csdfdecorate",
			Summary: "Prints a Composable State Diagram with its edge labels written for people in PlantUML's Creole, for drawing only.",
			Run:     tools.NewCommandFunc(csdfdecoratecmd.NewParseOptionsFunc(), csdfdecoratecmd.NewMainFunc()),
		},
		{
			Name:    "pumllayout",
			Summary: "(beta) Lays out a state diagram written in the subset of PlantUML the diagrams are drawn in, and prints the drawing laid out as JSON.",
			Run:     tools.NewCommandFunc(pumllayoutcmd.NewParseOptionsFunc(), pumllayoutcmd.NewMainFunc()),
		},
		{
			Name:    "pumllayoutsvg",
			Summary: "(beta) Writes the drawing pumllayout lays out as SVG.",
			Run:     tools.NewCommandFunc(pumllayoutsvgcmd.NewParseOptionsFunc(), pumllayoutsvgcmd.NewMainFunc()),
		},
		{
			Name:    "pumllayoutsync",
			Summary: "(beta) Checks a drawing pumllayout laid out, edited or not, against the PlantUML it carries; -rewrite mends it to agree.",
			Run:     tools.NewCommandFunc(pumllayoutsynccmd.NewParseOptionsFunc(), pumllayoutsynccmd.NewMainFunc()),
		},
		{
			Name:    "csdfslice",
			Summary: "Prints the part of a Composable State Diagram around some of its states, for rendering only.",
			Run:     tools.NewCommandFunc(csdfslicecmd.NewParseOptionsFunc(), csdfslicecmd.NewMainFunc()),
		},
		{
			Name:    "csdflint",
			Summary: "Checks Composable State Diagrams and reports what it finds as TSV.",
			Run:     tools.NewCommandFunc(csdflintcmd.NewParseOptionsFunc(), csdflintcmd.NewMainFunc()),
		},
		{
			Name:    "csdflivelockfree",
			Summary: "Compiles a livelock-freedom proof obligation as JSON IR, Isabelle/HOL, or Lean 4.",
			Run:     tools.NewCommandFunc(csdflivelockfreecmd.NewParseOptionsFunc(), csdflivelockfreecmd.NewMainFunc()),
		},
		{
			Name:    csdfdeadlockfreecmd.Name,
			Summary: csdfdeadlockfreecmd.Summary,
			Run:     tools.NewCommandFunc(csdfdeadlockfreecmd.NewParseOptionsFunc(), csdfdeadlockfreecmd.NewMainFunc()),
		},
		{
			Name:    csdfinvariantcmd.Name,
			Summary: csdfinvariantcmd.Summary,
			Run:     tools.NewCommandFunc(csdfinvariantcmd.NewParseOptionsFunc(), csdfinvariantcmd.NewMainFunc()),
		},
		{
			Name:    "csdftracechk",
			Summary: "Checks whether event-sequence TSVs are traces of a Composable State Diagram and states the obligation on its predicates.",
			Run:     tools.NewCommandFunc(csdftracechkcmd.NewParseOptionsFunc(), csdftracechkcmd.NewMainFunc()),
		},
		{
			Name:    "csdffailurechk",
			Summary: "Checks whether the stable failures TSVs state are failures of a Composable State Diagram and states the obligation on its predicates.",
			Run:     tools.NewCommandFunc(csdffailurechkcmd.NewParseOptionsFunc(), csdffailurechkcmd.NewMainFunc()),
		},
		{
			Name:    "csdftracesamp",
			Summary: "Writes samples of the traces of a Composable State Diagram, or of the minimal non-traces after them, as trace JSONs for csdftracechk.",
			Run:     tools.NewCommandFunc(csdftracesampcmd.NewParseOptionsFunc(), csdftracesampcmd.NewMainFunc(csdftracesampcmd.DrawSeed)),
		},
		{
			Name:    "csdfrefusals",
			Summary: "Writes the maximal refusals of a Composable State Diagram after each trace, or the minimal non-refusals, as trace JSONs stating them for csdffailurechk.",
			Run:     tools.NewCommandFunc(csdfrefusalscmd.NewParseOptionsFunc(), csdfrefusalscmd.NewMainFunc()),
		},
		{
			Name:    "csdftraceconv",
			Summary: "Writes a trace TSV, of version 1 or 2, as the trace JSON the tools read.",
			Run:     tools.NewCommandFunc(csdftraceconvcmd.NewParseOptionsFunc(), csdftraceconvcmd.NewMainFunc()),
		},
		{
			Name:    "csdftranstable",
			Summary: "Writes the state transition table of a Composable State Diagram as TSV, showing where each event is refused.",
			Run:     tools.NewCommandFunc(csdftranstablecmd.NewParseOptionsFunc(), csdftranstablecmd.NewMainFunc()),
		},
		{
			Name:    csdfirbmcliftcmd.Name,
			Summary: csdfirbmcliftcmd.Summary,
			Run:     tools.NewCommandFunc(csdfirbmcliftcmd.NewParseOptionsFunc(), csdfirbmcliftcmd.NewMainFunc()),
		},
		{
			Name:    csdfirbmcshrinkcmd.Name,
			Summary: csdfirbmcshrinkcmd.Summary,
			Run:     tools.NewCommandFunc(csdfirbmcshrinkcmd.NewParseOptionsFunc(), csdfirbmcshrinkcmd.NewMainFunc()),
		},
		{
			Name:    "csdfircover",
			Summary: "Prints the coverage items of a CSDF-IR diagram, and the ones each trace covers, as CSDF-COVER for csdfcoverselect.",
			Run:     tools.NewSubcommandFunc("csdfircover", csdfircovercmd.Description, csdfircovercmd.Subcommands()),
			Subs:    csdfircovercmd.Subcommands(),
		},
		{
			Name:    "csdfcoverselect",
			Summary: "Selects, within a budget, the candidates covering the most weight of the coverage items CSDF-COVER lists, greedily.",
			Run:     tools.NewCommandFunc(csdfcoverselectcmd.NewParseOptionsFunc(), csdfcoverselectcmd.NewMainFunc()),
		},
		{
			Name:    "csdfrefinement",
			Summary: "Compiles a refinement proof obligation for two Composable State Diagrams as JSON IR, Isabelle/HOL, or Lean 4.",
			Run:     tools.NewCommandFunc(csdfrefinementcmd.NewParseOptionsFunc(), csdfrefinementcmd.NewMainFunc()),
		},
		{
			Name:    "obligationirc",
			Summary: "Compiles the livelock-freedom proof-obligation IR to JSON IR, Isabelle/HOL, or Lean 4.",
			Run:     tools.NewCommandFunc(obligationirccmd.NewParseOptionsFunc(), obligationirccmd.NewMainFunc()),
		},
		{
			Name:    "csdfirbmc",
			Summary: "Runs the bounded model checker over a diagram whose clauses a glue reads, within finite domains (Python, carried by the binary).",
			Run:     tools.NewCommandFunc(csdfirbmccmd.NewParseOptionsFunc(), csdfirbmccmd.NewMainFunc()),
		},
	}
	for _, g := range gluelaunch.BundledGlues {
		entries = append(entries, toolsdoc.Entry{
			Name:    g.Name,
			Summary: g.Summary,
			Run:     gluecmd.NewCommandFunc(g),
		})
	}
	entries = append(entries, toolsdoc.Entry{
		Name:    isabellegluecmd.Name,
		Summary: isabellegluecmd.Summary,
		Run:     isabellegluecmd.NewCommandFunc(),
	}, toolsdoc.Entry{
		Name:    leangluecmd.Name,
		Summary: leangluecmd.Summary,
		Run:     leangluecmd.NewCommandFunc(),
	})
	for _, prover := range provermarkers.Provers {
		entries = append(entries, toolsdoc.Entry{
			Name:    provergluecmd.Name(prover),
			Summary: provergluecmd.Summary(prover),
			Run:     provergluecmd.NewCommandFunc(prover),
		})
	}
	for _, language := range nl.Languages() {
		entries = append(entries, toolsdoc.Entry{
			Name:    nlgluecmd.Name(language),
			Summary: nlgluecmd.Summary(language),
			Run:     nlgluecmd.NewCommandFunc(language),
		})
	}
	return append(entries, []toolsdoc.Entry{
		{
			Name:    csdfgluegocmd.Name,
			Summary: csdfgluegocmd.Summary,
			Run:     tools.NewCommandFunc(csdfgluegocmd.NewParseOptionsFunc(), csdfgluegocmd.NewMainFunc()),
		},
		{
			Name:    csdfiremitcmd.Name,
			Summary: csdfiremitcmd.Summary,
			Run:     tools.NewCommandFunc(csdfiremitcmd.NewParseOptionsFunc(), csdfiremitcmd.NewMainFunc()),
		},
		{
			Name:    "csdfrepl",
			Summary: "Interactively explores a Composable State Diagram.",
			Run:     tools.NewCommandFunc(replcmd.NewParseOptionsFunc(), replcmd.NewMainFunc()),
		},
		{
			Name:    "csdfreplweb",
			Summary: "Writes a web page, one HTML file, that explores a Composable State Diagram graphically in the browser.",
			Run:     tools.NewCommandFunc(csdfreplwebcmd.NewParseOptionsFunc(), csdfreplwebcmd.NewMainFunc()),
		},
		{
			Name:    "csdftutor",
			Summary: "Writes a tutorial, one HTML file, that walks through Composable State Diagrams step by step beside an animator of each.",
			Run:     tools.NewCommandFunc(csdftutorcmd.NewParseOptionsFunc(), csdftutorcmd.NewMainFunc()),
		},
		{
			Name:    "csdfrepld",
			Summary: "Runs the CSDF REPL daemon, holding exploration sessions behind a Unix domain socket.",
			Run:     tools.NewCommandFunc(csdfrepldcmd.NewParseOptionsFunc(), csdfrepldcmd.NewMainFunc()),
		},
		{
			Name:    "csdfreplcmd",
			Summary: "One-shot client for the csdfrepld daemon, for headless exploration by agents.",
			Run:     tools.NewSubcommandFunc("csdfreplcmd", clientcmd.Description, clientcmd.Subcommands()),
			Subs:    clientcmd.Subcommands(),
		},
		{
			Name:    "csdfhelp",
			Summary: "Prints the help of every tool in this repository as one Markdown document.",
			Hidden:  true,
			Run:     NewCommandFunc(),
		},
	}...)
}
