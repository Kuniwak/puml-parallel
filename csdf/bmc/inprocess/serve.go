package inprocess

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// request is a request of evaluation of the evaluator protocol
// (csdfbmc/protocol.py), its values in the tagged encoding of the wire.
type request struct {
	Op       protocol.Op        `json:"op"`
	Atom     clause.AtomWire    `json:"atom"`
	Post     clause.AtomWire    `json:"post"`
	Function string             `json:"function"`
	Event    string             `json:"event"`
	Values   [][]value.Wire     `json:"values"`
	Envs     []protocol.Binding `json:"envs"`
}

// Served is what Serve answers by: an explore.Side answering the next-state
// functions too, as Side does.
type Served interface {
	explore.Side
	Transform(post clause.AtomWire, values [][]*value.Value) ([][]map[string]*value.Value, error)
}

// Serve answers the requests of evaluation of the evaluator protocol by
// side, one JSON request per line of in and one JSON answer per line of
// out, in order, until in ends: guard, post, transform, inputs, decide,
// apply, ghosts and invariants, answered {"results": ...}, and checks,
// answered summary, what the checks module the evaluator was built of
// gives (the answer to checks carrying the checks data,
// docs/GLUE_COMMANDS.md). It answers {"error": MESSAGE} when side cannot
// answer or the request is none of these; the error it gives is of reading
// in or writing out.
func Serve(in io.Reader, out io.Writer, side Served, summary checks.Summary) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<30)
	w := bufio.NewWriter(out)
	for scanner.Scan() {
		answer, err := answerOf(scanner.Bytes(), side, summary)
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

// answerOf is side's answer to the request line, summary of checks.
func answerOf(line []byte, side Served, summary checks.Summary) (any, error) {
	var r request
	if err := json.Unmarshal(line, &r); err != nil {
		return nil, err
	}
	var results any
	var err error
	switch r.Op {
	case protocol.OpChecks:
		return summary, nil
	case protocol.OpGuard, protocol.OpPost, protocol.OpTransform, protocol.OpInputs, protocol.OpDecide, protocol.OpApply:
		results, err = askValues(side, r, value.UnwiredLists(r.Values))
	case protocol.OpGhosts, protocol.OpInvariants:
		if r.Op == protocol.OpGhosts {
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
func askValues(side Served, r request, values [][]*value.Value) (any, error) {
	switch r.Op {
	case protocol.OpGuard:
		return side.Guard(r.Atom, values)
	case protocol.OpPost:
		got, err := side.Post(r.Atom, values)
		return value.WireListsOfLists(got), err
	case protocol.OpTransform:
		got, err := side.Transform(r.Post, values)
		return value.WireRecordLists(got), err
	case protocol.OpInputs:
		got, err := side.Inputs(r.Function, values)
		return value.WireListsOfLists(got), err
	case protocol.OpDecide:
		return side.Decide(r.Function, values)
	default:
		got, err := side.Apply(r.Function, values)
		return value.Wires(got), err
	}
}
