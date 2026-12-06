package explore

import (
	"slices"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// Cached is side answering each list of values of an atom or a function
// as side answered it the first time, which a pure atom and a function of
// the environment allow (csdfbmc/protocol.py): a request asks side only the
// lists it was not asked before, each once. An atom is known by its
// content, its text, holes and which arguments are primed. The ghosts and
// invariants requests go to side as they are. The Side Cached gives is for
// one goroutine at a time.
func Cached(side Side) Side {
	return &cached{side: side, fnNames: map[string]*value.Value{}}
}

// CachedSides gives each call a side answering as side does through a
// cache of its own (Cached): the sides Adapt asks, one for each goroutine.
func CachedSides(side Side) func() Side {
	return func() Side { return Cached(side) }
}

type cached struct {
	side    Side
	fnNames map[string]*value.Value
	guards  value.Table[bool]
	posts   value.Table[[][]*value.Value]
	decided value.Table[*bool]
	applied value.Table[*value.Value]
	inputs  value.Table[[][]*value.Value]
}

// remembered gives the answer of each of values, asked under name: those
// table keeps from before, and the others asked of ask at once, each
// once, and kept.
func remembered[T any](table *value.Table[T], name *value.Value, values [][]*value.Value, ask func([][]*value.Value) ([]T, error)) ([]T, error) {
	out := make([]T, len(values))
	if keptAll(table, name, values, out) {
		return out, nil
	}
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

// keptAll says whether table keeps the answer of each of values, asked
// under name, putting them in out; the keys it looks up are made in
// place, none kept.
func keptAll[T any](table *value.Table[T], name *value.Value, values [][]*value.Value, out []T) bool {
	for i, vs := range values {
		got, ok := keptOne(table, name, vs)
		if !ok {
			return false
		}
		out[i] = got
	}
	return true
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

// named is a Side that keeps answers by the name of an atom, which the
// walk gives as the atom's name made once when the model is loaded.
type named interface {
	guardNamed(name *value.Value, atom clause.AtomWire, values [][]*value.Value) ([]bool, error)
	// guardKept is the answer kept of the guard atom by name of args, and
	// whether one is kept.
	guardKept(name *value.Value, args []*value.Value) (holds, kept bool)
	// postKept is the answer kept of the post atom by name of before.
	postKept(name *value.Value, before []*value.Value) ([][]*value.Value, bool)
	// inputsKept is the answer kept of the input function of ins.
	inputsKept(function string, ins []*value.Value) ([][]*value.Value, bool)
	postNamed(name *value.Value, atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error)
}

func (c *cached) Guard(atom clause.AtomWire, values [][]*value.Value) ([]bool, error) {
	return c.guardNamed(value.String(atomName(atom)), atom, values)
}

func (c *cached) guardNamed(name *value.Value, atom clause.AtomWire, values [][]*value.Value) ([]bool, error) {
	return remembered(&c.guards, name, values, func(vs [][]*value.Value) ([]bool, error) { return c.side.Guard(atom, vs) })
}

func (c *cached) guardKept(name *value.Value, args []*value.Value) (holds, kept bool) {
	return keptOne(&c.guards, name, args)
}

func (c *cached) postKept(name *value.Value, before []*value.Value) ([][]*value.Value, bool) {
	return keptOne(&c.posts, name, before)
}

func (c *cached) inputsKept(function string, ins []*value.Value) ([][]*value.Value, bool) {
	return keptOne(&c.inputs, c.fnName(function), ins)
}

// keptOne is the answer table keeps of args, asked under name, and
// whether it keeps one; the key it looks up is made in place.
func keptOne[T any](table *value.Table[T], name *value.Value, args []*value.Value) (T, bool) {
	var buf [inPlace]*value.Value
	return table.Get(append(append(buf[:0], name), args...))
}

func (c *cached) Post(atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error) {
	return c.postNamed(value.String(atomName(atom)), atom, values)
}

func (c *cached) postNamed(name *value.Value, atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error) {
	return remembered(&c.posts, name, values, func(vs [][]*value.Value) ([][][]*value.Value, error) { return c.side.Post(atom, vs) })
}

func (c *cached) Decide(function string, values [][]*value.Value) ([]*bool, error) {
	return remembered(&c.decided, c.fnName(function), values, func(vs [][]*value.Value) ([]*bool, error) { return c.side.Decide(function, vs) })
}

func (c *cached) Apply(function string, values [][]*value.Value) ([]*value.Value, error) {
	return remembered(&c.applied, c.fnName(function), values, func(vs [][]*value.Value) ([]*value.Value, error) { return c.side.Apply(function, vs) })
}

func (c *cached) Inputs(function string, values [][]*value.Value) ([][][]*value.Value, error) {
	return remembered(&c.inputs, c.fnName(function), values, func(vs [][]*value.Value) ([][][]*value.Value, error) { return c.side.Inputs(function, vs) })
}

func (c *cached) Ghosts(event string, envs []glue.Binding) ([][]*value.Value, error) {
	return c.side.Ghosts(event, envs)
}

func (c *cached) Invariants(envs []glue.Binding) ([][]string, error) {
	return c.side.Invariants(envs)
}
