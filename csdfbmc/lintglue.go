package csdfbmc

import (
	"errors"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
)

// LintGlue is the glue r names as the rule of its language asks it
// (lint.GlueRules): the Go glue's table, which answers no lint, or the glue
// command started as StartGlue starts it; close ends the glue.
func LintGlue(r RenderingGlue, env func(string) string, stderr io.Writer) (g lint.Glue, close func() error, err error) {
	if r.Go {
		return goLintGlue{}, func() error { return nil }, nil
	}
	client, err := StartGlue(r.Command, env, stderr)
	if err != nil {
		return nil, nil, err
	}
	return client, client.Close, nil
}

// goLintGlue is the Go glue's table as lint.Glue: of the language go,
// answering no lint.
type goLintGlue struct{}

func (goLintGlue) Supports(string) bool { return false }

func (goLintGlue) Language() string { return gomarkers.Language }

func (goLintGlue) Lint(clause.AtomWire, string) (string, error) {
	return "", errors.New("the Go glue's table answers no lint")
}

func (goLintGlue) LintFunction(clause.AtomWire, string) (string, error) {
	return "", errors.New("the Go glue's table answers no lint_function")
}
