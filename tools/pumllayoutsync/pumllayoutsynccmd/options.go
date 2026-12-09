package pumllayoutsynccmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/Kuniwak/puml-parallel/v14/puml/layoutsync"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

type Options struct {
	Common    *tools.CommonOptions
	Bytes     []byte
	Rewrite   bool
	ListRules bool
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("pumllayoutsync", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: pumllayoutsync [options] [layout.json]

(beta) Checks a drawing pumllayout laid out, edited or not, against the
PlantUML it carries, and writes what differs as a TSV table with the columns
file, start_line, end_line, rule, severity and message, as csdflint does; the
lines are those of the source, the file the name it was read by ("" for
standard input) or that of the file an !include line read. A state is
matched by its qualified name; an edge by the names of its ends, first with
an edge of the same label, then, of those left, in the order written, so
that edges swapped keep their routes and an edge relabelled keeps its
route. A note and the title are not checked. A line of the source read but not drawn, such as skinparam, is warned of
on standard error, as pumllayout does. A file argument, a "-" argument, and
standard input are all equivalent.

The rules, each an ERROR (also printed by pumllayoutsync -list-rules):

`)
			_ = lintreport.WriteCatalog(w, "  ", layoutsync.Catalog()) // the usage has nowhere to report a failed write
			fmt.Fprintf(w, `
With -rewrite, it writes instead the drawing made to agree with its source,
as JSON, moving as little as it can: what the source lacks is removed,
moving nothing else; a label outdated is replaced where it was, or beside
the middle of its line when it had none; and what the drawing lacks is
added below what its composite state draws, or below the drawing, the
composite state growing and what is below it moving down, an edge added
drawn straight. Rewriting a drawing rewritten changes nothing.

Exits 1 when it finds anything, unless -rewrite, and 2 when the input is no
drawing of the version pumllayout writes, carries no source, has its ranks
go neither TB nor LR, draws a state twice, has a group of a class no
drawing has, or a link at a state it does not draw.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ pumllayout diagram.puml > layout.json && pumllayoutsync layout.json
  $ pumllayoutsync -rewrite layout.json > mended.json
`)
		}

		listRules := flags.Bool("list-rules", false, "list the rules and exit")
		rewrite := flags.Bool("rewrite", false, "write the drawing made to agree with its source instead of what differs")
		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("pumllayoutsynccmd.NewParseOptionsFunc: parse failed: %w", err)
		}
		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("pumllayoutsynccmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}
		// The catalog is about the tool and not about any input, so it does not
		// wait on standard input.
		if *listRules {
			return &Options{Common: commonOpts, ListRules: true}, nil
		}
		_, bs, err := toolinput.ValidateArgsAsFileInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("pumllayoutsynccmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		return &Options{Common: commonOpts, Bytes: bs, Rewrite: *rewrite}, nil
	}
}
