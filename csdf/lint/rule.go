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
// lint_function, then the rules of SYMMETRIC, which run only with checks
// data (SymmetryRules), then unused-lint-disable.
func Catalog() []RuleSummary {
	var out []RuleSummary
	rules := append(DefaultRules(core.AsWritten), AtomNotInLanguageRule{}, AtomLanguageUncheckedRule{}, FunctionLanguageUncheckedRule{})
	for _, r := range append(rules, SymmetryRules(nil, nil)...) {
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
	findings, _ := RunFile(File{Name: in.File, Inputs: []*Input{in}, disables: in.disables}, func(*Input) ([]Rule, error) { return rules, nil })
	return findings
}

// RunFile applies to each input of f the rules rulesOf gives of it, the
// rules of its glue, and returns their findings, the inputs in order and
// each input's in source order, but those f's CSDF-LINT-DISABLE lines
// disable. A CSDF-LINT-DISABLE line is unused, reported once of f, when
// its rule ran on an input and reports nothing on its edge in any
// (docs/REPRESENTATIONS.md, Other tools). An error of rulesOf ends it.
func RunFile(f File, rulesOf func(*Input) ([]Rule, error)) ([]Finding, error) {
	var all []Finding
	var ran []Rule
	byFile := make([]fileFindings, 0, len(f.Inputs)+1)
	for _, in := range f.Inputs {
		rules, err := rulesOf(in)
		if err != nil {
			return nil, err
		}
		kept, checked := f.check(rules, in)
		byFile = append(byFile, fileFindings{file: in.File, findings: kept})
		all = append(all, checked...)
		ran = append(ran, rules...)
	}
	unused := f.unusedDisables(ran, all)
	if k := slices.IndexFunc(byFile, func(b fileFindings) bool { return b.file == f.Name }); k >= 0 {
		byFile[k].findings = append(byFile[k].findings, unused...)
	} else if len(unused) > 0 {
		byFile = append(byFile, fileFindings{file: f.Name, findings: unused})
	}
	var out []Finding
	for _, b := range byFile {
		slices.SortStableFunc(b.findings, compareFindings)
		out = append(out, b.findings...)
	}
	return out, nil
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

// check is the findings of rules on in, an input of f, but those f's
// CSDF-LINT-DISABLE lines disable, and all of them.
func (f File) check(rules []Rule, in *Input) (findings, all []Finding) {
	for _, rule := range rules {
		for _, finding := range rule.Check(in) {
			all = append(all, finding)
			if !f.disabled(finding) {
				findings = append(findings, finding)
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

// disabled reports whether a CSDF-LINT-DISABLE line of f disables the rule
// of finding on the edge finding is about.
func (f File) disabled(finding Finding) bool {
	return slices.ContainsFunc(f.disables, func(d Disable) bool {
		return d.Rule == finding.RuleID && d.EdgeLine != 0 && d.EdgeLine == finding.EdgeLine
	})
}

// unusedDisables is a WARN of f for each CSDF-LINT-DISABLE line of f whose
// rule is one of rules and is none of the findings on its edge.
func (f File) unusedDisables(rules []Rule, findings []Finding) []Finding {
	var out []Finding
	for _, d := range f.disables {
		ran := slices.ContainsFunc(rules, func(r Rule) bool { return r.ID() == d.Rule })
		fired := slices.ContainsFunc(findings, func(x Finding) bool { return x.RuleID == d.Rule && x.EdgeLine == d.EdgeLine })
		if !ran || fired {
			continue
		}
		out = append(out, Finding{
			Row: lintreport.Row{
				File: f.Name, StartLine: d.Line, EndLine: d.Line, RuleID: UnusedLintDisableID, Severity: SeverityWarn,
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
