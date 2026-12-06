package csdfeventscmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

type Options struct {
	Common     *tools.CommonOptions
	OnlyCommon bool
	Fields     bool
	Format     Format
	Files      []string
}

// Format is how the entries are written.
type Format string

const (
	// FormatText writes an entry per line.
	FormatText Format = "text"
	// FormatTSV writes the column "event" and an entry per row, as CSV with a
	// tab delimiter.
	FormatTSV Format = "tsv"
)

func parseFormat(s string) (Format, error) {
	switch f := Format(s); f {
	case FormatText, FormatTSV:
		return f, nil
	}
	return "", fmt.Errorf("unknown format %q (want text or tsv)", s)
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfevents", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfevents [options] <file1.puml> [file2.puml] ...

Prints the channels used across one or more Composable State Diagrams: what
csdfparallel -sync synchronises on and csdfhide -channels hides. Diagrams are
read as csdfparallel reads them; a clause in the old syntax (@opaque,
@[from := to]) is refused. The channels are sorted, one per line.

With -fields it prints each visible event instead: the channel and a field of
each direction in order, ?x for one it receives and !x for one it sends, as
csdftracechk -match exact reads an event and csdftranstable names its columns.
Edges of one channel with other directions are other events; tau is never
printed. An event is named after the first edge of its shape in the first file
that has one, each field made fresh, as csdftranstable makes it, against the
state variables of that file and the names fields of other positions of its
edges of that shape have. The events are sorted by channel, then by the
directions of their fields, "!" before "?" and fewer fields first.

With -only-common, what is printed is what every file has: a channel some edge
of every file is on, or with -fields an event of a shape some edge of every
file has.

With -format tsv the output is a TSV whose header is the column "event" and
each of whose rows is one entry, written as CSV with a tab delimiter: the form
of the event column of a trace TSV, which csdftracechk's tools read.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfevents a.puml
  $ csdfevents -only-common a.puml b.puml
  $ csdfevents -fields -format tsv a.puml b.puml
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		onlyCommon := flags.Bool("only-common", false, "show only the channels, or with -fields the events, common to all files")
		fields := flags.Bool("fields", false, "show each event with its fields instead of its channel")
		formatName := flags.String("format", string(FormatText), "output format: text or tsv")

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfeventscmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfeventscmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		files := flags.Args()
		if len(files) < 1 {
			return nil, fmt.Errorf("csdfeventscmd.NewParseOptionsFunc: too few arguments")
		}
		if *onlyCommon && len(files) < 2 {
			return nil, fmt.Errorf("csdfeventscmd.NewParseOptionsFunc: -only-common requires at least 2 files")
		}

		format, err := parseFormat(*formatName)
		if err != nil {
			return nil, fmt.Errorf("csdfeventscmd.NewParseOptionsFunc: %w", err)
		}

		return &Options{
			Common:     commonOpts,
			OnlyCommon: *onlyCommon,
			Fields:     *fields,
			Format:     format,
			Files:      files,
		}, nil
	}
}
