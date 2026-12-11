package inprocess

import (
	"bytes"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// aSummary is the answer to checks of a module of one type.
var aSummary = checks.Summary{Types: map[string]checks.Domain{"N": checks.Listed(value.Int(0))}, Environment: map[string]string{},
	Ghosts: []checks.SummaryGhost{}, Invariants: []checks.SummaryInvariant{}}

func TestServeAnswersEachRequestOfEvaluationByTheSideAndChecksByTheSummary(t *testing.T) {
	tests := map[string]struct {
		request string
		want    string
	}{
		"guard":      {`{"op": "guard", "atom": {"text": ["", " < ", ""], "holes": [0, 1], "primed": [false, false]}, "values": [[1, 2], [2, 1]]}`, `{"results":[true,false]}`},
		"post":       {`{"op": "post", "atom": {"text": ["", " == ", " + 1"], "holes": [1, 0], "primed": [false, true]}, "values": [[2]]}`, `{"results":[[[3]]]}`},
		"transform":  {`{"op": "transform", "post": {"text": ["Step(", ")"], "holes": [0], "primed": [false]}, "values": [[1], [2]]}`, `{"results":[[{"n":2}],[{"n":3}]]}`},
		"inputs":     {`{"op": "inputs", "function": "Jobs", "values": [[1]]}`, `{"results":[[[1,"a"]]]}`},
		"decide":     {`{"op": "decide", "function": "it rains", "values": [[]]}`, `{"results":[true]}`},
		"apply":      {`{"op": "apply", "function": "f($_0)", "values": [[2]]}`, `{"results":[2]}`},
		"ghosts":     {`{"op": "ghosts", "event": "e", "envs": [{"g": 1}]}`, `{"results":[[2]]}`},
		"invariants": {`{"op": "invariants", "envs": [{"g": 0}, {"g": 1}]}`, `{"results":[[],["small"]]}`},
		"an atom not compiled": {`{"op": "guard", "atom": {"text": ["x"], "holes": [], "primed": []}, "values": [[]]}`,
			`{"error":"the guard atom \"x\" is none of the atoms compiled"}`},
		"checks":          {`{"op": "checks"}`, `{"types":{"N":{"values":[0]}},"environment":{},"ghosts":[],"invariants":[]}`},
		"another request": {`{"op": "render"}`, `{"error":"the request render is none of evaluation"}`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var out bytes.Buffer

			// Execute
			err := Serve(strings.NewReader(tc.request+"\n"), &out, aSide(), aSummary)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tc.want+"\n", out.String()); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestServeAnswersEveryLineInOrderUntilTheInputEnds(t *testing.T) {
	// Setup
	in := `{"op": "decide", "function": "it rains", "values": [[]]}` + "\n" + `{"op": "apply", "function": "f($_0)", "values": [[1], [2]]}` + "\n"
	var out bytes.Buffer

	// Execute
	err := Serve(strings.NewReader(in), &out, aSide(), aSummary)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff("{\"results\":[true]}\n{\"results\":[1,2]}\n", out.String()); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}
