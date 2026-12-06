package pumllayoutsynccmd

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/layoutsync"
	"github.com/Kuniwak/puml-parallel/v14/tools"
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
		if opts.ListRules {
			return lintreport.WriteCatalog(inout.Stdout, "", layoutsync.Catalog())
		}
		read, err := layout.ReadDoc(opts.Bytes)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		doc := *read
		if opts.Rewrite {
			return rewrite(doc, inout)
		}
		rows, warnings, err := layoutsync.Check(doc)
		if err != nil {
			return refusal(err)
		}
		tools.WriteWarnings(inout.Stderr, warnings)
		if err := lintreport.WriteTSV(inout.Stdout, rows); err != nil {
			return fmt.Errorf("pumllayoutsynccmd.NewMainFunc: %w", err)
		}
		if lintreport.HasError(rows) {
			return errors.New("pumllayoutsynccmd.NewMainFunc: the drawing differs from its source")
		}
		return nil
	}
}

// refusal is the error of a drawing that cannot be compared with its
// source, telling how to give it one when it carries none.
func refusal(err error) error {
	msg := err.Error()
	if errors.Is(err, layout.ErrNoSource) {
		msg += ": lay it out again with pumllayout"
	}
	return &tools.ExitStatusError{Status: 2, Message: msg}
}

// rewrite writes doc mended, as JSON.
func rewrite(doc layout.Doc, inout *cli.ProcInout) error {
	mended, m, err := layout.Mend(doc)
	if err != nil {
		return refusal(err)
	}
	tools.WriteWarnings(inout.Stderr, m.Warnings)
	raw, err := json.Marshal(mended)
	if err != nil {
		return fmt.Errorf("pumllayoutsynccmd.rewrite: %w", err)
	}
	fmt.Fprintln(inout.Stdout, string(raw))
	return nil
}
