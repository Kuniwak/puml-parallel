package csdfrepldcmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

type Options struct {
	Common *tools.CommonOptions
	Sock   string
	// Glue names the glue lifting the markers of a language other than go.
	Glue csdfbmc.RenderingGlue
	// Checker is what csdfirbmc reads to let every session's value prompts
	// suggest values.
	Checker bmc.Checker
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfrepld", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfrepld [options]

Runs the CSDF REPL daemon. It listens on a Unix domain socket and holds
interactive exploration sessions in memory, which the csdfreplcmd client drives.

`+tools.LiftUsage+`Given -evaluator-go, csdfrepld reads them as without it; -checks with
-evaluator-go is refused, for the Go glue's checker needs its definitions
besides (csdfirbmc go): csdfreplweb -go-defs and -go-module take them.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
The socket path defaults to $%s, then $XDG_RUNTIME_DIR/%s, then <tmp>/%s.

Examples:
  $ csdfrepld
  $ csdfrepld -sock /tmp/csdfrepld.sock
  $ csdfrepld -checks checks.py -evaluator-module csdfbmc.python_glue
  $ csdfrepld -checks checks.py -evaluator-module csdfbmc.python_glue -env '$_0 が 正=true'

With -checks and a glue, value prompts suggest the values the clauses admit,
as csdfirbmc reads them, statevar -pick enters one, and values csdfirbmc does
not admit are refused. Without -checks, values a builtin of the guard or
the post (@eq, @ne, ...) is false of are refused; atoms are not evaluated.
-env is
csdfirbmc's --env, for every session; it has no default. A replay of a
report whose --env gave a function another value, or a value -env does
not give here, is refused.
`, tools.SocketEnv, tools.SocketName, tools.SocketName)
		}

		var sock string
		flags.StringVar(&sock, "sock", "", "path of the Unix domain socket to listen on")
		var glueRaw tools.GlueRawOptions
		tools.DeclareGlueOptions(flags, &glueRaw)
		var checks string
		var env []bmc.Binding
		tools.DeclareChecksOptions(flags, &checks, &env)

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfrepldcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfrepldcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		glue, err := tools.ValidateGlueOptions(&glueRaw)
		if err != nil {
			return nil, fmt.Errorf("csdfrepldcmd.NewParseOptionsFunc: %w", err)
		}
		checker, err := tools.CheckerOf(checks, env, glue)
		if err != nil {
			return nil, fmt.Errorf("csdfrepldcmd.NewParseOptionsFunc: %w", err)
		}

		return &Options{Common: commonOpts, Sock: sock,
			Glue:    glue,
			Checker: checker}, nil
	}
}
