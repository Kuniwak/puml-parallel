package inprocess

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// request is a request of evaluation of the evaluator protocol
// (csdfbmc/protocol.py), its values in the tagged encoding of the wire.
type request struct {
	Op       string                       `json:"op"`
	Atom     clause.AtomWire              `json:"atom"`
	Function string                       `json:"function"`
	Event    string                       `json:"event"`
	Values   [][]json.RawMessage          `json:"values"`
	Envs     []map[string]json.RawMessage `json:"envs"`
}

// Serve answers the requests of evaluation of the evaluator protocol by
// side, one JSON request per line of in and one JSON answer per line of
// out, in order, until in ends: guard, post, inputs, decide, apply, ghosts
// and invariants. It answers {"results": ...}, or {"error": MESSAGE} when
// side cannot answer or the request is none of these; the error it gives
// is of reading in or writing out.
func Serve(in io.Reader, out io.Writer, side explore.Side) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<30)
	w := bufio.NewWriter(out)
	for scanner.Scan() {
		answer, err := answerOf(scanner.Bytes(), side)
		if err != nil {
			answer = map[string]any{"error": err.Error()}
		}
		line, err := json.Marshal(answer)
		if err != nil {
			line, _ = json.Marshal(map[string]any{"error": err.Error()})
		}
		w.Write(append(line, '\n'))
		if err := w.Flush(); err != nil {
			return fmt.Errorf("inprocess.Serve: %w", err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("inprocess.Serve: %w", err)
	}
	return nil
}

// answerOf is side's answer to the request line.
func answerOf(line []byte, side explore.Side) (any, error) {
	var r request
	if err := json.Unmarshal(line, &r); err != nil {
		return nil, err
	}
	var results any
	var err error
	switch r.Op {
	case "guard", "post", "inputs", "decide", "apply":
		var values [][]*value.Value
		if values, err = valuesOf(r.Values); err != nil {
			return nil, err
		}
		results, err = askValues(side, r, values)
	case "ghosts", "invariants":
		var envs []glue.Binding
		if envs, err = bindingsOf(r.Envs); err != nil {
			return nil, err
		}
		if r.Op == "ghosts" {
			var got [][]*value.Value
			got, err = side.Ghosts(r.Event, envs)
			results = wiredLists(got)
		} else {
			var got [][]string
			got, err = side.Invariants(envs)
			for i := range got {
				if got[i] == nil {
					got[i] = []string{}
				}
			}
			results = got
		}
	default:
		return nil, fmt.Errorf("the request %s is none of evaluation", r.Op)
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"results": results}, nil
}

// askValues is side's results of the request r of lists of values.
func askValues(side explore.Side, r request, values [][]*value.Value) (any, error) {
	switch r.Op {
	case "guard":
		return side.Guard(r.Atom, values)
	case "post":
		got, err := side.Post(r.Atom, values)
		return wiredListsOfLists(got), err
	case "inputs":
		got, err := side.Inputs(r.Function, values)
		return wiredListsOfLists(got), err
	case "decide":
		return side.Decide(r.Function, values)
	default:
		got, err := side.Apply(r.Function, values)
		return wired(got), err
	}
}

// wire is a value written in the tagged encoding of the wire.
type wire struct{ v *value.Value }

func (w wire) MarshalJSON() ([]byte, error) { return value.ToWire(w.v) }

func wired(vs []*value.Value) []wire {
	out := make([]wire, len(vs))
	for i, v := range vs {
		out[i] = wire{v}
	}
	return out
}

func wiredLists(vss [][]*value.Value) [][]wire {
	out := make([][]wire, len(vss))
	for i, vs := range vss {
		out[i] = wired(vs)
	}
	return out
}

func wiredListsOfLists(vsss [][][]*value.Value) [][][]wire {
	out := make([][][]wire, len(vsss))
	for i, vss := range vsss {
		out[i] = wiredLists(vss)
	}
	return out
}

// valuesOf are the values of each list of raw.
func valuesOf(raw [][]json.RawMessage) ([][]*value.Value, error) {
	out := make([][]*value.Value, len(raw))
	for i, list := range raw {
		out[i] = make([]*value.Value, len(list))
		for j, r := range list {
			v, err := value.FromWire(r)
			if err != nil {
				return nil, err
			}
			out[i][j] = v
		}
	}
	return out, nil
}

// bindingsOf are the bindings of raw.
func bindingsOf(raw []map[string]json.RawMessage) ([]glue.Binding, error) {
	out := make([]glue.Binding, len(raw))
	for i, env := range raw {
		out[i] = glue.Binding{}
		for name, r := range env {
			v, err := value.FromWire(r)
			if err != nil {
				return nil, err
			}
			out[i][name] = v
		}
	}
	return out, nil
}
