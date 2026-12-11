package gluelaunch

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// Lazy is the glue of a pass over CSDF-IR reading one diagram (SoleClientOf),
// started at the first question and sent the checks data first
// (docs/GLUE_COMMANDS.md, Checks data and checks code): a pass asking it
// nothing starts no glue, and needs none given or on the PATH. It answers
// as a protocol.Client does, an explore.Side among them; Close ends the glue
// if it was started.
type Lazy struct {
	given    GivenGlues
	recorded *core.Language
	data     []byte
	// properties says whether the checks data names updates of ghosts or
	// invariants, whose reads only the glue tells.
	properties bool
	env        func(string) string
	stderr     io.Writer

	c     *protocol.Client
	code  protocol.DataChecks
	close func() error
	err   error
}

// NewLazy is the glue of the language recorded, nil for none, among
// given, of the checks data data, not started; properties says whether the
// data names updates of ghosts or invariants.
func NewLazy(given GivenGlues, recorded *core.Language, data []byte, properties bool, env func(string) string, stderr io.Writer) *Lazy {
	return &Lazy{given: given, recorded: recorded, data: data, properties: properties, env: env, stderr: stderr}
}

// Client is the glue, started at the first call.
func (g *Lazy) Client() (*protocol.Client, error) {
	if g.c != nil || g.err != nil {
		return g.c, g.err
	}
	c, closeGlue, err := SoleClientOf(g.given, g.recorded, g.env, g.stderr)
	if err != nil {
		g.err = err
		return nil, err
	}
	g.c, g.close = c, closeGlue
	if c.Supports(protocol.OpChecks) {
		if g.code, err = c.ChecksCode(g.data); err != nil {
			g.err = err
			return nil, err
		}
	}
	return c, nil
}

// Started says whether the glue was started.
func (g *Lazy) Started() bool { return g.c != nil }

// Close ends the glue if it was started.
func (g *Lazy) Close() error {
	if g.close == nil {
		return nil
	}
	return g.close()
}

// Reads are what the updates of the ghosts and the invariants of the
// checks data read, as the glue says: what a pass over CSDF-IR keeps for
// the properties (csdfirbmcshrink -cone, csdfirbmcshrink -por). Checks data of no ghost and no
// invariant asks no glue and reads nothing.
func (g *Lazy) Reads() (protocol.Checks, error) {
	if !g.properties {
		return protocol.Checks{}, nil
	}
	if _, err := g.Client(); err != nil {
		return protocol.Checks{}, fmt.Errorf("the checks data names updates of ghosts or invariants, whose reads only their glue tells: %w", err)
	}
	return protocol.Checks{Ghosts: g.code.Ghosts, Invariants: g.code.Invariants}, nil
}

// Types are the values of the types of the checks data, an object of a
// type -> its DOMAIN, as the glue's DEFS give them (docs/GLUE_COMMANDS.md,
// Types in DEFS; checks.Data.TypesGiven reads them). A glue that does not
// answer checks with types is refused.
func (g *Lazy) Types() (json.RawMessage, error) {
	if _, err := g.Client(); err != nil {
		return nil, fmt.Errorf("the checks data names the functions of its types, whose values only their glue gives: %w", err)
	}
	if g.code.Types == nil {
		return nil, fmt.Errorf("the checks data names the functions of its types, and the %s glue does not answer checks, which gives them", g.c.Language())
	}
	return g.code.Types, nil
}

// Symmetric is the glue's answer to symmetric (protocol.Client.Symmetric).
func (g *Lazy) Symmetric(atom clause.AtomWire, params, maps []int, h protocol.Holding[int], groups [][]string) (string, error) {
	c, err := g.Client()
	if err != nil {
		return "", err
	}
	return c.Symmetric(atom, params, maps, h, groups)
}

// ModuleSymmetric is the glue's answer to module_symmetric
// (protocol.Client.ModuleSymmetric).
func (g *Lazy) ModuleSymmetric(names, maps []string, h protocol.Holding[string], groups [][]string) (string, error) {
	c, err := g.Client()
	if err != nil {
		return "", err
	}
	return c.ModuleSymmetric(names, maps, h, groups)
}

// Guard is the glue's answer to guard (protocol.Client.Guard).
func (g *Lazy) Guard(atom clause.AtomWire, values [][]*value.Value) ([]bool, error) {
	c, err := g.Client()
	if err != nil {
		return nil, err
	}
	return c.Guard(atom, values)
}

// Post is the glue's answer to post (protocol.Client.Post).
func (g *Lazy) Post(atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error) {
	c, err := g.Client()
	if err != nil {
		return nil, err
	}
	return c.Post(atom, values)
}

// Decide is the glue's answer to decide (protocol.Client.Decide).
func (g *Lazy) Decide(function string, values [][]*value.Value) ([]*bool, error) {
	c, err := g.Client()
	if err != nil {
		return nil, err
	}
	return c.Decide(function, values)
}

// Apply is the glue's answer to apply (protocol.Client.Apply).
func (g *Lazy) Apply(function string, values [][]*value.Value) ([]*value.Value, error) {
	c, err := g.Client()
	if err != nil {
		return nil, err
	}
	return c.Apply(function, values)
}

// Ghosts is the glue's answer to ghosts (protocol.Client.Ghosts).
func (g *Lazy) Ghosts(event string, envs []protocol.Binding) ([][]*value.Value, error) {
	c, err := g.Client()
	if err != nil {
		return nil, err
	}
	return c.Ghosts(event, envs)
}

// Invariants is the glue's answer to invariants (protocol.Client.Invariants).
func (g *Lazy) Invariants(envs []protocol.Binding) ([][]string, error) {
	c, err := g.Client()
	if err != nil {
		return nil, err
	}
	return c.Invariants(envs)
}

// Inputs is the glue's answer to inputs (protocol.Client.Inputs).
func (g *Lazy) Inputs(function string, values [][]*value.Value) ([][][]*value.Value, error) {
	c, err := g.Client()
	if err != nil {
		return nil, err
	}
	return c.Inputs(function, values)
}
