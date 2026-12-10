package inprocess

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// request is a request of evaluation of the evaluator protocol
// (csdfbmc/protocol.py), its values in the tagged encoding of the wire.
type request struct {
	Op       string          `json:"op"`
	Atom     clause.AtomWire `json:"atom"`
	Post     clause.AtomWire `json:"post"`
	Function string          `json:"function"`
	Event    string          `json:"event"`
	Values   [][]value.Wire  `json:"values"`
	Envs     []glue.Binding  `json:"envs"`
}

// Serve answers the requests of evaluation of the evaluator protocol by
// side, one JSON request per line of in and one JSON answer per line of
// out, in order, until in ends: guard, post, transform, inputs, decide,
// apply, ghosts and invariants. It answers {"results": ...}, or {"error": MESSAGE} when
// side cannot answer or the request is none of these; the error it gives
// is of reading in or writing out.
func Serve(in io.Reader, out io.Writer, side *Side) error {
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
func answerOf(line []byte, side *Side) (any, error) {
	var r request
	if err := json.Unmarshal(line, &r); err != nil {
		return nil, err
	}
	var results any
	var err error
	switch r.Op {
	case "guard", "post", "transform", "inputs", "decide", "apply":
		results, err = askValues(side, r, value.UnwiredLists(r.Values))
	case "ghosts", "invariants":
		if r.Op == "ghosts" {
			var got [][]*value.Value
			got, err = side.Ghosts(r.Event, r.Envs)
			results = value.WireLists(got)
		} else {
			var got [][]string
			got, err = side.Invariants(r.Envs)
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
func askValues(side *Side, r request, values [][]*value.Value) (any, error) {
	switch r.Op {
	case "guard":
		return side.Guard(r.Atom, values)
	case "post":
		got, err := side.Post(r.Atom, values)
		return value.WireListsOfLists(got), err
	case "transform":
		got, err := side.Transform(r.Post, values)
		return wiredRecords(got), err
	case "inputs":
		got, err := side.Inputs(r.Function, values)
		return value.WireListsOfLists(got), err
	case "decide":
		return side.Decide(r.Function, values)
	default:
		got, err := side.Apply(r.Function, values)
		return value.Wires(got), err
	}
}

// wiredRecords are the records of each call, each value in the tagged
// encoding of the wire.
func wiredRecords(calls [][]map[string]*value.Value) [][]map[string]value.Wire {
	out := make([][]map[string]value.Wire, len(calls))
	for i, rs := range calls {
		out[i] = make([]map[string]value.Wire, len(rs))
		for j, r := range rs {
			w := make(map[string]value.Wire, len(r))
			for k, v := range r {
				w[k] = value.Wire{V: v}
			}
			out[i][j] = w
		}
	}
	return out
}
