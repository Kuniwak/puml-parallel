package csdfreplwebcmd

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// DefaultPumlExec is the PlantUML command -puml-exec runs unless told
// otherwise: plantuml on the PATH, reading the source on its standard input
// and writing SVG.
const DefaultPumlExec = "plantuml -pipe -tsvg"

// RenderOptions are what a page tool draws its diagrams and builds its
// page by: the PlantUML command (-puml-exec), the tsc (-tsc-cmd) and the
// engine the page carries (-engine; "" for the embedded or built one).
type RenderOptions struct {
	PumlExec []string
	TscCmd   []string
	Engine   string
}

// DeclareRenderOptions declares -engine, -puml-exec and -tsc-cmd on flags;
// the function it returns gives, once the flags are parsed, the options
// they name.
func DeclareRenderOptions(flags *flag.FlagSet) func() (RenderOptions, error) {
	engine := flags.String("engine", "", "WebAssembly file (gzipped or not) of the engine the page carries, instead of the embedded or built one")
	pumlExec := flags.String("puml-exec", DefaultPumlExec, "command that reads PlantUML source on its standard input and writes SVG on its standard output")
	tsc := tools.DeclareTscOption(flags)
	return func() (RenderOptions, error) {
		tscArgv, err := tsc()
		if err != nil {
			return RenderOptions{}, err
		}
		argv, err := SplitCommandLine(*pumlExec)
		if err != nil {
			return RenderOptions{}, fmt.Errorf("-puml-exec: %w", err)
		}
		return RenderOptions{PumlExec: argv, TscCmd: tscArgv, Engine: *engine}, nil
	}
}

// DefaultPyodide is where a page suggesting values loads Pyodide from
// unless -pyodide says otherwise: a pinned release on its CDN.
const DefaultPyodide = "https://cdn.jsdelivr.net/pyodide/v0.29.5/full/"

