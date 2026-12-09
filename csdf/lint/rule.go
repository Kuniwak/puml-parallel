package lint

import (
	"cmp"
	"fmt"
	"io"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
)

// Rule is one check. Adding a check is writing a Rule and putting it in
// DefaultRules; nothing else in the package knows what the rules are.
type Rule interface {
	// ID is the stable identifier a finding of this rule carries. It is part of
	// the output, so it is what a reader greps for and what a suppression
	// mechanism would name.
	ID() string

	// Description says in one line what the rule looks for.
	Description() string

	// Check returns what the rule has to say about the input, in source order.
	Check(in *Input) []Finding
}

// DefaultRules returns every rule, in the order they were introduced, a
// post quoted as spell writes it back (PostLeavesVariableFreeRule).
func DefaultRules(spell core.Spell) []Rule {
	return []Rule{
		SyntaxErrorRule{},
		PostLeavesVariableFreeRule{Spell: spell},
		SelfTransitionRepeatableRule{},
	}
}

// RuleSummary is what the catalog of rules says of one.
type RuleSummary = lintreport.RuleSummary

// UnusedLintDisableID is the rule Run reports a CSDF-LINT-DISABLE line
// by when its rule ran and reported nothing on its edge. It is no Rule: it
// reads the findings of the others, no line can disable it, and Run
// always applies it: no option selects it or leaves it out.
const UnusedLintDisableID = "unused-lint-disable"

// Catalog summarises every rule, the default rules, then
// atom-not-in-language, which runs only with a glue answering lint,
// atom-language-unchecked, only with one that does not, and
// function-language-unchecked, only with one answering lint but not
// lint_function, then unused-lint-disable.
func Catalog() []RuleSummary {
	var out []RuleSummary
	for _, r := range append(DefaultRules(core.AsWritten), AtomNotInLanguageRule{}, AtomLanguageUncheckedRule{}, FunctionLanguageUncheckedRule{}) {
		out = append(out, RuleSummary{ID: r.ID(), Description: r.Description()})
	}
	return append(out, RuleSummary{ID: UnusedLintDisableID, Description: "A CSDF-LINT-DISABLE line whose rule ran and reports nothing on its edge; always on, whatever rules run."})
}

// WriteCatalog writes one line "ID: Description" of Catalog per rule, each
// after indent.
func WriteCatalog(w io.Writer, indent string) error {
	return lintreport.WriteCatalog(w, indent, Catalog())
}

// Run applies the rules to the input and returns their findings in source
// order, but those its CSDF-LINT-DISABLE lines disable, ties broken by rule and message so that a run is reproducible.
func Run(rules []Rule, in *Input) []Finding {
	return RunFile(in.File, []Pass{{Rules: rules, Input: in}})
}

// Pass is an input and the rules to apply to it: the rules of its glue
// differ from input to input.
type Pass struct {
	Rules []Rule
	Input *Input
}

// RunFile is Run of each pass of the inputs of the file named file (File),
// in the order given, each pass's findings in source order. The passes
// share the file's CSDF-LINT-DISABLE lines: one is unused, reported once
// of file, when its rule ran in a pass and reports nothing on its edge in
// any (docs/REPRESENTATIONS.md, Other tools).
func RunFile(file string, passes []Pass) []Finding {
	var all []Finding
	var ran []Rule
	byFile := make([]fileFindings, 0, len(passes)+1)
	for _, p := range passes {
		kept, checked := check(p.Rules, p.Input)
		byFile = append(byFile, fileFindings{file: p.Input.File, findings: kept})
		all = append(all, checked...)
		ran = append(ran, p.Rules...)
	}
	if len(passes) > 0 {
		unused := passes[0].Input.unusedDisables(file, ran, all)
		if k := slices.IndexFunc(byFile, func(f fileFindings) bool { return f.file == file }); k >= 0 {
			byFile[k].findings = append(byFile[k].findings, unused...)
		} else {
			byFile = append(byFile, fileFindings{file: file, findings: unused})
		}
	}
	var out []Finding
	for _, f := range byFile {
		slices.SortStableFunc(f.findings, compareFindings)
		out = append(out, f.findings...)
	}
	return out
}

// fileFindings are the findings of one file of RunFile.
type fileFindings struct {
	file     string
	findings []Finding
}

