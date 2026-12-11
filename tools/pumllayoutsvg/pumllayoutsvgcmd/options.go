package pumllayoutsvgcmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

type Options struct {
	Common *tools.CommonOptions
	Bytes  []byte
	// JSCmd is the command line of the JavaScript runtime that runs the
	// renderer, split into words; the path of the renderer's entry is
	// added as its last word.
	JSCmd []string
}

// DefaultJSCmd is the JavaScript runtime -js-cmd names by default.
const DefaultJSCmd = "node"

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("pumllayoutsvg", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: pumllayoutsvg [options] [layout.json]

(beta) Writes the drawing pumllayout lays out as SVG, each shape as it is laid
out. A state and an edge carry what PlantUML marks its own with
(data-qualified-name, data-entity-1, data-entity-2, data-source-line), so a
page that reads PlantUML's SVG, such as csdfreplweb's, reads this too.
It draws by the renderer a web page runs, puml/svg/render.ts, which it
carries and runs by the JavaScript runtime -js-cmd names.
A file argument, a "-" argument, and standard input are all equivalent.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ pumllayout diagram.puml | pumllayoutsvg > diagram.svg
  $ pumllayoutsvg layout.json > diagram.svg
  $ pumllayoutsvg -js-cmd "deno run" layout.json > diagram.svg
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		jsCmd := flags.String("js-cmd", DefaultJSCmd, "command line of the JavaScript runtime that runs the renderer, given the path of its TypeScript entry as its last argument; it must run TypeScript and read node: modules, as Node (23.6 or later), \"deno run\" and \"bun run\" do")

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("pumllayoutsvgcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("pumllayoutsvgcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		_, bs, err := toolinput.ValidateArgsAsFileInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("pumllayoutsvgcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		argv, err := protocol.SplitCommand(*jsCmd)
		if err != nil {
			return nil, fmt.Errorf("-js-cmd %q: %v", *jsCmd, err)
		}
		return &Options{Common: commonOpts, Bytes: bs, JSCmd: argv}, nil
	}
}