type Options struct {
	Common *tools.CommonOptions
	File   string
	// PumlExec is the command, split into words, that reads PlantUML source
	// on its standard input and writes the SVG of it on its standard output.
	PumlExec []string
	// TscCmd is the tsc, split into words, that compiles the scripts of the
	// page when the binary embeds none.
	TscCmd []string
	// Engine is the WebAssembly file of the engine the page carries, or ""
	// for the one the binary embeds or builds.
	Engine string
	// Checker is what the page's Python reads to suggest values, as
	// csdfrepl -checks does; it asks nothing when -checks is not given.
	Checker bmc.Checker
	// GoGlue, when set, is the Go glue the page suggests values with, in
	// place of Python; Checker is then the checker asking it.
	GoGlue *GoGlueOptions
	// Pyodide is the URL of the directory holding pyodide.js, which a page
	// suggesting values loads.
	Pyodide string
	// Shapes is the file of what csdfirbmc shapes says the diagram's formal
	// clauses reveal of its types, which the page shows by the inputs; ""
	// shows none.
	Shapes string
	// Prose are other versions of the diagram whose clauses are written
	// for people, which the page shows in place of the diagram's own, by
	// the language -prose gives each in; none shows the diagram's own.
	Prose map[string]string
	// ProseGlues are the glues the prose versions are lifted through, by
	// language.
	ProseGlues tools.ProseGlues
	// Language is the language the page shows its words in, en or ja.
	Language string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfreplweb", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfreplweb [options] <file.puml|file.png>

Writes a web page that explores a Composable State Diagram as csdfrepl
does, to the standard output. The page is one HTML file that needs nothing
but a browser: open it from disk or put it on any static web host. It draws
the diagram, highlights where the run is and what can happen next, takes
the values of each state in a form, shows the history and lets one jump
back to any step of it, and saves the path explored as a file csdfrepl
-replay walks. Beside the drawing it shows the source of the diagram,
its lines marked as the drawing is, and its transition table, as
csdftranstable -conditions enabling spells it. Its words are in the
language -lang gives, English (en) or Japanese (ja), and the page offers no
other.

The drawing is the SVG PlantUML renders of the diagram: csdfreplweb runs
the command -puml-exec gives, in the diagram's directory, with the source
on its standard input, and reads the SVG on its standard output. The
command is split into words as a shell splits them, quotes included, but
no shell runs it; give the options that make PlantUML read the standard
input and write SVG yourself (-pipe -tsvg). -puml-exec "sh -c 'pumllayout |
pumllayoutsvg'" (beta) draws the diagram without PlantUML, as pumllayout and
pumllayoutsvg do; the page highlights that drawing as it does PlantUML's.

A global diagram holding promotion directives (docs/PROMOTION.md) is
explored as its expansion, as csdfrepl explores it, each !include read
relative to the file; its drawing is the global diagram, without
highlights.

With -checks and -evaluator-module, the page suggests at every value
prompt the values the clauses admit, as csdfrepl does with the same
flags, and the tester picks one instead of typing the values. It runs
csdfirbmc next in Python compiled to WebAssembly (Pyodide), which it loads
from -pyodide when it opens; the page carries csdfirbmc, the checks module
and every word of -evaluator-module naming a file, read relative to the
current directory as csdfirbmc reads them. The glue must be a Python
module: a browser starts no command, so -evaluator is refused.

With -go-defs and -go-module instead, the page suggests values with the
Go glue (docs/GO_GLUE.md): csdfreplweb compiles the atoms of the diagram,
the definitions (package defs) and the checks data (a file) or the checks
module (a directory, package module) to WebAssembly, as csdfirbmc go
compiles them, with the go command -go gives
(default: $CSDFBMC_GO, else go on the PATH), keeping it where -go-cache
says, else where csdfirbmc go keeps its executables, and the page carries
it; a compile error of an atom names the line of the diagram file. It loads nothing when it
opens. -env applies to either glue. The page runs the engine and the
checker in a Web Worker, so that a slow checker does not hold it up.

With -shapes, the page shows by each input what the values of its type
look like: the attributes and example values csdfirbmc shapes reads from the
clauses of the diagram written in Python, printed to the file given.

With -prose, the page shows in place of each guard and post those of
another version of the diagram whose clauses are written for people, the
diagram's own folded under them ("Formal clause"). The other version is
the same diagram but for its clauses: the same states, variables,
channels and start state, and the same edges and end edges in the same
order; csdfreplweb refuses it, naming the first difference, otherwise.
Give -prose once per language, as LANG=FILE with LANG en or ja, as in
-prose en=diagram_en.puml -prose ja=diagram_ja.puml: the page shows the
version in the language it is shown in, else the English one, else the
other. A version recording a language other than go is lifted through the
glue -prose-evaluator or -prose-evaluator-module names for its LANG, such
as -prose-evaluator-module "en=csdfbmc.nl_glue en", which runs python3.

The page carries the exploration engine compiled to WebAssembly. A
release binary embeds it. Otherwise csdfreplweb builds it with the go
command on the PATH: a released version from the module cache, kept
under the user cache directory (csdfreplweb/<version>), and a build from
a work tree from the work tree the current directory is in. -engine
takes it from a file instead, gzipped or not, such as the
csdfreplweb-engine_<version>.wasm.gz attached to every release.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfreplweb examples/csdfparallel/vending_machine.puml > vending_machine.html
  $ csdfreplweb -puml-exec 'java -jar "/opt/plant uml/plantuml.jar" -pipe -tsvg' diagram.puml > diagram.html
  $ csdfreplweb -puml-exec "sh -c 'pumllayout | pumllayoutsvg'" diagram.puml > diagram.html
  $ csdfreplweb -engine csdfreplweb-engine_3.14.0.wasm.gz diagram.puml > diagram.html
  $ csdfreplweb -checks examples/csdfirbmc/printer_formal_defs.py \
      -evaluator-module "csdfbmc.python_glue examples/csdfirbmc/printer_formal_defs.py" \
      examples/csdfirbmc/printer_formal.puml > printer.html
  $ csdfreplweb -go-defs examples/csdfirbmc/printer_retry_go/defs \
      -go-module examples/csdfirbmc/printer_retry_go/checks.json \
      examples/csdfirbmc/printer_retry_go/printer_retry_go.puml > printer_retry.html
  $ csdfpromote -format json diagram.puml > diagram.json && csdfirbmc shapes diagram.json > shapes.json
  $ csdfreplweb -shapes shapes.json diagram.puml > diagram.html
  $ csdfreplweb -prose en=diagram_en.puml -prose ja=diagram_ja.puml diagram_formal.puml > diagram.html
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		engine := flags.String("engine", "", "WebAssembly file (gzipped or not) of the engine the page carries, instead of the embedded or built one")
		pumlExec := flags.String("puml-exec", DefaultPumlExec, "command that reads PlantUML source on its standard input and writes SVG on its standard output")
		tsc := tools.DeclareTscOption(flags)
		var checker bmc.Checker
		tools.DeclareCheckerOptions(flags, &checker)
		shapes := flags.String("shapes", "", "JSON file csdfirbmc shapes prints of the diagram, whose shapes of the types the page shows by the inputs")
		lang := flags.String("lang", "en", "the language the page shows its words in: en or ja")
		prose := proseFiles{}
		proseGlues := tools.ProseGlues{}
		tools.DeclareProseGlueOptions(flags, proseGlues)
		flags.Var(prose, "prose", "LANG=FILE: another version of the diagram, the same but for its clauses, written in LANG (en or ja), whose guards and posts the page shows in place of the diagram's; repeat it for each language")
		var goGlue GoGlueOptions
		flags.StringVar(&goGlue.Defs, "go-defs", "", "with -go-module, the directory of the definitions of the Go glue (package defs), as csdfirbmc go takes <defs-dir>: the page suggests values with the Go glue compiled to WebAssembly")
		flags.StringVar(&goGlue.Module, "go-module", "", "with -go-defs, the checks data of the Go glue (a file) or its checks module (a directory, package module), as csdfirbmc go takes (<checks.json> | <module-dir>)")
		flags.StringVar(&goGlue.Cache, "go-cache", "", "with -go-defs and -go-module, where the Go glue is kept built (default: csdfirbmc-go under $CSDFBMC_CACHE, else the user cache directory, as csdfirbmc go keeps it)")
		flags.StringVar(&goGlue.Go, "go", "", "with -go-defs and -go-module, the go command that builds the Go glue (default: $CSDFBMC_GO, else go on the PATH)")
		pyodide := flags.String("pyodide", DefaultPyodide, "with -checks, URL of the directory holding pyodide.js, which the page loads to run csdfirbmc")

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfreplwebcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfreplwebcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		glue, err := goGlueOf(goGlue, func() (string, error) { return csdfbmc.GoCache(inout.Env) }, &checker)
		if err != nil {
			return nil, fmt.Errorf("csdfreplwebcmd.NewParseOptionsFunc: %w", err)
		}
		if glue == nil {
			if err := tools.ValidateCheckerOptions(checker); err != nil {
				return nil, fmt.Errorf("csdfreplwebcmd.NewParseOptionsFunc: %w", err)
			}
		}
		if checker.Evaluator != "" {
			return nil, errors.New("csdfreplwebcmd.NewParseOptionsFunc: -evaluator starts a command, which a browser cannot; give the glue as a Python module with -evaluator-module")
		}

		tscArgv, err := tsc()
		if err != nil {
			return nil, fmt.Errorf("csdfreplwebcmd.NewParseOptionsFunc: %w", err)
		}
		argv, err := SplitCommandLine(*pumlExec)
		if err != nil {
			return nil, fmt.Errorf("csdfreplwebcmd.NewParseOptionsFunc: -puml-exec: %w", err)
		}
		if flags.NArg() != 1 {
			return nil, errors.New("csdfreplwebcmd.NewParseOptionsFunc: exactly one CSDF file is required")
		}

		if _, ok := animation.PhrasesOf(*lang); !ok {
			return nil, fmt.Errorf("csdfreplwebcmd.NewParseOptionsFunc: -lang %q: want %s", *lang, strings.Join(animation.Languages(), " or "))
		}
		return &Options{Common: commonOpts, File: flags.Arg(0), PumlExec: argv, TscCmd: tscArgv, Engine: *engine, Checker: checker, GoGlue: glue, Pyodide: *pyodide, Shapes: *shapes, Prose: prose, ProseGlues: proseGlues, Language: *lang}, nil
	}
}

