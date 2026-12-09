package csdfimplcmd

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

// Options are the options of csdfimpl: Lang, the language of the program;
// Package, the name of its package; Bytes, the diagram.
type Options struct {
	Common *tools.CommonOptions
	// Glue names the glue lifting the markers of a language other than go.
	Glue    gluelaunch.GivenGlues
	Lang    string
	Package string
	// Tree is whether the input is a composition tree, not a diagram.
	Tree bool
	// Main is whether the program has a function main that plays its
	// environment on the console, Outputs the channels it takes at all
	// times.
	Main    bool
	Outputs []string
	// Formal are the files of the formal twins of the diagram, by their
	// languages.
	Formal map[string]string
	// Path is the file the diagram or tree is read from, "" for standard
	// input, and Base the directory the REFER paths of a tree are resolved
	// against.
	Path  string
	Base  string
	Bytes []byte
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// languages are the languages csdfimpl writes a program in.
var languages = []string{"go"}

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfimpl", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfimpl -lang go [options] [file.puml|file.png]
       csdfimpl -lang go -tree [options] [tree.json]

Prints a program that implements a Composable State Diagram: a process
taking the events of the diagram, in the language -lang gives. Only go is
written yet.

The Go program is one file. The function Start<Name>, Name the diagram's
name (its file's when it has none, System for standard input) as an
exported Go identifier, starts the process in a goroutine and gives the
party of its environment, which takes part in every event of the process
but tau. Events
happen through the runtime the file carries (Network, Party, Offer): a party
offers a choice of events and blocks until one happens, and an event happens
when every party of its channel offers it with values every one of them
admits, so a guard reading a field received is kept as the diagram keeps it.
A field an offer sends is Is(value), one it receives Any. The values of the
types the diagram names (a state variable's, a field's) are the Go types of
those names, which another file of the package declares; any is any, and
K ⇸ V is map[K]V.

A guard and a post are translated when they are formal: @eq, @ne, @in,
@notin, @empty, @exists and entries m[k], and in a post an equality giving a
variable or an entry after the step its value, @update, @empty, @frame and
@notin of a map after the step. A conjunct reading an entry its map has not
is false. An @exists ranges over the values ValuesOf<Type> gives, as another
file of the package declares it. A variable a post leaves free keeps its
value, and a conjunct of a post that reads no value after the step is
checked with the guard. Every other conjunct is an atom, and calls a
function of its holes, its stub: a predicate for a guard atom, and for a
post atom a function from the values before the step it reads to those
after it. Atoms written alike call one stub, named after
the line of the first. A stub panics with the text of its atom, and says
the clauses of its edges in the formal twins, until its body is written.

A promoted diagram is read as csdfpromote expands it. An end edge whose
guard holds offers Tick, and the process returns once it happens; a tree
terminates once all its processes do.

The environment of the program sends each value as a value of the Go type
of its field, and only values of the type the diagram means; on a channel
it does not hide, it fixes a field no process sends.

-formal LANG=FILE gives a formal twin of the diagram: the same diagram but
for its clauses, written in LANG, the same states, variables, channels and
start state, and the same edges and end edges in the same order; csdfimpl
refuses it, naming the first difference, otherwise. Give it once per
language. The clauses of the twin in the language of the program are those
the program is generated from, and each of its atoms is the body of its
stub: in Go, a guard atom is an expression and a post atom $x' == e. The
twins in other languages are shown on the stubs.

With -tree, the input is a composition tree (docs/COMPOSITION_TREE.md)
instead: each REFER is a process of its own, run in a goroutine, and its
parallels and hidings decide which processes take part in an event, as
csdfcompplantuml composes them. Start<Name> is named after the
tree's file (System for standard input), and gives the party of the
environment, which takes part in every event the tree does not hide. The
REFER paths are resolved as csdfcompplantuml resolves them; -base overrides it. A
formal twin of a tree is a tree of the same shape whose REFERs name the
formal twins of the diagrams, its paths resolved against its own
directory. A field of a hidden channel that no process under the hiding
is sure to send takes a value of its type, of those ValuesOf<Type> gives,
that every guard admits.

With -main, the program has a function main that plays its environment on
the console: it takes the event each line of the standard input writes,
one at a time, and at all times the events on the channels -output names,
and ✓, and writes every event that happens as a line of the same form,
exiting once ✓ happens. A line is a channel and the value of each field in
JSON, or _ for any value: s1 9.

A file argument, a "-" argument, and standard input are all equivalent.

`+toolglue.LiftUsage+`
Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfimpl -lang go -package clock clock.puml > clock.go
  $ csdfimpl -lang go -formal go=counter_go.puml -formal python=counter_formal.puml counter.puml > counter.go
  $ csdfimpl -lang go -tree -package system -formal go=system_go.json system.json > system.go
  $ csdfimpl -lang go -tree -main -output out -formal go=sort.json sort.json > sort.go

See examples/csdfimpl/ for diagrams to run it on.
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		lang := flags.String("lang", "", "the language of the program: go")
		pkg := flags.String("package", "main", "the name of the package of the program")
		tree := flags.Bool("tree", false, "read the input as a composition tree (docs/COMPOSITION_TREE.md), not a diagram")
		main := flags.Bool("main", false, "give the program a function main that plays its environment on the console")
		outputFlag := flags.String("output", "", "semicolon-separated list of the channels the console of -main takes at all times, and says")
		baseFlag := flags.String("base", "", `directory the REFER paths of a composition tree are resolved against (default: the directory of the tree file, or "." for standard input)`)
		formal := formalFiles{}
		flags.Var(formal, "formal", "LANG=FILE: a formal twin of the diagram, the same but for its clauses, written in LANG, such as go or python; repeat it for each language")

		var glue gluelaunch.GivenGlues
		toolglue.DeclareLiftOptions(flags, &glue)
		toolglue.DeclarePythonOption(flags, &glue.Python)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfimplcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfimplcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		if !slices.Contains(languages, *lang) {
			return nil, languageError{lang: *lang}
		}

		outputs, err := tools.ParseChannels(*outputFlag)
		if err != nil {
			return nil, fmt.Errorf("csdfimplcmd.NewParseOptionsFunc: -output: %w", err)
		}
		if len(outputs) > 0 && !*main {
			return nil, outputsError{}
		}

		path, bs, err := toolinput.ValidateArgsAsFileInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdfimplcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		base := *baseFlag
		if base == "" {
			base = csdf.BaseDirOf(path)
		}

		return &Options{Glue: glue, Common: commonOpts, Lang: *lang, Package: *pkg, Tree: *tree, Main: *main, Outputs: outputs, Formal: formal, Path: path, Base: base, Bytes: bs}, nil
	}
}

