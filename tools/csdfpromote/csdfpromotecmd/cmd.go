package csdfpromotecmd

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Kuniwak/puml-parallel/v11/cli"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
	"github.com/Kuniwak/puml-parallel/v11/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v11/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v11/tools"
	"github.com/Kuniwak/puml-parallel/v11/version"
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
		composing, closeGlue, err := tools.Composing(opts.Glue, inout)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		defer closeGlue()
		return tools.RenderingExit(mainFormula(opts, composing, inout))
	}
}

// mainFormula expands the promotion with csdf/core and prints it, its
// clauses read and written as composing says.
func mainFormula(opts *Options, composing rendering.Composing, inout *cli.ProcInout) error {
	tree, err := coreio.ReadTreeJSON(opts.Bytes)
	if err != nil {
		return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
	}
	var templates *coreio.Templates
	if opts.Template != "" && opts.Output == OutputJSON {
		return errors.New("csdfpromotecmd.NewMainFunc: -template glosses the PUML output; -format json takes none")
	}
	if opts.Template != "" {
		text, err := os.ReadFile(opts.Template)
		if err != nil {
			return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
		}
		loaded, err := coreio.LoadTemplates(string(text))
		if err != nil {
			return fmt.Errorf("csdfpromotecmd.NewMainFunc: %s: %w", opts.Template, err)
		}
		templates = &loaded
	}

	canonical, warnings, err := coreio.ExpandTreeLifted(tree, opts.Only, composing.Lift)
	if err != nil {
		return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
	}
	if err := report(inout.Stderr, warnings, opts.Werror); err != nil {
		return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
	}
	if opts.LintOnly {
		return nil
	}

	canonical.Name = tools.GeneratedBy("csdfpromote", opts.Args)
	language, err := composing.Language([]*core.Diagram{canonical})
	if err != nil {
		return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
	}
	if opts.Output == OutputJSON {
		canonical.Language = language
		raw, err := core.MarshalDiagram(canonical)
		if err != nil {
			return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
		}
		if raw, err = composing.WriteJSON(raw); err != nil {
			return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
		}
		fmt.Fprintln(inout.Stdout, string(raw))
		return nil
	}
	written, err := composing.Write(canonical, language)
	if err != nil {
		return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
	}
	var text string
	if templates != nil {
		text, err = coreio.WriteGlossedAs(written, canonical, *templates)
	} else {
		text, err = coreio.Write(written)
	}
	if err != nil {
		return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
	}
	fmt.Fprint(inout.Stdout, text)
	return nil
}

// report writes each warning on w; with werror, one of level Warn is an
// error.
func report(w io.Writer, warnings []core.Warning, werror bool) error {
	warned := false
	for _, x := range warnings {
		fmt.Fprintln(w, x)
		warned = warned || x.Level == core.Warn
	}
	if werror && warned {
		return errors.New("the promotion has warnings and -Werror is set")
	}
	return nil
}