// compareFindings orders the findings of one file by line, ties broken by
// rule and message, so that a run is reproducible.
func compareFindings(a, b Finding) int {
	if c := cmp.Compare(a.StartLine, b.StartLine); c != 0 {
		return c
	}
	if c := cmp.Compare(a.RuleID, b.RuleID); c != 0 {
		return c
	}
	return cmp.Compare(a.Message, b.Message)
}

// check is the findings of rules on in but those its CSDF-LINT-DISABLE
// lines disable, and all of them.
func check(rules []Rule, in *Input) (findings, all []Finding) {
	for _, rule := range rules {
		for _, f := range rule.Check(in) {
			all = append(all, f)
			if !in.disabled(f) {
				findings = append(findings, f)
			}
		}
	}
	return findings, all
}

// RunAll applies the rules to every input and returns their findings, the
// inputs in the order they were given and each input's findings in source
// order. A front end that lints many files does not decide any of that, so it
// does not write this loop.
func RunAll(rules []Rule, inputs []*Input) []Finding {
	var findings []Finding
	for _, in := range inputs {
		findings = append(findings, Run(rules, in)...)
	}
	return findings
}

// HasError reports whether any finding is definitely wrong, which is what makes
// a run fail.
func HasError(findings []Finding) bool { return lintreport.HasError(Rows(findings)) }

// disabled reports whether a CSDF-LINT-DISABLE line of the input disables
// the rule of f on the edge f is about.
func (in *Input) disabled(f Finding) bool {
	return slices.ContainsFunc(in.disables, func(d Disable) bool {
		return d.Rule == f.RuleID && d.EdgeLine != 0 && d.EdgeLine == f.EdgeLine
	})
}

// unusedDisables is a WARN for each CSDF-LINT-DISABLE line of the input
// whose rule is one of rules and is none of the findings on its edge.
func (in *Input) unusedDisables(file string, rules []Rule, findings []Finding) []Finding {
	var out []Finding
	for _, d := range in.disables {
		ran := slices.ContainsFunc(rules, func(r Rule) bool { return r.ID() == d.Rule })
		fired := slices.ContainsFunc(findings, func(f Finding) bool { return f.RuleID == d.Rule && f.EdgeLine == d.EdgeLine })
		if !ran || fired {
			continue
		}
		out = append(out, Finding{
			Row: lintreport.Row{
				File: file, StartLine: d.Line, EndLine: d.Line, RuleID: UnusedLintDisableID, Severity: SeverityWarn,
				Message: fmt.Sprintf("This CSDF-LINT-DISABLE disables `%s` on the edge of line %d, but the rule reports nothing there. Remove the line, or move it before the edge the rule reports.", d.Rule, d.EdgeLine),
			},
		})
	}
	return out
}

// checkDisables refuses the first CSDF-LINT-DISABLE line of the input that
// names a rule csdflint does not have or unused-lint-disable, gives no reason,
// is not followed by an edge after its run of CSDF-LINT-DISABLE lines, or
// repeats the rule of an earlier line before the same edge, naming the file
// and the line.
func checkDisables(in *Input) error {
	for i, d := range in.disables {
		switch {
		case d.Rule == UnusedLintDisableID:
			return fmt.Errorf("%s:%d: CSDF-LINT-DISABLE cannot disable %s", in.File, d.Line, d.Rule)
		case !slices.ContainsFunc(Catalog(), func(r RuleSummary) bool { return r.ID == d.Rule }):
			return fmt.Errorf("%s:%d: CSDF-LINT-DISABLE names the rule %q, which csdflint does not have; csdflint -list-rules lists them", in.File, d.Line, d.Rule)
		case d.Reason == "":
			return fmt.Errorf("%s:%d: CSDF-LINT-DISABLE of %s gives no reason; write after the rule why its finding is no fault", in.File, d.Line, d.Rule)
		case d.EdgeLine == 0:
			return fmt.Errorf("%s:%d: CSDF-LINT-DISABLE of %s is not followed by an edge after its run of CSDF-LINT-DISABLE lines, the edge it disables the rule on", in.File, d.Line, d.Rule)
		}
		if j := slices.IndexFunc(in.disables[:i], func(e Disable) bool { return e.Rule == d.Rule && e.EdgeLine == d.EdgeLine }); j >= 0 {
			return fmt.Errorf("%s:%d: CSDF-LINT-DISABLE of %s repeats the line %d before the same edge", in.File, d.Line, d.Rule, in.disables[j].Line)
		}
	}
	return nil
}