// languageError says -lang names no language csdfimpl writes.
type languageError struct{ lang string }

func (e languageError) Error() string {
	if e.lang == "" {
		return "-lang is required: go"
	}
	return fmt.Sprintf("-lang %s: csdfimpl writes no program in %s yet (only go)", e.lang, e.lang)
}
func (languageError) UserFacing() {}

// outputsError says -output is given without -main.
type outputsError struct{}

func (outputsError) Error() string {
	return "-output names the outputs of -main, which is not given"
}
func (outputsError) UserFacing() {}

// formalFiles are the values of -formal, LANG=FILE, the file by its
// language.
type formalFiles map[string]string

func (f formalFiles) String() string {
	var parts []string
	for _, lang := range slices.Sorted(maps.Keys(f)) {
		parts = append(parts, lang+"="+f[lang])
	}
	return strings.Join(parts, " ")
}

func (f formalFiles) Set(v string) error {
	lang, file, ok := strings.Cut(v, "=")
	if !ok || lang == "" || file == "" {
		return fmt.Errorf("want LANG=FILE, such as go=diagram_go.puml, not %q", v)
	}
	if seen, ok := f[lang]; ok {
		return fmt.Errorf("%s is already the formal twin in %s", seen, lang)
	}
	f[lang] = file
	return nil
}
