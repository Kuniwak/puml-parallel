package explore

import (
	"slices"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v10/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v10/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v10/csdf/core"
	"github.com/Kuniwak/puml-parallel/v10/csdf/glue"
)

// Cached is side answering each list of values of an atom or a function
// as side answered it the first time, which a pure atom and a function of
// the environment allow (csdfbmc/protocol.py): a request asks side only the
// lists it was not asked before, each once. An atom is known by its
// content, its text, holes and which arguments are primed. The ghosts and
// invariants requests go to side as they are. The Side Cached gives is for
// one goroutine at a time.
func Cached(side Side) Side {
	return &cached{side: side}
}

type cached struct {
	side    Side
	guards  value.Table[bool]
	posts   value.Table[[][]*value.Value]
	decided value.Table[*bool]
	applied value.Table[*value.Value]
}

// remembered gives the answer of each of values, asked under name: those
// table keeps from before, and the others asked of ask at once, each
// once, and kept.
func remembered[T any](table *value.Table[T], name string, values [][]*value.Value, ask func([][]*value.Value) ([]T, error)) ([]T, error) {
	out := make([]T, len(values))
	keys := make([]value.State, len(values))
	var missing [][]*value.Value
	var missingKeys []value.State
	var pending value.Table[bool]
	for i, vs := range values {
		keys[i] = slices.Concat(value.State{value.String(name)}, vs)
		if got, ok := table.Get(keys[i]); ok {
			out[i] = got
			continue
		}
		if _, ok := pending.Get(keys[i]); !ok {
			pending.Put(keys[i], true)
			missing = append(missing, vs)
			missingKeys = append(missingKeys, keys[i])
		}
	}
	if len(missing) == 0 {
		return out, nil
	}
	got, err := ask(missing)
	if err != nil {
		return nil, err
	}
	for i, k := range missingKeys {
		table.Put(k, got[i])
	}
	for i, k := range keys {
		out[i], _ = table.Get(k)
	}
	return out, nil
}

func atomName(a clause.AtomWire) string {
	name := core.AtomKey(a)
	for _, p := range a.Primed {
		name += "|" + strconv.FormatBool(p)
	}
	return name
}

func (c *cached) Guard(atom clause.AtomWire, values [][]*value.Value) ([]bool, error) {
	return remembered(&c.guards, atomName(atom), values, func(vs [][]*value.Value) ([]bool, error) { return c.side.Guard(atom, vs) })
}

func (c *cached) Post(atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error) {
	return remembered(&c.posts, atomName(atom), values, func(vs [][]*value.Value) ([][][]*value.Value, error) { return c.side.Post(atom, vs) })
}

func (c *cached) Decide(function string, values [][]*value.Value) ([]*bool, error) {
	return remembered(&c.decided, function, values, func(vs [][]*value.Value) ([]*bool, error) { return c.side.Decide(function, vs) })
}

func (c *cached) Apply(function string, values [][]*value.Value) ([]*value.Value, error) {
	return remembered(&c.applied, function, values, func(vs [][]*value.Value) ([]*value.Value, error) { return c.side.Apply(function, vs) })
}

func (c *cached) Ghosts(event string, envs []glue.Binding) ([][]*value.Value, error) {
	return c.side.Ghosts(event, envs)
}

func (c *cached) Invariants(envs []glue.Binding) ([][]string, error) {
	return c.side.Invariants(envs)
}