// GoGlueOptions are the Go glue as csdfirbmc go takes it: the directories
// of the definitions (Defs, package defs) and of the checks module
// (Module, package module), the go command that builds them (Go, or ""
// for $CSDFBMC_GO, else go on the PATH), and where they are kept built
// (Cache).
type GoGlueOptions struct {
	Defs, Module, Go, Cache string
}

// goGlueOf is the Go glue -go-defs, -go-module, -go and -go-cache give,
// nil when none is, kept in defaultCache unless -go-cache says otherwise,
// with checker set to ask it; it refuses a glue given in part, or with a
// checks module or a glue of Python.
func goGlueOf(o GoGlueOptions, defaultCache func() (string, error), checker *bmc.Checker) (*GoGlueOptions, error) {
	if o == (GoGlueOptions{}) {
		return nil, nil
	}
	if o.Cache == "" {
		cache, err := defaultCache()
		if err != nil {
			return nil, err
		}
		o.Cache = cache
	}
	switch {
	case o.Defs == "" || o.Module == "":
		return nil, errors.New("the Go glue needs both -go-defs and -go-module, as csdfirbmc go takes <defs-dir> <module-dir>")
	case checker.Checks != "" || checker.Evaluator != "" || checker.EvaluatorModule != "":
		return nil, errors.New("give the Go glue (-go-defs, -go-module) or -checks with -evaluator-module, not both: -go-module is the checks module of the Go glue")
	}
	checker.GoModule = o.Module
	return &o, nil
}

// proseFiles are the values of -prose, LANG=FILE, the file by its language.
type proseFiles map[string]string

func (p proseFiles) String() string {
	var parts []string
	for _, lang := range slices.Sorted(maps.Keys(p)) {
		parts = append(parts, lang+"="+p[lang])
	}
	return strings.Join(parts, " ")
}

func (p proseFiles) Set(v string) error {
	lang, file, ok := strings.Cut(v, "=")
	if !ok || file == "" {
		return fmt.Errorf("want LANG=FILE, such as ja=diagram_ja.puml, not %q", v)
	}
	if _, ok := animation.PhrasesOf(lang); !ok {
		return fmt.Errorf("unknown language %q in %q (want %s)", lang, v, strings.Join(animation.Languages(), " or "))
	}
	if seen, ok := p[lang]; ok {
		return fmt.Errorf("%s is already the prose in %s", seen, lang)
	}
	p[lang] = file
	return nil
}
