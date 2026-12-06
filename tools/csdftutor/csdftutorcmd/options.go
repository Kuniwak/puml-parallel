package csdftutorcmd

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfreplweb/csdfreplwebcmd"
)

type Options struct {
	Common *tools.CommonOptions
	// Scenario is the scenario file of the tutorial.
	Scenario string
	// PumlExec is the command, split into words, that reads PlantUML source
	// on its standard input and writes the SVG of it, as csdfreplweb
	// -puml-exec takes it.
	PumlExec []string
	// Renderer is what draws each diagram, as csdfreplweb -renderer takes
	// it.
	Renderer string
	// JSCmd is the JavaScript runtime, split into words, that runs the
	// renderer of csdflayoutsvg, as csdflayoutsvg -js-cmd takes it.
	JSCmd []string
	// Engine is the WebAssembly file of the engine the page carries, or ""
	// for the one the binary embeds or builds, as csdfreplweb -engine.
	Engine string
	// Language is the language the tutorial is written in, en or ja.
	Language string
	// Pyodide is where the page loads Python from, when a diagram has a
	// checks module.
	Pyodide string
	// Glue lifts the markers of a diagram recording a language other than
	// go; ProseGlues those of the prose versions, by language.
	Glue       csdfbmc.GlueCommand
	ProseGlues tools.ProseGlues
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdftutor", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdftutor [options] <scenario.json>

Writes a tutorial, a web page that walks through Composable State
Diagrams one step at a time, to the standard output. The page is one HTML
file that needs nothing but a browser, as csdfreplweb writes. Each step
shows its text beside an animator of a diagram, as csdfreplweb's page
explores it, put into what the step says: Back and Next go from step to
step.

The scenario is a JSON file:

  {
    "title": {"ja": "...", "en": "..."},
    "source_lang": "ja",
    "diagrams": {"vm": "diagrams/vm.puml"},
    "chapters": [{"title": {"ja": "..."}, "steps": [{
      "text": {"ja": "steps/ja/1-1.md"},
      "diagram": "vm",
      "view": "diagram",
      "ui": {"hide": ["save"], "disable": []},
      "actions": [{"op": "enter", "values": [["cola"]]}, {"op": "choose", "event": "insert"}],
      "emphasis": {"states": ["vmIdle"], "edges": [{"src": "vmIdle", "event": "insert"}]},
      "focus": {"states": ["vmIdle"]}
    }]}]
  }

Every path is read relative to the scenario. A title or a text is given
by the language it is written in (en or ja), and in source_lang at
least. The page is written in the language -lang gives, English unless
told otherwise, and offers no other: it shows each title and text in that
language, else in English, else in source_lang. A text is a Markdown file (CommonMark with GitHub's
tables and footnotes), whose HTML is left out.

Entering a step starts the session of its diagram again and walks it by
the actions of every step of the chapter from the first in a row showing
the same diagram up to it: enter (values, the value of each variable
asked for), choose (event, by its channel or as written, with src and
dst to tell it apart), back, toStart and reset. Then it shows the view
(diagram, source or table), hides and disables the parts ui names
(history, back, toStart, save, zoom, showCurrent, blocks, legend,
controls, tabs, diagram, views), emphasizes the states and edges named
and focuses on those focus names: a state by its ID, or {map, state} for
a local one, an edge by {src, event, dst}, with map for a local one.
None of these is carried over from the step before.

Each diagram is drawn as csdfreplweb draws it, by -puml-exec, or with
-renderer csdflayoutsvg (beta) as csdflayout and csdflayoutsvg draw it, by
the JavaScript runtime -js-cmd names; the page
carries one engine, as csdfreplweb's does, for every diagram. A diagram is
its path, or {"formal": ..., "prose": ..., "checks": ...}: the animator
explores the formal file; a twin draws the prose one, the same diagram
line for line with its clauses written for people in the language of the
tutorial, and shows its source and its clauses, as csdfreplweb -prose
shows the clauses; and with a
checks module the animator suggests the values the clauses admit, as
csdfreplweb's page does given -checks FILE and -evaluator-module
"csdfbmc.python_glue FILE". The page loads Python from -pyodide for them.

`+tools.LiftUsage+`
Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdftutor -lang ja docs/tutorial/ja/scenario.json > tutorial.html
  $ csdftutor -renderer csdflayoutsvg docs/tutorial/en/scenario.json > tutorial.html
  $ csdftutor -engine csdfreplweb-engine_9.0.0.wasm.gz docs/tutorial/en/scenario.json > tutorial.html
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		engine := flags.String("engine", "", "WebAssembly file (gzipped or not) of the engine the page carries, instead of the embedded or built one")
		pumlExec := flags.String("puml-exec", csdfreplwebcmd.DefaultPumlExec, "command that reads PlantUML source on its standard input and writes SVG on its standard output")
		renderer := flags.String("renderer", csdfreplwebcmd.RendererPlantUML, csdfreplwebcmd.RendererUsage)
		jsCmd := flags.String("js-cmd", tools.DefaultJSCmd, tools.JSCmdUsage)
		lang := flags.String("lang", "en", "the language the tutorial is written in: en or ja")
		pyodide := flags.String("pyodide", csdfreplwebcmd.DefaultPyodide, "URL of the directory holding pyodide.js, which the page loads to run csdfirbmc when a diagram has a checks module")

		var glue csdfbmc.GlueCommand
		tools.DeclareLiftOptions(flags, &glue)
		tools.DeclarePythonOption(flags, &glue.Python)
		proseGlues := tools.ProseGlues{}
		tools.DeclareProseGlueOptions(flags, proseGlues)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdftutorcmd.NewParseOptionsFunc: parse failed: %w", err)
		}
		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdftutorcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}
		argv, err := csdfreplwebcmd.SplitCommandLine(*pumlExec)
		if err != nil {
			return nil, fmt.Errorf("csdftutorcmd.NewParseOptionsFunc: -puml-exec: %w", err)
		}
		jsArgv, err := tools.SplitJSCmd(*jsCmd)
		if err != nil {
			return nil, err
		}
		if err := csdfreplwebcmd.ValidateRenderer(*renderer); err != nil {
			return nil, fmt.Errorf("csdftutorcmd.NewParseOptionsFunc: %w", err)
		}
		if flags.NArg() != 1 {
			return nil, errors.New("csdftutorcmd.NewParseOptionsFunc: exactly one scenario file is required")
		}
		if _, ok := animation.PhrasesOf(*lang); !ok {
			return nil, fmt.Errorf("csdftutorcmd.NewParseOptionsFunc: -lang %q: want %s", *lang, strings.Join(animation.Languages(), " or "))
		}
		return &Options{Common: commonOpts, Scenario: flags.Arg(0), PumlExec: argv, Renderer: *renderer, JSCmd: jsArgv, Engine: *engine, Language: *lang, Pyodide: *pyodide, Glue: glue, ProseGlues: proseGlues}, nil
	}
}
