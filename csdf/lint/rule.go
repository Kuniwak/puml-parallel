package lint

import (
	"cmp"
	"fmt"
	"io"
	"slices"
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

// DefaultRules returns every rule, in the order they were introduced.
func DefaultRules() []Rule {
	return []Rule{
		SyntaxErrorRule{},
		SelfTransitionDivergenceRule{},
		SelfTransitionPostBreaksGuardRule{},
		PostLeavesVariableFreeRule{},
	}
}

// RuleSummary is what the catalog of rules says of one.
type RuleSummary struct {
	ID, Description string
}

// Catalog summarises every rule, the default rules and then
// atom-not-in-language, which runs only with a glue.
func Catalog() []RuleSummary {
	var out []RuleSummary
	for _, r := range append(DefaultRules(), AtomNotInLanguageRule{}) {
		out = append(out, RuleSummary{ID: r.ID(), Description: r.Description()})
	}
	return out
}

// WriteCatalog writes one line "ID: Description" of Catalog per rule, each
// after indent.
func WriteCatalog(w io.Writer, indent string) error {
	for _, rule := range Catalog() {
		if _, err := fmt.Fprintf(w, "%s%s: %s\n", indent, rule.ID, rule.Description); err != nil {
			return fmt.Errorf("lint.WriteCatalog: %w", err)
		}
	}
	return nil
}

// Run applies the rules to the input and returns their findings in source
// order, but those its CSDF-LINT-DISABLE lines disable, ties broken by rule and message so that a run is reproducible.
func Run(rules []Rule, in *Input) []Finding {
	var findings []Finding
	for _, rule := range rules {
		for _, f := range rule.Check(in) {
			if !in.disabled(f) {
				findings = append(findings, f)
			}
		}
	}
	slices.SortStableFunc(findings, func(a, b Finding) int {
		if c := cmp.Compare(a.StartLine, b.StartLine); c != 0 {
			return c
		}
		if c := cmp.Compare(a.RuleID, b.RuleID); c != 0 {
			return c
		}
		return cmp.Compare(a.Message, b.Message)
	})
	return findings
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
func HasError(findings []Finding) bool {
	return slices.ContainsFunc(findings, func(f Finding) bool { return f.Severity == SeverityError })
}

// disabled reports whether a CSDF-LINT-DISABLE line of the input disables
// the rule of f on the edge f is about.
func (in *Input) disabled(f Finding) bool {
	return slices.ContainsFunc(in.Disables, func(d Disable) bool {
		return d.Rule == f.RuleID && d.EdgeLine != 0 && d.EdgeLine == f.StartLine
	})
}

// CheckDisables refuses the first CSDF-LINT-DISABLE line of the input that
// names a rule csdflint does not have, gives no reason, or is not followed
// by an edge, naming the file and the line.
func CheckDisables(in *Input) error {
	for _, d := range in.Disables {
		switch {
		case !slices.ContainsFunc(Catalog(), func(r RuleSummary) bool { return r.ID == d.Rule }):
			return fmt.Errorf("%s:%d: CSDF-LINT-DISABLE names the rule %q, which csdflint does not have; csdflint -list-rules lists them", in.File, d.Line, d.Rule)
		case d.Reason == "":
			return fmt.Errorf("%s:%d: CSDF-LINT-DISABLE of %s gives no reason; write after the rule why its finding is no fault", in.File, d.Line, d.Rule)
		case d.EdgeLine == 0:
			return fmt.Errorf("%s:%d: CSDF-LINT-DISABLE of %s is not followed by an edge on the next line, the edge it disables the rule on", in.File, d.Line, d.Rule)
		}
	}
	return nil
}
