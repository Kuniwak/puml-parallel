package lint

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
)

// SymmetryFinding is a thing the judging of a declaration of SYMMETRIC
// finds of a diagram (explore.JudgeSymmetry): Why, of the clause of the
// edge drawn at Line, 0 of the whole declaration; Unjudged when what it
// says could not be judged, rather than found to tell two IDs apart.
type SymmetryFinding struct {
	Line     int
	Why      string
	Unjudged bool
}

// SymmetryJudge judges the declaration of SYMMETRIC of the checks data
// csdflint -checks gives over a diagram; an error is a glue that failed.
type SymmetryJudge func(d *core.Diagram) ([]SymmetryFinding, error)

// SymmetryRules are the rules of the declaration of SYMMETRIC judge
// judges, its failures told to fail: SymmetricTellsIDsApartRule and
// SymmetricUnjudgedRule, judging each input once.
func SymmetryRules(judge SymmetryJudge, fail func(error)) []Rule {
	j := &judged{judge: judge, fail: fail, of: map[*Input][]SymmetryFinding{}}
	return []Rule{SymmetricTellsIDsApartRule{j}, SymmetricUnjudgedRule{j}}
}

// judged are the findings of judge of each input, judged once.
type judged struct {
	judge SymmetryJudge
	fail  func(error)
	of    map[*Input][]SymmetryFinding
}

// findings are those of in whose Unjudged is unjudged, a finding of no
// line at the start edge, of no edge, so that no CSDF-LINT-DISABLE line
// disables it.
func (j *judged) findings(in *Input, unjudged bool, id string, severity Severity, message func(string) string) []Finding {
	if j == nil || in.Diagram == nil {
		return nil
	}
	found, ok := j.of[in]
	if !ok {
		var err error
		found, err = j.judge(in.Diagram)
		if err != nil {
			j.fail(err)
		}
		j.of[in] = found
	}
	var out []Finding
	for _, f := range found {
		if f.Unjudged != unjudged {
			continue
		}
		line, edge := f.Line, f.Line
		if line == 0 {
			line, edge = core.LineIn(in.Diagram.InitDrawn, in.File), 0
		}
		out = append(out, Finding{Row: lintreport.Row{File: in.File, StartLine: line, EndLine: line, RuleID: id, Severity: severity, Message: message(f.Why)}, EdgeLine: edge})
	}
	return out
}

// SymmetricTellsIDsApartRule reports what tells apart two IDs of the
// types the checks data declares SYMMETRIC: a literal naming one, an
// atom or a function of the environment, or the checks code, which makes
// a driver's --symmetry unsound. Findings are ERRORs.
type SymmetricTellsIDsApartRule struct{ j *judged }

func (SymmetricTellsIDsApartRule) ID() string { return "symmetric-tells-ids-apart" }

func (SymmetricTellsIDsApartRule) Description() string {
	return "With -checks, what tells apart two IDs of the types the checks data declares SYMMETRIC, which makes --symmetry unsound."
}

func (r SymmetricTellsIDsApartRule) Check(in *Input) []Finding {
	return r.j.findings(in, false, r.ID(), SeverityError, func(why string) string {
		return "SYMMETRIC is declared of types whose IDs this tells apart, so --symmetry would be unsound: " + why + "."
	})
}

// SymmetricUnjudgedRule says what of a declaration of SYMMETRIC could not
// be judged, such as a function of the environment of an argument of no
// type to try it of, or a glue answering no symmetric: a clean run is not
// to be taken for one whose declaration was judged. Findings are WARNs.
type SymmetricUnjudgedRule struct{ j *judged }

func (SymmetricUnjudgedRule) ID() string { return "symmetric-unjudged" }

func (SymmetricUnjudgedRule) Description() string {
	return "With -checks, what of the declaration of SYMMETRIC could not be judged, so symmetric-tells-ids-apart says nothing of it."
}

func (r SymmetricUnjudgedRule) Check(in *Input) []Finding {
	return r.j.findings(in, true, r.ID(), SeverityWarn, func(why string) string {
		return "Whether SYMMETRIC holds is not judged here, so a clean run does not say --symmetry is sound: " + why + "."
	})
}
