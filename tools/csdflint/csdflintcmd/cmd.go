package csdflintcmd

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rewrite"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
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
			return lint.WriteCatalog(inout.Stdout, "")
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
			rules = append(rules, glueRule(c, func(err error) { glueErr = errors.Join(glueErr, err) }))
		}

		var findings []lint.Finding
		g := csdfbmc.GlueCommand{Evaluator: opts.Evaluator, EvaluatorModule: opts.EvaluatorModule, Python: opts.Python}
		err := tools.WithLift(g, inout, func(lift coreio.Lift) error {
			inputs := make([]*lint.Input, 0, len(opts.Inputs))
			for _, input := range opts.Inputs {
				in, err := lint.NewInput(input.Name, input.Bytes, lift)
				if err != nil {
					return &tools.ExitStatusError{Status: 2, Message: err.Error()}
				}
				var unlifted *rendering.Error
				if errors.As(in.ParseErr, &unlifted) {
					return fmt.Errorf("%s: %w", input.Name, in.ParseErr)
				}
				inputs = append(inputs, in)
			}
			findings = lint.RunAll(rules, inputs)
			return nil
		})
		if err != nil {
			return err
		}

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

// startGlue starts the glue -evaluator or -evaluator-module names, its
// errors on the tool's standard error.
func startGlue(opts *Options, inout *cli.ProcInout) (*glue.Client, error) {
	return csdfbmc.StartGlue(csdfbmc.GlueCommand{Evaluator: opts.Evaluator, EvaluatorModule: opts.EvaluatorModule, Python: opts.Python}, inout.Env, inout.Stderr)
}

// glueRule is the rule of the language of the glue c: atom-not-in-language
// asking c, its failures to fail, when c answers lint, and
// atom-language-unchecked when it does not.
func glueRule(c *glue.Client, fail func(error)) lint.Rule {
	if !c.Supports("lint") {
		return lint.AtomLanguageUncheckedRule{Language: c.Language()}
	}
	return lint.AtomNotInLanguageRule{
		Lint: func(atom clause.AtomWire, role lint.Role) (string, error) { return c.Lint(atom, string(role)) },
		Fail: fail,
	}
}

// rewriteInput prints the one input rewritten through the glue opts names
// (csdfbmc.Rewrite); a *rendering.Error ends it with exit 2.
func rewriteInput(opts *Options, inout *cli.ProcInout) error {
	input := opts.Inputs[0]
	var out string
	var err error
	if opts.Go {
		out, err = rewrite.Rewrite(string(input.Bytes), gomarkers.Glue{}, gomarkers.Reads)
	} else {
		out, err = csdfbmc.Rewrite(csdfbmc.GlueCommand{Evaluator: opts.Evaluator, EvaluatorModule: opts.EvaluatorModule, Python: opts.Python}, inout.Env, inout.Stderr, string(input.Bytes))
	}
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
