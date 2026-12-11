package csdfpromotecmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/composition"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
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
		return toolglue.WithComposing(opts.Glue, inout, func(composing rendering.Composing) error {
			return mainFormula(opts, composing, inout)
		})
	}
}

// mainFormula expands the promotion with csdf/core and prints it, its
// clauses read and written as composing says.
func mainFormula(opts *Options, composing rendering.Composing, inout *cli.ProcInout) error {
	tree, err := coreio.ReadDiagram(opts.Path, bytes.NewReader(opts.Bytes), opts.Base)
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
		loaded, err := coreio.LoadTemplates(bytes.NewReader(text))
		if err != nil {
			return fmt.Errorf("csdfpromotecmd.NewMainFunc: %s: %w", opts.Template, err)
		}
		templates = &loaded
	}

	expansion, err := composition.Expand(composing, opts.Path, tree, opts.PostMode)
	var sent *core.SentInputError
	if errors.As(err, &sent) {
		return &tools.ExitStatusError{Status: 2, Message: sent.Error()}
	}
	var conflict *core.DirectiveConflict
	if errors.As(err, &conflict) && conflict.Directive == cst.PostModeMarker {
		return &tools.ExitStatusError{Status: 2, Message: conflict.Error()}
	}
	if err != nil {
		return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
	}
	if err := report(inout.Stderr, expansion.Warnings, opts.Werror); err != nil {
		return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
	}
	if opts.LintOnly {
		return nil
	}

	expansion.Read.Name = tools.GeneratedBy("csdfpromote", opts.Args)
	if opts.Output == OutputJSON {
		raw, err := expansion.JSON(composing)
		if err != nil {
			return fmt.Errorf("csdfpromotecmd.NewMainFunc: %w", err)
		}
		fmt.Fprintln(inout.Stdout, string(raw))
		return nil
	}
	var text string
	if templates != nil {
		text, err = expansion.Glossed(composing, *templates)
	} else {
		text, err = expansion.PUML(composing)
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
