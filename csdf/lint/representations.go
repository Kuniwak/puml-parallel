package lint

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/representation"
)

// RepresentationRun is one representation of a diagram declaring
// representations (docs/REPRESENTATIONS.md), as csdfswitch prints it, and
// the rules run on it.
type RepresentationRun struct {
	Rules []Rule
	Input *Input
}

// RunRepresentations applies each run's rules to its input and returns
// their findings, the runs in the order given. A CSDF-LINT-DISABLE line,
// which every representation shares, is unused, and reported once, in
// file, only when its rule ran in a representation and reported nothing
// on its edge in every representation it ran in.
func RunRepresentations(file string, runs []RepresentationRun) []Finding {
	var findings []Finding
	unused := map[int]Finding{}
	unusedIn := map[int]int{}
	ranIn := map[int]int{}
	for _, run := range runs {
		for _, f := range Run(run.Rules, run.Input) {
			if f.RuleID != UnusedLintDisableID {
				findings = append(findings, f)
				continue
			}
			f.File = file
			unused[f.StartLine] = f
			unusedIn[f.StartLine]++
		}
		for _, d := range run.Input.disables {
			if slices.ContainsFunc(run.Rules, func(r Rule) bool { return r.ID() == d.Rule }) {
				ranIn[d.Line]++
			}
		}
	}
	for _, line := range slices.Sorted(maps.Keys(unused)) {
		if unusedIn[line] == ranIn[line] {
			findings = append(findings, unused[line])
		}
	}
	return findings
}

// RepresentationRuns are the runs of the rules on each representation of
// source, a diagram declaring them named file,
// as csdf.Switch prints it, read through the glue of glues of the language
// it records (rendering.LiftWith): the default rules, and the rule of
// atoms of the glue of asks of that language, if any, its failures going
// to failed. The input of a representation is named file#representation.
func RepresentationRuns(file, source string, glues representation.Glues, asks map[string]Glue, failed func(error)) ([]RepresentationRun, error) {
	tree, err := csdf.ParseRepresentations(file, source)
	if err != nil {
		return nil, err
	}
	languages := csdf.RecordedLanguages(tree)
	var runs []RepresentationRun
	for _, name := range csdf.Representations(tree) {
		one, err := csdf.Switch(file, source, name)
		if err != nil {
			return nil, err
		}
		language := languages[name]
		g, err := glues.Of(name, language)
		if err != nil {
			return nil, err
		}
		rules := DefaultRules()
		if a, ok := asks[language.Name]; ok {
			rules = append(rules, GlueRule(a, failed))
		}
		in, err := NewInput(file+"#"+name, []byte(one), rendering.LiftWith(g))
		if err != nil {
			return nil, err
		}
		var unlifted *rendering.Error
		if errors.As(in.ParseErr, &unlifted) {
			return nil, fmt.Errorf("%s#%s: %w", file, name, in.ParseErr)
		}
		runs = append(runs, RepresentationRun{Rules: rules, Input: in})
	}
	return runs, nil
}
