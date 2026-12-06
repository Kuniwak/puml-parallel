package csdfeventscmd

import (
	"encoding/csv"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		diagrams, err := coreio.LoadAll(opts.Files, coreio.NoLift)
		if err != nil {
			return fmt.Errorf("csdfeventscmd.NewMainFunc: %w", err)
		}

		if err := write(inout.Stdout, entriesOf(diagrams, opts), opts.Format); err != nil {
			return fmt.Errorf("csdfeventscmd.NewMainFunc: %w", err)
		}
		return nil
	}
}

// write writes entries in format: a line each as text, or as TSV the column
// "event" of a trace TSV and a row each, written as CSV with a tab delimiter.
func write(w io.Writer, entries []string, format Format) error {
	if format == FormatText {
		for _, entry := range entries {
			fmt.Fprintln(w, entry)
		}
		return nil
	}
	cw := csv.NewWriter(w)
	cw.Comma = '\t'
	records := [][]string{{tracechk.TSVHeader}}
	for _, entry := range entries {
		records = append(records, []string{entry})
	}
	return cw.WriteAll(records)
}

// entriesOf are what csdfevents prints of diagrams: their channels, or with
// -fields their events with fields, all of them or with -only-common those
// common to every diagram.
func entriesOf(diagrams []*core.Diagram, opts *Options) []string {
	if !opts.Fields {
		if opts.OnlyCommon {
			return core.CommonChannels(diagrams)
		}
		return core.AllChannels(diagrams)
	}
	var events []core.Event
	if opts.OnlyCommon {
		events = core.CommonEvents(diagrams)
	} else {
		events = core.AllEvents(diagrams)
	}
	entries := make([]string, len(events))
	for i, e := range events {
		entries[i] = e.Label()
	}
	return entries
}
