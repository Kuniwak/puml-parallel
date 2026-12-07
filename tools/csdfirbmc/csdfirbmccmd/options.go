package csdfirbmccmd

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// Options are the launcher's own; everything after them is the checker's.
type Options struct {
	Common *tools.CommonOptions
	// Python is the interpreter to run, when the user named one.
	Python string
	// Args go to the checker as they are.
	Args []string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

const usage = `Usage: csdfirbmc [launcher options] <diagram.json> (<checks.json> | <checks.py>) [--evaluator LANG=CMD... | --evaluator-module MODULE] [checker options]

Runs csdfirbmc, the bounded model checker, on a diagram as csdfpromote -format
json prints it, plain or expanded, its clauses as formulas: the checker evaluates the builtins and ∃, the atoms the checks
module declares are functions of the environment, and every other atom is
read through a glue of the evaluator protocol. The checker is Python
(standard library only, 3.11 or later); this binary carries its sources and
runs them with the python3 on the PATH, so a release needs no checkout. The
launcher reads its own options first and hands every argument after them to
the checker as it is.

Launcher options:
  -python CMD   the interpreter to run, a path or a name on the PATH (default: $CSDFBMC_PYTHON, else python3)
  -v, -version  show version
  -h            show this help
  -debug        debug mode
  -silent       silent mode

Checker options (the checker's --help lists them in full):
  --evaluator LANG=CMD read every atom the environment does not declare
                       through the glue of the language LANG the diagram
                       records, which CMD starts and which speaks the
                       evaluator protocol; repeatable, once for each
                       language; with none given for the diagram's
                       language, csdfglue-LANG on the PATH; a diagram
                       recording no language takes the one glue given
  --evaluator-module MODULE
                       in place of --evaluator, a glue written in Python
                       loaded in-process; "csdfbmc.python_glue DEFS.py..."
                       reads atoms written in Python
  --max-states N       stop after this many states (default 100000)
  --env NAME=true|false
                       give the declared function NAME the value true or
                       false (repeatable)
  --avoid EVENT        also report the cycles that never perform EVENT
  --within STATE       with --avoid, look among these control states only
  --first              stop at the first deadlock or broken invariant
  --all                list every finding instead of one per shape with a count
  --json               print the result as JSON
  --jobs N             expand the states in N worker processes; the
                       result is the same as with one
  --stats              say per edge how many values it tried and checked,
                       and what ranged over its type
  --progress SECONDS   say on stderr every SECONDS how far the walk (or
                       the random walks) got (default 30; 0 says nothing)
  --checkpoint FILE    write the walk to FILE as it goes, every
                       --checkpoint-every SECONDS (default 60)
  --resume FILE        take up the walk a --checkpoint wrote to FILE
  --random-walk        take --walks N walks (default 1000) at random, up to
                       --max-depth D steps (default 1000), each step as
                       likely as its event's weight (--weight-tsv FILE,
                       default 1), drawn by --seed S: findings deep, never
                       that there are none

The checks data, a JSON object (told from a checks module by its content,
as a diagram's JSON is from its text, not by its name), gives the types, the
symmetric types, the ghosts, the invariants and the environment, each
function it names given by the DEFS of the glue and asked of it with the
checks request (docs/GLUE_COMMANDS.md, Checks data and checks code):

  {"csdf-checks": 1, "types": {"ID": {"sample": {"values": ["a", "b"], "beyond": {"values": ["c"]}}}},
   "symmetric": ["ID"], "invariants": [{"name": "small", "holds": "small"}]}

The data goes to every glue answering checks, so that its atoms read the
types by type_values; a glue that does not answer checks may take only
data naming no function.

The checks module, a Python file, defines TYPES (a type the diagram declares -> its finite
values; TYPEOF is refused, the diagram declaring every type) and, when
wanted, ENVIRONMENT (declares the atoms that
are functions of the environment, each named by its atom's text with its
holes as $_0, $_1, ... -> True, False, a pure
function of its arguments in order, or None to leave it to --env),
GHOSTS and INVARIANTS. A variable no post determines ranges over
its type. A run reports the given functions, which reproduce it; a
declared function nothing gives is refused, never chosen.

"csdfirbmc next <diagram.json> <checks.py> [--evaluator LANG=CMD... |
--evaluator-module MODULE] (--initial | --state JSON --edge N)" answers what a REPL asks at a
value prompt: the values the clauses admit for the start state, or after the
N-th outgoing edge of the given runtime state, as
{"candidates": [{"params": {...}, "values": [...]}, ...]}. csdfrepl and
csdfrepld call it when given -checks.

"csdfirbmc shapes <diagram.json> [<checks.py>]" prints what the diagram's clauses, written
in Python, reveal of the values of its types, read from their syntax alone:
{"types": {TYPE: NODE}, "vars": {VARIABLE: TYPE}, "declared": [TYPE]}, a NODE being
{"kind": "record", "fields": {ATTRIBUTE: NODE}}, {"kind": "collection",
"items": NODE} or {"kind": "scalar"} with the "examples" it is compared with
and "numeric": true when it is ordered or computed with. An attribute no
clause reads is absent. Given the checks module, each type its TYPES gives
takes its shape from TYPES instead: a record as its fields, finitely many
values as a scalar with all of them as "values", and is listed in
"declared". csdfreplweb -shapes shows it
to testers.

"csdfirbmc go [-cache DIR] [-source FILE] [next] <diagram.json> <defs-dir>
<module-dir> [checker options]", experimental, compiles atoms written in Go
(docs/GO_GLUE.md) with the walk into one executable and runs it; it needs
go on the PATH and takes --max-states, --env, --all, --json, --cone,
--por, --symmetry and --stats. With next, it answers as csdfirbmc next does, taking --initial, or
--state and --edge, and --env.

SIGINT or SIGTERM stops the walk where it is: it reports what it found until
then and writes its last --checkpoint, so "timeout 2h csdfirbmc ..." bounds a
run by time.

The exit status is the checker's: 0 when nothing was found, 1 when a
deadlock, tau cycle, broken invariant or avoiding cycle was, 2 when the
inputs could not be read. The sources are unpacked once per version under
$CSDFBMC_CACHE, or the user cache directory.

Examples:
  $ csdfpromote -format json examples/csdfirbmc/printer_formal.puml > printer.json
  $ csdfirbmc printer.json examples/csdfirbmc/printer_formal_defs.py \
      --evaluator-module "csdfbmc.python_glue examples/csdfirbmc/printer_formal_defs.py"
  $ csdfirbmc printer_retry.json checks.py --evaluator-module "csdfbmc.python_glue checks.py" --avoid 完了 --within printing --json
  $ csdfpromote -format json GLOBAL.puml > global.json
  $ csdfirbmc global.json checks.py --evaluator-module csdfbmc.python_glue --avoid DONE

See examples/csdfirbmc/ for diagrams to run it on.
`

// NewParseOptionsFunc reads the launcher's options by hand rather than with
// flag: the checker's options start with "--" too, and flag would have to be
// taught every one of them to leave them alone.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		var raw tools.CommonRawOptions
		opts := &Options{}
		i := 0
		for ; i < len(args); i++ {
			a := args[i]
			switch {
			case a == "-h" || a == "-help" || a == "--help":
				fmt.Fprint(inout.Stderr, usage)
				return &Options{Common: tools.CommonOptionsHelp}, nil
			case a == "-v":
				raw.ShortVersion = true
			case a == "-version":
				raw.Version = true
			case a == "-debug":
				raw.Debug = true
			case a == "-silent":
				raw.Silent = true
			case a == "-python":
				if i+1 >= len(args) {
					return nil, fmt.Errorf("csdfirbmccmd.NewParseOptionsFunc: -python needs an interpreter")
				}
				i++
				opts.Python = args[i]
			case strings.HasPrefix(a, "-python="):
				opts.Python = strings.TrimPrefix(a, "-python=")
			default:
				goto rest // the rest is the checker's
			}
		}
	rest:
		common, err := tools.ValidateCommonOptions(&raw)
		if err != nil {
			return nil, fmt.Errorf("csdfirbmccmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		opts.Common = common
		if common.Version {
			return opts, nil
		}
		opts.Args = args[i:]
		if len(opts.Args) == 0 {
			fmt.Fprint(inout.Stderr, usage)
			return nil, fmt.Errorf("csdfirbmccmd.NewParseOptionsFunc: too few arguments")
		}
		return opts, nil
	}
}
