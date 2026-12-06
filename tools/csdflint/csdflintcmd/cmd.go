package csdflintcmd

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/representation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rewrite"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

func NewMainFunc() cli.MainFunc[*Options] {
	// The Go glue is read in-process, beside the glues given.
	inProcess := representation.Glues{gomarkers.Language: gomarkers.Glue{}}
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
			return rewriteInput(opts, inout, inProcess)
		}

		inputs, err := readInputs(opts.Inputs)
		if err != nil {
			return err
		}
		var findings []lint.Finding
		var glueErr error
		failed := func(err error) { glueErr = errors.Join(glueErr, err) }
		err = withGlues(opts, inout, inputs, inProcess, func(g glues) error {
			for _, in := range inputs {
				found, err := lintInput(in, g, failed)
				if err != nil {
					return err
				}
				findings = append(findings, found...)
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

// input is a file given and its source; Declared says whether it declares
// representations, and ParseErr why a diagram declaring them does not read.
type input struct {
	tools.FileInput
	Source   string
	Declared bool
	ParseErr error
}

// readInputs are the files given, each told a diagram declaring
// representations or not.
func readInputs(files []tools.FileInput) ([]input, error) {
	out := make([]input, len(files))
	for i, f := range files {
		source, err := pngsrc.Extract(f.Bytes)
		if err != nil {
			return nil, &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %v", f.Name, err)}
		}
		out[i] = input{FileInput: f, Source: source}
		tree, err := csdf.ParseRepresentations(f.Name, source)
		switch {
		case err == nil:
			out[i].Declared = csdf.Representations(tree) != nil
		case declares(source):
			out[i].Declared, out[i].ParseErr = true, err
		}
	}
	return out, nil
}

// declares says whether source, which does not read, declares
// representations: a reader of one representation refuses it so.
func declares(source string) bool {
	_, err := csdf.Parse("", source)
	return csdf.DeclaresRepresentations(err)
}

// glues are the glues a run lints through: lift and oneAsks, of a diagram
// of one representation, oneAsks nil when no glue is named, and reps,
// those of the representations of a diagram declaring them, nil when no
// input does.
type glues struct {
	lift    coreio.Lift
	oneAsks *glue.Client
	reps    *tools.StartedGlues
}

// withGlues runs f with the glues the inputs are linted through, each
// started once and ended after f.
func withGlues(opts *Options, inout *cli.ProcInout, inputs []input, inProcess representation.Glues, f func(glues) error) error {
	var single, declared bool
	for _, in := range inputs {
		single, declared = single || !in.Declared, declared || in.Declared
	}
	withReps := func(g glues) error {
		if !declared {
			return f(g)
		}
		return tools.WithRepresentationGlues(inProcess, glueCommands(opts), inout, func(started tools.StartedGlues) error {
			g.reps = &started
			return f(g)
		})
	}
	if !single {
		return withReps(glues{})
	}
	one, err := oneGlue(opts)
	if err != nil {
		return err
	}
	var g glues
	if one.Given() {
		c, err := csdfbmc.StartGlue(one, inout.Env, inout.Stderr)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		defer c.Close()
		g.oneAsks = c
	}
	return tools.WithLift(one, inout, func(lift coreio.Lift) error {
		g.lift = lift
		return withReps(g)
	})
}

// oneGlue is the glue a diagram of one representation is read through,
// -evaluator or -evaluator-module, of which one is given at most.
func oneGlue(opts *Options) (csdfbmc.GlueCommand, error) {
	g := csdfbmc.GlueCommand{EvaluatorModule: opts.EvaluatorModule, Python: opts.Python}
	switch {
	case len(opts.Evaluators) > 1, len(opts.Evaluators) == 1 && opts.EvaluatorModule != "":
		return g, &tools.ExitStatusError{Status: 2, Message: "a diagram of one representation is read through one glue: give one -evaluator or -evaluator-module"}
	case len(opts.Evaluators) == 1:
		g.Evaluator = opts.Evaluators[0]
	}
	return g, nil
}

// glueCommands are the glues opts names, each read by the language it
// reads.
func glueCommands(opts *Options) []csdfbmc.GlueCommand {
	commands := tools.EvaluatorCommands(opts.Evaluators)
	if opts.EvaluatorModule != "" {
		commands = append(commands, csdfbmc.GlueCommand{EvaluatorModule: opts.EvaluatorModule, Python: opts.Python})
	}
	return commands
}

// lintInput is what the rules find in the input in through g, its
// failures to ask a glue going to failed: a diagram declaring
// representations in each (lint.RepresentationRuns), any other as it is.
func lintInput(in input, g glues, failed func(error)) ([]lint.Finding, error) {
	switch {
	case in.ParseErr != nil:
		return lint.Run(lint.DefaultRules(), &lint.Input{File: in.Name, ParseErr: in.ParseErr}), nil
	case in.Declared:
		asks := map[string]lint.Glue{}
		for language, c := range g.reps.Clients {
			asks[language] = c
		}
		runs, err := lint.RepresentationRuns(in.Name, in.Source, g.reps.Glues, asks, failed)
		if err != nil {
			return nil, &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %v", in.Name, err)}
		}
		return lint.RunRepresentations(in.Name, runs), nil
	}
	rules := lint.DefaultRules()
	if g.oneAsks != nil {
		rules = append(rules, lint.GlueRule(g.oneAsks, failed))
	}
	li, err := lint.NewInput(in.Name, in.Bytes, g.lift)
	if err != nil {
		return nil, &tools.ExitStatusError{Status: 2, Message: err.Error()}
	}
	var unlifted *rendering.Error
	if errors.As(li.ParseErr, &unlifted) {
		return nil, fmt.Errorf("%s: %w", in.Name, li.ParseErr)
	}
	return lint.Run(rules, li), nil
}

// rewriteInput prints the one input rewritten through the glue opts names
// (csdfbmc.Rewrite), or, of a diagram declaring representations, each
// representation through the glue of its language
// (rewrite.RewriteRepresentations); a *rendering.Error and a refusal end it
// with exit 2.
func rewriteInput(opts *Options, inout *cli.ProcInout, inProcess representation.Glues) error {
	input := opts.Inputs[0]
	source := string(input.Bytes)
	tree, err := csdf.ParseRepresentationsStep2(input.Name, source)
	switch {
	case err == nil && csdf.Representations(tree) == nil:
		return rewriteOne(opts, inout, input)
	case err != nil:
		if _, perr := csdf.ParseStep2(input.Name, source); csdf.DeclaresRepresentations(perr) {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %v", input.Name, err)}
		}
		return rewriteOne(opts, inout, input)
	}
	return tools.WithRepresentationGlues(inProcess, glueCommands(opts), inout, func(started tools.StartedGlues) error {
		out, err := rewrite.RewriteRepresentations(input.Name, source, tree, started.Glues)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %s", input.Name, tools.UserFacingError(err, false))}
		}
		fmt.Fprint(inout.Stdout, out)
		return nil
	})
}

// rewriteOne prints input, a diagram of one representation, rewritten
// through the glue opts names (csdfbmc.Rewrite).
func rewriteOne(opts *Options, inout *cli.ProcInout, input tools.FileInput) error {
	var out string
	var err error
	if opts.Go {
		out, err = rewrite.Rewrite(string(input.Bytes), gomarkers.Glue{}, gomarkers.Reads)
	} else {
		var g csdfbmc.GlueCommand
		if g, err = oneGlue(opts); err != nil {
			return err
		}
		out, err = csdfbmc.Rewrite(g, inout.Env, inout.Stderr, string(input.Bytes))
	}
	if err != nil {
		var r *rendering.Error
		if errors.As(err, &r) {
			return &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %s", input.Name, tools.UserFacingError(err, false))}
		}
		return fmt.Errorf("csdflintcmd.rewriteOne: %s: %w", input.Name, err)
	}
	fmt.Fprint(inout.Stdout, out)
	return nil
}
