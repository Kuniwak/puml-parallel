package csdflintcmd

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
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

		var glueErr error
		glueRules := &glueRulesByLanguage{glue: opts.Glue, inout: inout, rules: map[string][]lint.Rule{}, fail: func(err error) { glueErr = errors.Join(glueErr, err) }}
		defer glueRules.close()

		var findings []lint.Finding
		err := tools.WithSpelling(opts.Glue.Glues, inout, func(lift coreio.Lift, spell core.Spell) error {
			sources := make([]lint.Source, 0, len(opts.Inputs))
			for _, input := range opts.Inputs {
				sources = append(sources, lint.Source{File: input.Name, Content: input.Bytes})
			}
			inputs, err := lint.ReadInputs(sources, lift)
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
			for _, in := range inputs {
				rules, err := glueRules.of(in)
				if err != nil {
					return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %s", in.File, tools.UserFacingError(err, false))}
				}
				findings = append(findings, lint.Run(append(lint.DefaultRules(spell), rules...), in)...)
			}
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

// rewriteInput prints the one input rewritten through the glue opts names
// (csdfbmc.Rewrite); a *rendering.Error ends it with exit 2.
func rewriteInput(opts *Options, inout *cli.ProcInout) error {
	input := opts.Inputs[0]
	out, err := csdfbmc.Rewrite(opts.Glue, inout.Env, inout.Stderr, string(input.Bytes))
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

// glueRulesByLanguage are the rules of the glue of each language the inputs
// record (lint.GlueRules), the glue started once for its language, given
// or its default; lint.NoGlueRules of a language recorded whose glue is
// not found,
// so one run lints whatever it can and says what it did not.
type glueRulesByLanguage struct {
	glue   csdfbmc.RenderingGlue
	inout  *cli.ProcInout
	rules  map[string][]lint.Rule
	fail   func(error)
	closes []func() error
}

// of are the glue rules of the language in records, "" for none.
func (g *glueRulesByLanguage) of(in *lint.Input) ([]lint.Rule, error) {
	language := ""
	if in.Diagram != nil && in.Diagram.Language != nil {
		language = in.Diagram.Language.Name
	}
	if rules, ok := g.rules[language]; ok {
		return rules, nil
	}
	c, closeGlue, err := csdfbmc.LintGlue(g.glue, language, g.inout.Env, g.inout.Stderr)
	var notFound *csdfbmc.GlueNotFoundError
	if errors.As(err, &notFound) {
		// A file recording no language has nothing to check its atoms
		// against, until such a file is refused (#427).
		if language == "" {
			g.rules[language] = nil
			return nil, nil
		}
		g.rules[language] = lint.NoGlueRules(language, notFound.Error())
		return g.rules[language], nil
	}
	if err != nil {
		return nil, err
	}
	g.closes = append(g.closes, closeGlue)
	g.rules[language] = lint.GlueRules(c, g.fail)
	return g.rules[language], nil
}

// close ends every glue started.
func (g *glueRulesByLanguage) close() {
	for _, c := range g.closes {
		c()
	}
}
