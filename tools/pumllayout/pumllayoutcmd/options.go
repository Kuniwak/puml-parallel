package pumllayoutcmd

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

type Options struct {
	Common *tools.CommonOptions
	Bytes  []byte
	// Path is the path of the file read, "" for standard input.
	Path string
	// Base is the directory the !include lines of the diagram are read
	// relative to.
	Base string
	// Direction is the way the ranks go, "" for the way the diagram says.
	Direction state.Direction
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("pumllayout", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: pumllayout [options] [file.puml|file.png]

(beta) Lays out a state diagram written in the subset of PlantUML the diagrams of
this repository are drawn in, and prints the drawing laid out as JSON
("kind": "puml-layout", version 2): each state, edge, note and the title as
a group of the shapes that draw it, at its place, each shape but text naming
its part, unpainted; and the PlantUML it is laid out from, with the text
each !include read. pumllayoutsvg writes it as SVG, painting each part,
and a web page can draw it the same way without laying it out again.

It reads what PlantUML draws of a diagram, so a diagram csdfdecorate writes
reads as one written by hand: a label's Creole is drawn as PlantUML draws
it, notes, composite states and a title are drawn, an !include is read,
and a line in a CSDF-IGNORE region is read as any other. A state variable
(a description "x ; T") is written "x : T", in the colour of the text:
colouring is csdfdecorate's. A label keeps clear of every state and every other
label; a state's self-loops each go out to a label of their own.
A line it reads but does not draw, such as skinparam, is warned of.
A file argument, a "-" argument, and standard input are all equivalent.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ pumllayout diagram.puml | pumllayoutsvg > diagram.svg
  $ csdfdecorate -lang ja diagram.puml | pumllayout -base . -direction LR | pumllayoutsvg > diagram.svg
  $ csdfreplweb -puml-exec "sh -c 'csdfdecorate | pumllayout | pumllayoutsvg'" diagram.puml > diagram.html
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		base := flags.String("base", "", "directory the !include lines are read relative to (default: the file's, else the current one)")
		direction := flags.String("direction", "", "the way the ranks go, TB (top to bottom) or LR (left to right) (default: as the diagram says)")

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("pumllayoutcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("pumllayoutcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}
		dir := state.Direction(*direction)
		if dir != "" && dir != state.TopToBottom && dir != state.LeftToRight {
			return nil, fmt.Errorf("-direction must be TB or LR, not %q", *direction)
		}

		path, bs, err := toolinput.ValidateArgsAsFileInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("pumllayoutcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		b := *base
		if b == "" {
			b = "."
			if path != "" {
				b = filepath.Dir(path)
			}
		}
		return &Options{Common: commonOpts, Bytes: bs, Path: path, Base: b, Direction: dir}, nil
	}
}
