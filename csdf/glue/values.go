package glue

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
)

// wire is a value as the protocol carries it, in the tagged JSON encoding
// (value.ToWire, value.FromWire).
type wire struct{ v *value.Value }

func (w wire) MarshalJSON() ([]byte, error) { return value.ToWire(w.v) }

func (w *wire) UnmarshalJSON(b []byte) error {
	v, err := value.FromWire(b)
	if err != nil {
		return err
	}
	w.v = v
	return nil
}

func wires(vs []*value.Value) []wire {
	out := make([]wire, len(vs))
	for i, v := range vs {
		out[i] = wire{v}
	}
	return out
}

func wireLists(values [][]*value.Value) [][]wire {
	out := make([][]wire, len(values))
	for i, vs := range values {
		out[i] = wires(vs)
	}
	return out
}

func unwired(ws []wire) []*value.Value {
	out := make([]*value.Value, len(ws))
	for i, w := range ws {
		out[i] = w.v
	}
	return out
}

// results asks request and reads the results of its answer into results,
// one per list of values asked, n of them; what names the asker in an
// error.
func results[T any](c *Client, what string, request map[string]any, n int) ([]T, error) {
	var answer struct {
		Results *[]T    `json:"results"`
		Error   *string `json:"error"`
	}
	if err := c.request(request, &answer); err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	switch {
	case answer.Error != nil:
		return nil, fmt.Errorf("%s: an error: %s", what, *answer.Error)
	case answer.Results == nil:
		return nil, errors.New(what + ": the answer says neither results nor an error")
	case len(*answer.Results) != n:
		return nil, fmt.Errorf("%s: %d results for %d lists of values", what, len(*answer.Results), n)
	}
	return *answer.Results, nil
}

// Guard says, per list of values of its arguments, whether the atom holds.
func (c *Client) Guard(atom clause.AtomWire, values [][]*value.Value) ([]bool, error) {
	return results[bool](c, "glue.Client.Guard", map[string]any{"op": "guard", "atom": atom, "values": wireLists(values)}, len(values))
}

// Post gives, per list of values of the arguments before the step, the
// lists of values after the step the atom allows, one value per primed
// argument, in order.
func (c *Client) Post(atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error) {
	got, err := results[[][]wire](c, "glue.Client.Post", map[string]any{"op": "post", "atom": atom, "values": wireLists(values)}, len(values))
	if err != nil {
		return nil, err
	}
	out := make([][][]*value.Value, len(got))
	for i, afters := range got {
		out[i] = make([][]*value.Value, len(afters))
		for j, after := range afters {
			out[i][j] = unwired(after)
		}
	}
	return out, nil
}

// Inputs gives, per list of values of the state before the step, the
// valuations the input function returns of the fields it gives, each a
// list of values in the order it gives them (docs/NEXT_STATE_FUNCTIONS.md,
// Input functions); a glue whose hello does not list inputs is not asked.
func (c *Client) Inputs(function string, values [][]*value.Value) ([][][]*value.Value, error) {
	if !c.Supports("inputs") {
		return nil, fmt.Errorf("glue.Client.Inputs: the %s glue does not answer inputs, which the input function %s needs", c.language, function)
	}
	got, err := results[[][]wire](c, "glue.Client.Inputs", map[string]any{"op": "inputs", "function": function, "values": wireLists(values)}, len(values))
	if err != nil {
		return nil, err
	}
	return unwiredLists(got), nil
}

// unwiredLists are the values of each list of lists of wires.
func unwiredLists(got [][][]wire) [][][]*value.Value {
	out := make([][][]*value.Value, len(got))
	for i, lists := range got {
		out[i] = make([][]*value.Value, len(lists))
		for j, l := range lists {
			out[i][j] = unwired(l)
		}
	}
	return out
}
