package gluelaunch

import (
	"errors"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/symmetry"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

var _ explore.Side = (*Lazy)(nil)

// SymmetryJudge judges the declaration of SYMMETRIC of checks data over
// a diagram (explore.JudgeSymmetry), as csdflint -checks does, asking
// the glue of the diagram's language among those given what only the
// language tells: the glue started at the first question, sent the data
// first (Lazy), once of each language.
type SymmetryJudge struct {
	given  GivenGlues
	raw    []byte
	data   *checks.Data
	env    func(string) string
	stderr io.Writer
	glues  map[string]*Lazy
}

// NewSymmetryJudge is the SymmetryJudge of the checks data data, read of
// raw, asking the glues given, started in env writing to stderr.
func NewSymmetryJudge(given GivenGlues, raw []byte, data *checks.Data, env func(string) string, stderr io.Writer) *SymmetryJudge {
	return &SymmetryJudge{given: given, raw: raw, data: data, env: env, stderr: stderr, glues: map[string]*Lazy{}}
}

// unanswered is a question of symmetry the glue cannot be asked: why.
type unanswered struct{ why string }

func (u *unanswered) Error() string { return u.why }

// Judge is what judging the declaration finds of d. What the glue cannot
// be asked, a glue not found or not answering a question, is one finding
// of the whole declaration not judged.
func (s *SymmetryJudge) Judge(d *core.Diagram) ([]symmetry.Finding, error) {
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
		return []symmetry.Finding{{Why: u.why, Unjudged: true}}, nil
	}
	return found, err
}

// glueOf is the glue of the language recorded, nil for none.
func (s *SymmetryJudge) glueOf(recorded *core.Language) *Lazy {
	language := ""
	if recorded != nil {
		language = recorded.Name
	}
	if g, ok := s.glues[language]; ok {
		return g
	}
	g := NewLazy(s.given, recorded, s.raw, s.data.NamesProperties(), s.env, s.stderr)
	s.glues[language] = g
	return g
}

// Close ends every glue started.
func (s *SymmetryJudge) Close() error {
	var errs []error
	for _, g := range s.glues {
		errs = append(errs, g.Close())
	}
	return errors.Join(errs...)
}
