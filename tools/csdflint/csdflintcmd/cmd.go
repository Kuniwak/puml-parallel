package csdflintcmd

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rewrite"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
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

		var glueErr error
		fail := func(err error) { glueErr = errors.Join(glueErr, err) }
		glueRules := gluelaunch.NewLintRules(opts.Glue, inout.Env, inout.Stderr, fail)
		var symmetryRules []lint.Rule
		if opts.Checks != "" {
			judge, err := symmetryJudge(opts.Checks, opts.Glue, inout)
			if err != nil {
				return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("-checks: %s", tools.UserFacingError(err, false))}
			}
			defer func() { fail(judge.Close()) }()
			symmetryRules = lint.SymmetryRules(judge.Judge, fail)
		}

		var findings []lint.Finding
		err := toolglue.WithSpelling(opts.Glue, inout, func(lift coreio.Lift, spell core.Spell) error {
			sources := make([]lint.Source, 0, len(opts.Inputs))
			for _, input := range opts.Inputs {
				sources = append(sources, lint.Source{File: input.Name, Content: input.Bytes, PostMode: opts.PostMode})
			}
			files, err := lint.ReadFiles(sources, lift)
			var unreadable *lint.InputError
			var unlifted *rendering.Error
			switch {
			case errors.As(err, &unreadable):
				return &tools.ExitStatusError{Status: 2, Message: err.Error()}
			case errors.As(err, &unlifted):
				return err
			case err != nil:
				return fmt.Errorf("csdflintcmd.NewMainFunc: %w", err)
			}
			rulesOf := func(in *lint.Input) ([]lint.Rule, error) {
				var recorded *core.Language
				if in.Diagram != nil {
					if err := toolglue.RequireLanguage(in.File, in.Diagram); err != nil {
						return nil, err
					}
					recorded = in.Diagram.Language
				}
				rules, err := glueRules.Of(recorded)
				if err != nil {
					return nil, &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %s", in.File, tools.UserFacingError(err, false))}
				}
				return slices.Concat(lint.DefaultRules(spell), rules, symmetryRules), nil
			}
			for _, file := range files {
				found, err := lint.RunFile(file, rulesOf)
				if err != nil {
					return err
				}
				findings = append(findings, found...)
			}
			return nil
		})
		if err := errors.Join(err, glueRules.Close()); err != nil {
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

// rewriteInput prints the one input rewritten through the glue opts names
// (gluelaunch.Rewrite), recording in each representation recording no
// post mode the one -post-mode gives, or predicate; a -post-mode other
// than the one the diagram records, two representations recording
// different ones and a *rendering.Error end it with exit 2.
func rewriteInput(opts *Options, inout *cli.ProcInout) error {
	input := opts.Inputs[0]
	out, err := gluelaunch.Rewrite(opts.Glue, inout.Env, inout.Stderr, bytes.NewReader(input.Bytes), opts.PostMode)
	if err != nil {
		var r *rendering.Error
		var conflict *core.DirectiveConflict
		var disagreement *rewrite.PostModeDisagreement
		if errors.As(err, &r) || errors.As(err, &conflict) || errors.As(err, &disagreement) {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %s", input.Name, tools.UserFacingError(err, false))}
		}
		return fmt.Errorf("csdflintcmd.rewriteInput: %s: %w", input.Name, err)
	}
	fmt.Fprint(inout.Stdout, out)
	return nil
}

// symmetryJudge is the judge of the declaration of SYMMETRIC of the
// checks data at path, asking the glues given.
func symmetryJudge(path string, given gluelaunch.GivenGlues, inout *cli.ProcInout) (*gluelaunch.SymmetryJudge, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	data, err := toolinput.ReadChecksData(path)
	if err != nil {
		return nil, err
	}
	return gluelaunch.NewSymmetryJudge(given, raw, data, inout.Env, inout.Stderr), nil
}
