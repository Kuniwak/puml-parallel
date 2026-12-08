package gluelaunch

import (
	"errors"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
)

// LintGlue is the glue of language among those r names (RenderingGlue),
// as the rule of its language asks it (lint.GlueRules): the Go glue's
// table, which answers no lint, or a glue started as LanguageGlues starts
// it; close ends the glue.
func LintGlue(r RenderingGlue, language string, env func(string) string, stderr io.Writer) (g lint.Glue, close func() error, err error) {
	if r.Go {
		return goLintGlue{}, func() error { return nil }, nil
	}
	return ClientOf(r, language, env, stderr)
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

// LintRules are the rules of the glue of each language the files linted
// record (lint.GlueRules), among those a RenderingGlue names, the glue
// started once for its language, given or its default; lint.NoGlueRules
// of a language recorded whose glue is not found, and none of a file
// recording no language, which has nothing to check its atoms against
// until such a file is refused (#427). So one run lints whatever it can
// and says what it did not.
type LintRules struct {
	glue   RenderingGlue
	env    func(string) string
	stderr io.Writer
	fail   func(error)
	rules  map[string][]lint.Rule
	closes []func() error
}

// NewLintRules are the LintRules of the glues r names, started in env
// writing to stderr, a glue's failure on the way told to fail.
func NewLintRules(r RenderingGlue, env func(string) string, stderr io.Writer, fail func(error)) *LintRules {
	return &LintRules{glue: r, env: env, stderr: stderr, fail: fail, rules: map[string][]lint.Rule{}}
}

// Of are the glue rules of a file recording the language recorded, nil for
// none. A glue found that cannot start, or reports another language, is
// an error.
func (l *LintRules) Of(recorded *core.Language) ([]lint.Rule, error) {
	language := ""
	if recorded != nil {
		language = recorded.Name
	}
	if rules, ok := l.rules[language]; ok {
		return rules, nil
	}
	c, closeGlue, err := LintGlue(l.glue, language, l.env, l.stderr)
	var notFound *GlueNotFoundError
	switch {
	case errors.As(err, &notFound) && language == "":
		l.rules[language] = nil
	case errors.As(err, &notFound):
		l.rules[language] = lint.NoGlueRules(language, notFound.Error())
	case err != nil:
		return nil, err
	default:
		l.closes = append(l.closes, closeGlue)
		l.rules[language] = lint.GlueRules(c, l.fail)
	}
	return l.rules[language], nil
}

// Close ends every glue started, joining what they fail with.
func (l *LintRules) Close() error {
	var errs []error
	for _, c := range l.closes {
		errs = append(errs, c())
	}
	return errors.Join(errs...)
}
