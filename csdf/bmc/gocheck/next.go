package gocheck

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
)

// nextOptions are the arguments of csdfbmc next the executable takes.
type nextOptions struct {
	diagram string
	query   inprocess.Query
}

// errNextQuestion is neither or both of the questions next answers.
var errNextQuestion = errors.New("give --initial, or both --state and --edge")

func parseNext(args []string, stderr io.Writer) (*nextOptions, error) {
	o := &nextOptions{query: inprocess.Query{Env: map[string]bool{}}}
	fs := flag.NewFlagSet("csdfbmc next", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: csdfbmc-go next <diagram.json> (--initial | --state JSON --edge N) [--env NAME=true|false]...")
	}
	var state string
	edge := -1
	fs.BoolVar(&o.query.Initial, "initial", false, "the values of the start state")
	fs.StringVar(&state, "state", "", "the current state, as a runtime state")
	fs.IntVar(&edge, "edge", -1, "the outgoing edge taken, numbered from 0 in the diagram's order")
	fs.Var(envFlag(o.query.Env), "env", "give the declared function NAME the value true or false (repeatable)")
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return nil, err
	}
	switch len(positional) {
	case 0:
		return nil, fmt.Errorf("give the diagram, as csdfpromote -format json prints it")
	case 1:
		o.diagram = positional[0]
	default:
		return nil, fmt.Errorf("one diagram is asked of, not also %s", strings.Join(positional[1:], " "))
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if o.query.Initial == (set["state"] || set["edge"]) || set["state"] != set["edge"] {
		return nil, errNextQuestion
	}
	if o.query.Initial {
		return o, nil
	}
	var s struct {
		StateID string `json:"state_id"`
		Values  []struct {
			Value json.RawMessage `json:"value"`
		} `json:"values"`
	}
	if !strings.HasPrefix(strings.TrimSpace(state), "{") {
		return nil, fmt.Errorf("--state must be a runtime state object with state_id and values")
	}
	if err := json.Unmarshal([]byte(state), &s); err != nil {
		return nil, fmt.Errorf("--state: %w", err)
	}
	o.query.State, o.query.Edge = s.StateID, edge
	for _, v := range s.Values {
		o.query.Values = append(o.query.Values, v.Value)
	}
	return o, nil
}

// mainNext is csdfbmc next on args: what the clauses admit at a value
// prompt, printed as csdfbmc next prints it; the exit status: 0, or 2 when
// the inputs cannot be read.
func mainNext(args []string, stdout, stderr io.Writer, atoms inprocess.Atoms, module checks.Module) int {
	o, err := parseNext(args, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "csdfbmc next: %v\n", err)
		return 2
	}
	data, err := os.ReadFile(o.diagram)
	if err != nil {
		fmt.Fprintf(stderr, "csdfbmc next: %v\n", err)
		return 2
	}
	cs, err := inprocess.Candidates(data, atoms, module, o.query)
	if err != nil {
		fmt.Fprintf(stderr, "csdfbmc next: %v\n", err)
		return 2
	}
	WriteCandidates(stdout, cs)
	return 0
}

// WriteCandidates writes cs as csdfbmc next prints them:
// {"candidates": [{"params": {...}, "values": [...]}, ...]}, each value as
// csdfbmc.values.encode carries it.
func WriteCandidates(w io.Writer, cs []explore.Candidate) {
	var b strings.Builder
	b.WriteString(`{"candidates": [`)
	for i, c := range cs {
		sep(&b, i)
		b.WriteString(`{"params": {`)
		for j, p := range c.Params {
			sep(&b, j)
			b.WriteString(value.QuoteJSON(p.Name) + ": ")
			value.WriteJSON(&b, p.Value)
		}
		b.WriteString(`}, "values": [`)
		for j, v := range c.Values {
			sep(&b, j)
			value.WriteJSON(&b, v)
		}
		b.WriteString("]}")
	}
	b.WriteString("]}\n")
	io.WriteString(w, b.String())
}
