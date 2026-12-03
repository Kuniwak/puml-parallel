package csdflintcmd

import (
	"errors"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v12/cli"
	"github.com/Kuniwak/puml-parallel/v12/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v12/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v12/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v12/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v12/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v12/tools"
	"github.com/Kuniwak/puml-parallel/v12/version"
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
			writeCatalog(inout.Stdout, "")
			return nil
		}

		if opts.Rewrite {
			return rewriteInput(opts, inout)
		}

		rules := lint.DefaultRules()
		var glueErr error
		if opts.Evaluator != "" || opts.EvaluatorModule != "" {
			c, err := startGlue(opts, inout)
			if err != nil {
				return &tools.ExitStatusError{Status: 2, Message: err.Error()}
			}
			defer c.Close()
			rules = append(rules, lint.AtomNotInLanguageRule{
				Lint: func(atom clause.AtomWire, role lint.Role) (string, error) { return c.Lint(atom, string(role)) },
				Fail: func(err error) { glueErr = errors.Join(glueErr, err) },
			})
		}

		inputs := make([]*lint.Input, 0, len(opts.Inputs))
		for _, input := range opts.Inputs {
			inputs = append(inputs, lint.NewInput(input.Name, input.Bytes))
		}
		findings := lint.RunAll(rules, inputs)

		if err := lint.WriteTSV(inout.Stdout, findings); err != nil {
			return fmt.Errorf("csdflintcmd.NewMainFunc: %w", err)
		}

		if glueErr != nil {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("-evaluator: the glue failed, so the atoms are not all checked: %v", glueErr)}
		}

		// The findings are written either way: a run that fails still has to say
		// what it found, and the exit status is the verdict on top of them.
		if lint.HasError(findings) {
			return errors.New("csdflintcmd.NewMainFunc: the input has errors")
		}
		return nil
	}
}

// startGlue starts the glue -evaluator or -evaluator-module names, which has
// to answer lint, its errors on the tool's standard error.
func startGlue(opts *Options, inout *cli.ProcInout) (*glue.Client, error) {
	c, err := csdfbmc.StartGlue(csdfbmc.GlueCommand{Evaluator: opts.Evaluator, EvaluatorModule: opts.EvaluatorModule, Python: opts.Python}, inout.Env, inout.Stderr)
	if err != nil {
		return nil, err
	}
	if !c.Supports("lint") {
		c.Close()
		return nil, fmt.Errorf("the %s glue does not answer lint, which csdflint asks of every atom", c.Language())
	}
	return c, nil
}

// rewriteInput prints the one input rewritten through the glue opts names
// (csdfbmc.Rewrite); a *rendering.Error ends it with exit 2.
func rewriteInput(opts *Options, inout *cli.ProcInout) error {
	input := opts.Inputs[0]
	out, err := csdfbmc.Rewrite(csdfbmc.GlueCommand{Evaluator: opts.Evaluator, EvaluatorModule: opts.EvaluatorModule, Python: opts.Python}, inout.Env, inout.Stderr, string(input.Bytes))
	if err != nil {
		var r *rendering.Error
		if errors.As(err, &r) {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %s", input.Name, tools.UserFacingError(err, false))}
		}
		return fmt.Errorf("csdflintcmd.rewriteInput: %s: %w", input.Name, err)
	}
	fmt.Fprint(inout.Stdout, out)
	return nil
}

// writeCatalog writes one line of lint.Catalog per rule, each after indent, so
// -list-rules and the usage list the same rules without either naming one.
func writeCatalog(w io.Writer, indent string) {
	for _, rule := range lint.Catalog() {
		fmt.Fprintf(w, "%s%s: %s\n", indent, rule.ID, rule.Description)
	}
}
