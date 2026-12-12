package lint

import (
	"encoding/json"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
)

// Role is the clause an atom is in, as the lint request names it.
type Role string

const (
	RoleGuard Role = "guard"
	RolePost  Role = "post"
)

// AtomLint asks a glue whether an atom is of its language: the lint request
// of the evaluator protocol (csdfbmc/protocol.py). It returns why the glue
// does not read atom in role, or "" when it does; an error is a glue that
// could not answer, or answered with one.
type AtomLint func(atom clause.AtomWire, role Role) (string, error)

// Glue is what the rules of a glue's language ask of it: which requests it
// answers, its language, and its answers to lint and lint_function
// (protocol.Client).
type Glue interface {
	Supports(op protocol.Op) bool
	Language() string
	Lint(atom clause.AtomWire, role string) (string, error)
	LintFunction(atom clause.AtomWire, role string) (string, error)
}

// GlueRules are the rules of the language of the glue g:
// AtomNotInLanguageRule asking g, its failures to fail, when g answers
// lint, the next-state functions too when it answers lint_function and
// FunctionLanguageUncheckedRule when it does not; AtomLanguageUncheckedRule
// when g answers no lint.
func GlueRules(g Glue, fail func(error)) []Rule {
	if !g.Supports(protocol.OpLint) {
		return []Rule{AtomLanguageUncheckedRule{Language: g.Language()}}
	}
	lint := func(atom clause.AtomWire, role Role) (string, error) { return g.Lint(atom, string(role)) }
	if !g.Supports(protocol.OpLintFunction) {
		return []Rule{AtomNotInLanguageRule{Lint: lint, LintFunction: NoLintFunction, Fail: fail},
			FunctionLanguageUncheckedRule{Language: g.Language()}}
	}
	lintFunction := func(atom clause.AtomWire, role Role) (string, error) { return g.LintFunction(atom, string(role)) }
	return []Rule{AtomNotInLanguageRule{Lint: lint, LintFunction: lintFunction, Fail: fail}}
}

// NoLintFunction is the LintFunction of a glue not answering lint_function:
// it reads every next-state function, so AtomNotInLanguageRule reports none,
// and FunctionLanguageUncheckedRule says they are not checked.
func NoLintFunction(clause.AtomWire, Role) (string, error) { return "", nil }

// AtomNotInLanguageRule reports an atom the glue does not read. It is the
// one rule that consults the language of the atoms, and only when a glue is
// given: a glue answers without values, so nothing is evaluated and no state
// is walked. Which atoms are environment functions is not written in the
// diagram (docs/CLAUSE_DESIGN.md), so every atom is asked; a diagram for
// csdfirbmc is written in the glue's language alone. Each distinct atom is
// asked once per role. Findings are ERRORs. A glue that fails says nothing
// of the atoms: its error goes to Fail, not into a finding, and nothing more
// is asked of it.
//
// In the post mode next-state-func a post is a next-state function, which
// lint does not ask of (it asks of a guard or a post read as a predicate):
// each post is asked by LintFunction, the lint_function request, which a
// diagram in that mode requires: NoLintFunction for a glue not answering it.
type AtomNotInLanguageRule struct {
	Lint, LintFunction AtomLint
	Fail               func(error)
}

func (AtomNotInLanguageRule) ID() string { return "atom-not-in-language" }

func (AtomNotInLanguageRule) Description() string {
	return "An atom the glue given by -evaluator does not read: not of its language, of another shape, or reading an undefined name."
}

func (r AtomNotInLanguageRule) Check(in *Input) []Finding {
	d := in.Diagram
	if d == nil {
		return nil
	}
	answers := map[string]string{}
	failed := false
	var findings []Finding
	asking := func(lint AtomLint, what func(Role) string) func(f clause.And, role Role, line, edgeLine int) {
		return func(f clause.And, role Role, line, edgeLine int) {
			clause.EachAtom(f, func(a clause.Atom) {
				if failed {
					return
				}
				why, err := r.why(lint, a, role, answers)
				if err != nil {
					failed = true
					r.Fail(err)
					return
				}
				if why != "" {
					findings = append(findings, Finding{
						Row: lintreport.Row{File: in.File, StartLine: line, EndLine: line, RuleID: r.ID(), Severity: SeverityError,
							Message: fmt.Sprintf("The %s `%s` is not one the glue reads: %s. Write it in the glue's language, or fix the glue's arguments if it reads a name they should define.", what(role), printedAtom(a), why),
						},
						EdgeLine: edgeLine,
					})
				}
			})
		}
	}
	check := asking(r.Lint, func(role Role) string { return string(role) + " atom" })
	post := check
	if d.PostMode == core.PostModeNextStateFunc {
		post = asking(r.LintFunction, func(Role) string { return "next-state function" })
	}
	post(d.InitPost, RolePost, core.LineIn(d.InitDrawn, in.File), core.LineIn(d.InitDrawn, in.File))
	for _, e := range d.Edges {
		check(e.Guard, RoleGuard, core.LineIn(e.Drawn, in.File), core.LineIn(e.Drawn, in.File))
		post(e.Post, RolePost, core.LineIn(e.Drawn, in.File), core.LineIn(e.Drawn, in.File))
	}
	return findings
}

