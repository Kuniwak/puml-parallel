package csdftutorcmd

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/cli"
	"github.com/Kuniwak/puml-parallel/v9/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v9/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v9/tools"
	"github.com/Kuniwak/puml-parallel/v9/tools/csdfreplweb/csdfreplwebcmd"
)

type Options struct {
	Common *tools.CommonOptions
	// Scenario is the scenario file of the tutorial.
	Scenario string
	// PumlExec is the command, split into words, that reads PlantUML source
	// on its standard input and writes the SVG of it, as csdfreplweb
	// -puml-exec takes it.
	PumlExec []string
	// Engine is the WebAssembly file of the engine the page carries, or ""
	// for the one the binary embeds or builds, as csdfreplweb -engine.
	Engine string
	// Language is the language the tutorial is written in, en or ja.
	Language string
	// Checker is what the animators' Python reads to suggest values, as
	// csdfreplweb -checks does, one for every diagram; Pyodide is where
	// the page loads Python from.
	Checker bmc.Checker
	Pyodide string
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

Each diagram is drawn as csdfreplweb draws it, by -puml-exec; the page
carries one engine, as csdfreplweb's does, for every diagram. A diagram is
its path, or a twin, {"formal": ..., "prose": ...}: the animator explores
the formal file and draws the prose one, the same diagram line for line
with its clauses written for people in the language of the tutorial,
whose clauses it shows, as csdfreplweb -prose does.

With -checks and -evaluator-module, every animator suggests the values
the clauses admit, as csdfreplweb's page does with the same flags: one
checks module and glue for every diagram, the formal ones of the twins.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdftutor docs/tutorial/scenario.json > tutorial.html
  $ csdftutor -engine csdfreplweb-engine_9.0.0.wasm.gz docs/tutorial/scenario.json > tutorial.html
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		engine := flags.String("engine", "", "WebAssembly file (gzipped or not) of the engine the page carries, instead of the embedded or built one")
		pumlExec := flags.String("puml-exec", csdfreplwebcmd.DefaultPumlExec, "command that reads PlantUML source on its standard input and writes SVG on its standard output")
		lang := flags.String("lang", "en", "the language the tutorial is written in: en or ja")
		var checker bmc.Checker
		tools.DeclareCheckerOptions(flags, &checker)
		pyodide := flags.String("pyodide", csdfreplwebcmd.DefaultPyodide, "with -checks, URL of the directory holding pyodide.js, which the page loads to run csdfbmc")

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
		if flags.NArg() != 1 {
			return nil, errors.New("csdftutorcmd.NewParseOptionsFunc: exactly one scenario file is required")
		}
		if err := tools.ValidateCheckerOptions(checker); err != nil {
			return nil, fmt.Errorf("csdftutorcmd.NewParseOptionsFunc: %w", err)
		}
		if checker.Evaluator != "" {
			return nil, errors.New("csdftutorcmd.NewParseOptionsFunc: -evaluator starts a command, which a browser cannot; give the glue as a Python module with -evaluator-module")
		}
		if _, ok := animation.PhrasesOf(*lang); !ok {
			return nil, fmt.Errorf("csdftutorcmd.NewParseOptionsFunc: -lang %q: want %s", *lang, strings.Join(animation.Languages(), " or "))
		}
		return &Options{Common: commonOpts, Scenario: flags.Arg(0), PumlExec: argv, Engine: *engine, Language: *lang, Checker: checker, Pyodide: *pyodide}, nil
	}
}
