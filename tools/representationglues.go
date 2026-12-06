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

// StartedGlues are the glues the representations of a diagram are read
// through: Glues by language, and Clients, those of them started, by
// language too.
type StartedGlues struct {
	Glues   representation.Glues
	Clients map[string]*glue.Client
}

// WithRepresentationGlues runs f with the glues in base and those commands
// name, each started and asked for rendering, by language, and ends them
// after f. Two glues of one language are refused with exit 2, and so is a
// glue that does not start or provides no rendering.
func WithRepresentationGlues(base representation.Glues, commands []csdfbmc.GlueCommand, inout *cli.ProcInout, f func(StartedGlues) error) error {
	started := StartedGlues{Glues: maps.Clone(base), Clients: map[string]*glue.Client{}}
	var all []*glue.Client
	closeAll := func(err error) error {
		for _, c := range all {
			err = errors.Join(err, c.Close())
		}
		return err
	}
	for _, command := range commands {
		c, err := csdfbmc.StartGlue(command, inout.Env, inout.Stderr)
		if err != nil {
			return closeAll(&ExitStatusError{Status: 2, Message: err.Error()})
		}
		all = append(all, c)
		if _, ok := started.Glues[c.Language()]; ok {
			return closeAll(&ExitStatusError{Status: 2, Message: fmt.Sprintf("two glues of the language %s are given", c.Language())})
		}
		r, err := c.Rendering()
		if err != nil {
			return closeAll(&ExitStatusError{Status: 2, Message: err.Error()})
		}
		started.Glues[c.Language()] = r
		started.Clients[c.Language()] = c
	}
	return closeAll(renderingExit(f(started)))
}

// EvaluatorCommands are the glue commands of the command lines lines.
func EvaluatorCommands(lines []string) []csdfbmc.GlueCommand {
	out := make([]csdfbmc.GlueCommand, len(lines))
	for i, l := range lines {
		out[i] = csdfbmc.GlueCommand{Evaluator: l}
	}
	return out
}
