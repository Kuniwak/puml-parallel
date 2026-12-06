package glue

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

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
	return results[bool](c, "glue.Client.Guard", map[string]any{"op": "guard", "atom": atom, "values": value.WireLists(values)}, len(values))
}

// Post gives, per list of values of the arguments before the step, the
// lists of values after the step the atom allows, one value per primed
// argument, in order.
func (c *Client) Post(atom clause.AtomWire, values [][]*value.Value) ([][][]*value.Value, error) {
	got, err := results[[][]value.Wire](c, "glue.Client.Post", map[string]any{"op": "post", "atom": atom, "values": value.WireLists(values)}, len(values))
	if err != nil {
		return nil, err
	}
	return unwiredLists(got), nil
}

// Inputs gives, per list of values of the state before the step, the
// valuations the input function returns of the fields it gives, each a
// list of values in the order it gives them (docs/NEXT_STATE_FUNCTIONS.md,
// Input functions); a glue whose hello does not list inputs is not asked.
func (c *Client) Inputs(function string, values [][]*value.Value) ([][][]*value.Value, error) {
	if !c.Supports("inputs") {
		return nil, fmt.Errorf("glue.Client.Inputs: the %s glue does not answer inputs, which the input function %s needs", c.language, function)
	}
	got, err := results[[][]value.Wire](c, "glue.Client.Inputs", map[string]any{"op": "inputs", "function": function, "values": value.WireLists(values)}, len(values))
	if err != nil {
		return nil, err
	}
	return unwiredLists(got), nil
}

// unwiredLists are the values of each list of lists of wires.
func unwiredLists(got [][][]value.Wire) [][][]*value.Value {
	out := make([][][]*value.Value, len(got))
	for i, lists := range got {
		out[i] = value.UnwiredLists(lists)
	}
	return out
}
