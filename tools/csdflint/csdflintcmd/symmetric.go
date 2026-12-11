package csdflintcmd

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

var _ explore.Side = (*gluelaunch.Lazy)(nil)

// symmetryJudges judge the declaration of SYMMETRIC of checks data over
// a diagram (explore.JudgeSymmetry), asking the glue of its language
// what only the language tells, the glue started at the first question,
// sent the data first (gluelaunch.Lazy), once of each language.
type symmetryJudges struct {
	given  gluelaunch.GivenGlues
	raw    []byte
	data   *checks.Data
	env    func(string) string
	stderr io.Writer
	glues  map[string]*gluelaunch.Lazy
}

// newSymmetryJudges are the symmetryJudges of the checks data at path,
// asking the glues given.
func newSymmetryJudges(path string, given gluelaunch.GivenGlues, env func(string) string, stderr io.Writer) (*symmetryJudges, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	data, err := toolinput.ReadChecksData(path)
	if err != nil {
		return nil, err
	}
	return &symmetryJudges{given: given, raw: raw, data: data, env: env, stderr: stderr, glues: map[string]*gluelaunch.Lazy{}}, nil
}

// unanswered is a question of symmetry the glue cannot be asked: why.
type unanswered struct{ why string }

func (u *unanswered) Error() string { return u.why }

// judge is what judging the declaration finds of d. What the glue cannot
// be asked, a glue not found or not answering a question, is one finding
// of the whole declaration not judged.
func (s *symmetryJudges) judge(d *core.Diagram) ([]lint.SymmetryFinding, error) {
	c, err := s.data.Glue()
	if err != nil {
		return nil, err
	}
	g := s.glueOf(d.Language)
	asking := func(op string) error {
		client, err := g.Client()
		if err != nil {
			return &unanswered{why: fmt.Sprintf("no glue answers it: %v", err)}
		}
		if !client.Supports(op) {
			return &unanswered{why: fmt.Sprintf("the %s glue does not answer %s", client.Language(), op)}
		}
		return nil
	}
	tellsApart := func(atom clause.AtomWire, params, maps []int, h glue.Holding[int], groups [][]string) (string, error) {
		if err := asking("symmetric"); err != nil {
			return "", err
		}
		return g.Symmetric(atom, params, maps, h, groups)
	}
	module := func(names, maps []string, h glue.Holding[string], groups [][]string) (string, error) {
		if err := asking("module_symmetric"); err != nil {
			return "", err
		}
		return g.ModuleSymmetric(names, maps, h, groups)
	}
	answers := explore.Symmetry{TellsApart: tellsApart, ModuleTellsApart: module, EnvironmentTellsApart: explore.ReadsNoBody}
	if len(s.data.Functions()) == 0 {
		answers.ModuleTellsApart = explore.NoCodeTellsApart
	}
	found, err := explore.JudgeSymmetry(d, c, g, answers)
	var u *unanswered
	if errors.As(err, &u) {
		return []lint.SymmetryFinding{{Why: u.why, Unjudged: true}}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]lint.SymmetryFinding, len(found))
	for i, f := range found {
		out[i] = lint.SymmetryFinding{Line: f.Line, Why: f.Why, Unjudged: f.Unjudged}
	}
	return out, nil
}

// glueOf is the glue of the language recorded, nil for none.
func (s *symmetryJudges) glueOf(recorded *core.Language) *gluelaunch.Lazy {
	language := ""
	if recorded != nil {
		language = recorded.Name
	}
	if g, ok := s.glues[language]; ok {
		return g
	}
	g := gluelaunch.NewLazy(s.given, recorded, s.raw, s.data.NamesProperties(), s.env, s.stderr)
	s.glues[language] = g
	return g
}

// Close ends every glue started.
func (s *symmetryJudges) Close() error {
	var errs []error
	for _, g := range s.glues {
		errs = append(errs, g.Close())
	}
	return errors.Join(errs...)
}
