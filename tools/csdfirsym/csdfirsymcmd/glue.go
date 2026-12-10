package csdfirsymcmd

import (
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

// lazyGlue is the glue of the diagram's language, started at the first
// question and sent the checks data first (docs/GLUE_COMMANDS.md, Checks
// data and checks code): an explore.Side, and what symmetry reduction
// asks of the language.
type lazyGlue struct {
	given    gluelaunch.GivenGlues
	recorded *core.Language
	data     []byte
	env      func(string) string
	stderr   io.Writer

	c       *glue.Client
	closeFn func() error
	err     error
}

var _ explore.Side = (*lazyGlue)(nil)

func (g *lazyGlue) client() (*glue.Client, error) {
	if g.c != nil || g.err != nil {
		return g.c, g.err
	}
	c, closeFn, err := gluelaunch.SoleClientOf(g.given, g.recorded, g.env, g.stderr)
	if err != nil {
		g.err = err
		return nil, err
	}
	g.c, g.closeFn = c, closeFn
	if c.Supports("checks") {
		if _, err := c.ChecksCode(g.data); err != nil {
			g.err = err
			return nil, err
		}
	}
	return c, nil
}

func (g *lazyGlue) close() error {
	if g.closeFn == nil {
		return nil
	}
	return g.closeFn()
}

// answers are what symmetry reduction asks of the glue: of an atom
// (symmetric), of the checks code when the data names a function
// (module_symmetric), and of no body of a function of the environment,
// which is tried of every value of its arguments instead.
func (g *lazyGlue) answers(namesFunctions bool) explore.Symmetry {
	module := func([]string, []string, explore.Holding[string], [][]string) (string, error) { return "", nil }
	if namesFunctions {
		module = func(names, maps []string, h explore.Holding[string], groups [][]string) (string, error) {
			c, err := g.client()
			if err != nil {
				return "", err
			}
			return c.ModuleSymmetric(names, maps, h, groups)
		}
	}
	return explore.Symmetry{
		TellsApart: func(atom clause.AtomWire, params, maps []int, h explore.Holding[int], groups [][]string) (string, error) {
			c, err := g.client()
			if err != nil {
				return "", err
			}
			return c.Symmetric(atom, params, maps, h, groups)
		},
		ModuleTellsApart:      module,
		EnvironmentTellsApart: explore.ReadsNoBody,
	}
}

func (g *lazyGlue) Guard(atom clause.AtomWire, values [][]*value.Value) ([]bool, error) {
	c, err := g.client()
	if err != nil {
		return nil, err
	}
	return c.Guard(atom, values)
}

func (g *lazyGlue) Post(atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error) {
	c, err := g.client()
	if err != nil {
		return nil, err
	}
	return c.Post(atom, values)
}

func (g *lazyGlue) Decide(function string, values [][]*value.Value) ([]*bool, error) {
	c, err := g.client()
	if err != nil {
		return nil, err
	}
	return c.Decide(function, values)
}

func (g *lazyGlue) Apply(function string, values [][]*value.Value) ([]*value.Value, error) {
	c, err := g.client()
	if err != nil {
		return nil, err
	}
	return c.Apply(function, values)
}

func (g *lazyGlue) Ghosts(event string, envs []glue.Binding) ([][]*value.Value, error) {
	c, err := g.client()
	if err != nil {
		return nil, err
	}
	return c.Ghosts(event, envs)
}

func (g *lazyGlue) Invariants(envs []glue.Binding) ([][]string, error) {
	c, err := g.client()
	if err != nil {
		return nil, err
	}
	return c.Invariants(envs)
}

func (g *lazyGlue) Inputs(function string, values [][]*value.Value) ([][][]*value.Value, error) {
	c, err := g.client()
	if err != nil {
		return nil, err
	}
	return c.Inputs(function, values)
}