// why asks the glue by lint about a in role once, remembering the answer in
// answers. An atom the glue cannot be sent is not one it reads; an error is
// the glue's.
func (r AtomNotInLanguageRule) why(lint AtomLint, a clause.Atom, role Role, answers map[string]string) (string, error) {
	wire, _, err := clause.Wire(a)
	if err != nil {
		return err.Error(), nil
	}
	b, err := json.Marshal(wire)
	if err != nil {
		return err.Error(), nil
	}
	key := string(role) + string(b)
	if why, ok := answers[key]; ok {
		return why, nil
	}
	why, err := lint(wire, role)
	if err != nil {
		return "", err
	}
	answers[key] = why
	return why, nil
}

func printedAtom(a clause.Atom) string {
	s, err := clause.WriteAtom(a)
	if err != nil {
		return fmt.Sprintf("%v", a)
	}
	return s
}

// AtomLanguageUncheckedRule says of a file holding atoms that they are not
// checked against the language of the glue given, which does not answer
// lint, as a prover glue does not: AtomNotInLanguageRule cannot run, and
// the run says so rather than pass over it. Its one finding is at the
// first atom and of no edge, even when that atom is on an edge, the start
// edge included: it says something of the whole file, which a line on one
// edge is not to disable, so no CSDF-LINT-DISABLE line disables it. It
// is a HINT: nothing is found wrong in the diagram, but a reader is not to
// take a clean run for one whose atoms were checked.
type AtomLanguageUncheckedRule struct {
	// Language is the language the atoms are not checked against.
	Language string
	// Because says why, "" for the glue of Language not answering lint.
	Because string
}

// NoGlueRules are the rules of a file whose language has no glue found, because says why: AtomLanguageUncheckedRule, so a clean run
// is not taken for one whose atoms were checked.
func NoGlueRules(language, because string) []Rule {
	return []Rule{AtomLanguageUncheckedRule{Language: language, Because: because}}
}

func (AtomLanguageUncheckedRule) ID() string { return "atom-language-unchecked" }

func (AtomLanguageUncheckedRule) Description() string {
	return "The atoms of a file, when the glue of its language does not answer lint or is not found, so atom-not-in-language does not run on them."
}

func (r AtomLanguageUncheckedRule) Check(in *Input) []Finding {
	d := in.Diagram
	if d == nil {
		return nil
	}
	line, found := 0, false
	first := func(f clause.And, at int) {
		clause.EachAtom(f, func(clause.Atom) {
			if !found {
				line, found = at, true
			}
		})
	}
	first(d.InitPost, core.LineIn(d.InitDrawn, in.File))
	for _, e := range d.Edges {
		first(e.Guard, core.LineIn(e.Drawn, in.File))
		first(e.Post, core.LineIn(e.Drawn, in.File))
	}
	if !found {
		return nil
	}
	return []Finding{{
		Row: lintreport.Row{File: in.File, StartLine: line, EndLine: line, RuleID: r.ID(), Severity: SeverityHint,
			Message: fmt.Sprintf("The atoms are not checked against the %s language: %s, so atom-not-in-language does not run on them.", r.Language, r.because()),
		},
	}}
}

func (r AtomLanguageUncheckedRule) because() string {
	if r.Because == "" {
		return "the " + r.Language + " glue does not answer lint"
	}
	return r.Because
}

// FunctionLanguageUncheckedRule says of a file in the post mode
// next-state-func that its posts are not checked against the language of
// the glue given, which answers lint but not lint_function: the guards are
// asked, the next-state functions are not. As AtomLanguageUncheckedRule,
// its one finding is at the first post holding an atom and of no edge, so
// no CSDF-LINT-DISABLE line disables it, and it is a HINT.
type FunctionLanguageUncheckedRule struct {
	Language string
}

func (FunctionLanguageUncheckedRule) ID() string { return "function-language-unchecked" }

func (FunctionLanguageUncheckedRule) Description() string {
	return "The next-state functions of a file, when the glue given answers lint but not lint_function, so atom-not-in-language does not run on the posts."
}

func (r FunctionLanguageUncheckedRule) Check(in *Input) []Finding {
	d := in.Diagram
	if d == nil || d.PostMode != core.PostModeNextStateFunc {
		return nil
	}
	line, found := 0, false
	first := func(f clause.And, at int) {
		clause.EachAtom(f, func(clause.Atom) {
			if !found {
				line, found = at, true
			}
		})
	}
	first(d.InitPost, core.LineIn(d.InitDrawn, in.File))
	for _, e := range d.Edges {
		first(e.Post, core.LineIn(e.Drawn, in.File))
	}
	if !found {
		return nil
	}
	return []Finding{{File: in.File, StartLine: line, EndLine: line, RuleID: r.ID(), Severity: SeverityHint,
		Message: fmt.Sprintf("The next-state functions are not checked against the %s language: the %s glue does not answer lint_function, so atom-not-in-language does not run on the posts.", r.Language, r.Language)}}
}
