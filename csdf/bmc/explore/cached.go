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
	return &cached{side: side, atomNames: map[wireID]*value.Value{}, fnNames: map[string]*value.Value{}}
}

type cached struct {
	side      Side
	atomNames map[wireID]*value.Value
	fnNames   map[string]*value.Value
	guards    value.Table[bool]
	posts     value.Table[[][]*value.Value]
	decided   value.Table[*bool]
	applied   value.Table[*value.Value]
}

// remembered gives the answer of each of values, asked under name: those
// table keeps from before, and the others asked of ask at once, each
// once, and kept.
func remembered[T any](table *value.Table[T], name *value.Value, values [][]*value.Value, ask func([][]*value.Value) ([]T, error)) ([]T, error) {
	out := make([]T, len(values))
	keys := make([]value.State, len(values))
	var missing [][]*value.Value
	var missingKeys []value.State
	var pending value.Table[bool]
	for i, vs := range values {
		keys[i] = slices.Concat(value.State{name}, vs)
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

// wireID tells apart the atoms whose wires share their slices, which
// atoms of the same content mostly do: the atoms of a model are made once.
type wireID struct {
	text          *string
	holes         *int
	primed        *bool
	nText, nHoles int
	nPrimed       int
}

func idOf(a clause.AtomWire) wireID {
	id := wireID{nText: len(a.Text), nHoles: len(a.Holes), nPrimed: len(a.Primed)}
	if len(a.Text) > 0 {
		id.text = &a.Text[0]
	}
	if len(a.Holes) > 0 {
		id.holes = &a.Holes[0]
	}
	if len(a.Primed) > 0 {
		id.primed = &a.Primed[0]
	}
	return id
}

// atomName is the name of a, by which its answers are kept, made once for
// the atoms that share its slices.
func (c *cached) atomName(a clause.AtomWire) *value.Value {
	id := idOf(a)
	if n, ok := c.atomNames[id]; ok {
		return n
	}
	n := value.String(atomName(a))
	c.atomNames[id] = n
	return n
}

// fnName is the name of the function, by which its answers are kept.
func (c *cached) fnName(function string) *value.Value {
	if n, ok := c.fnNames[function]; ok {
		return n
	}
	n := value.String(function)
	c.fnNames[function] = n
	return n
}

func atomName(a clause.AtomWire) string {
	name := core.AtomKey(a)
	for _, p := range a.Primed {
		name += "|" + strconv.FormatBool(p)
	}
	return name
}

func (c *cached) Guard(atom clause.AtomWire, values [][]*value.Value) ([]bool, error) {
	return remembered(&c.guards, c.atomName(atom), values, func(vs [][]*value.Value) ([]bool, error) { return c.side.Guard(atom, vs) })
}

func (c *cached) Post(atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error) {
	return remembered(&c.posts, c.atomName(atom), values, func(vs [][]*value.Value) ([][][]*value.Value, error) { return c.side.Post(atom, vs) })
}

func (c *cached) Decide(function string, values [][]*value.Value) ([]*bool, error) {
	return remembered(&c.decided, c.fnName(function), values, func(vs [][]*value.Value) ([]*bool, error) { return c.side.Decide(function, vs) })
}

func (c *cached) Apply(function string, values [][]*value.Value) ([]*value.Value, error) {
	return remembered(&c.applied, c.fnName(function), values, func(vs [][]*value.Value) ([]*value.Value, error) { return c.side.Apply(function, vs) })
}

func (c *cached) Ghosts(event string, envs []glue.Binding) ([][]*value.Value, error) {
	return c.side.Ghosts(event, envs)
}

func (c *cached) Invariants(envs []glue.Binding) ([][]string, error) {
	return c.side.Invariants(envs)
}
