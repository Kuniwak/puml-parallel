package gluelaunch

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/symmetry"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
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

// Judge is what judging the declaration finds of d. What the glue cannot
// be asked, a glue not found or not answering a question, is a finding
// unjudged of that question (explore.UnansweredError); the values of the
// types, which only the glue gives (Lazy.Types), unanswered leave the
// whole declaration unjudged.
func (s *SymmetryJudge) Judge(d *core.Diagram) ([]symmetry.Finding, error) {
	if len(s.data.Symmetric) == 0 {
		return nil, nil
	}
	g := s.glueOf(d.Language)
	var raw json.RawMessage
	if len(s.data.Types) > 0 {
		var err error
		if raw, err = g.Types(); err != nil {
			return []symmetry.Finding{{Why: fmt.Sprintf("the values of the types: no glue gives them: %v", err), Unjudged: true}}, nil
		}
	}
	types, err := s.data.TypesGiven(func() (json.RawMessage, error) { return raw, nil })
	if err != nil {
		return nil, err
	}
	c, err := s.data.Glue(types)
	if err != nil {
		return nil, err
	}
	asking := func(op glue.Op) error {
		client, err := g.Client()
		if err != nil {
			return &explore.UnansweredError{Why: fmt.Sprintf("no glue answers it: %v", err)}
		}
		if op != "" && !client.Supports(op) {
			return &explore.UnansweredError{Why: fmt.Sprintf("the %s glue does not answer %s", client.Language(), op)}
		}
		return nil
	}
	tellsApart := func(atom clause.AtomWire, params, maps []int, h glue.Holding[int], groups [][]string) (string, error) {
		if err := asking(glue.OpSymmetric); err != nil {
			return "", err
		}
		return g.Symmetric(atom, params, maps, h, groups)
	}
	module := func(names, maps []string, h glue.Holding[string], groups [][]string) (string, error) {
		if err := asking(glue.OpModuleSymmetric); err != nil {
			return "", err
		}
		return g.ModuleSymmetric(names, maps, h, groups)
	}
	answers := explore.Symmetry{TellsApart: tellsApart, ModuleTellsApart: module, EnvironmentTellsApart: explore.ReadsNoBody}
	if len(s.data.Code()) == 0 {
		answers.ModuleTellsApart = explore.NoCodeTellsApart
	}
	return explore.JudgeSymmetry(d, c, startedSide{Lazy: g, asking: asking}, answers)
}

// startedSide is the glue g, a function of the environment it cannot
// be asked, the glue not found, an explore.UnansweredError: asking says
// so, of an op "" every glue answers (decide, apply), only whether the
// glue starts.
type startedSide struct {
	*Lazy
	asking func(op glue.Op) error
}

func (s startedSide) Decide(function string, values [][]*value.Value) ([]*bool, error) {
	if err := s.asking(""); err != nil {
		return nil, err
	}
	return s.Lazy.Decide(function, values)
}

func (s startedSide) Apply(function string, values [][]*value.Value) ([]*value.Value, error) {
	if err := s.asking(""); err != nil {
		return nil, err
	}
	return s.Lazy.Apply(function, values)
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
