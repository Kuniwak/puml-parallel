package tools

import (
	"errors"
	"fmt"
	"maps"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/representation"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

// WithRepresentationGlues runs f with the glues in base and those the
// command lines evaluators name, each started and asked for rendering, by
// language, and ends them after f. Two glues of one language are refused
// with exit 2, and so is a glue that does not start or provides no
// rendering.
func WithRepresentationGlues(base representation.Glues, evaluators []string, inout *cli.ProcInout, f func(representation.Glues) error) error {
	glues := maps.Clone(base)
	var started []*glue.Client
	closeAll := func(err error) error {
		for _, c := range started {
			err = errors.Join(err, c.Close())
		}
		return err
	}
	for _, line := range evaluators {
		c, err := csdfbmc.StartGlue(csdfbmc.GlueCommand{Evaluator: line}, inout.Env, inout.Stderr)
		if err != nil {
			return closeAll(&ExitStatusError{Status: 2, Message: err.Error()})
		}
		started = append(started, c)
		if _, ok := glues[c.Language()]; ok {
			return closeAll(&ExitStatusError{Status: 2, Message: fmt.Sprintf("-evaluator: two glues of the language %s are given", c.Language())})
		}
		r, err := c.Rendering()
		if err != nil {
			return closeAll(&ExitStatusError{Status: 2, Message: err.Error()})
		}
		glues[c.Language()] = r
	}
	return closeAll(renderingExit(f(glues)))
}
