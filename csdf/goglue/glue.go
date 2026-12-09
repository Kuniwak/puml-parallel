// Package goglue is csdfglue-go (docs/GLUE_COMMANDS.md): the Go glue
// speaking the evaluator protocol (csdfbmc/protocol.py). It renders and
// lifts the constructs as the markers of csdf/gomarkers in its own
// process, answers lint by parsing the atom (compile.Lint), and answers
// the requests of evaluation by an Evaluator, the atoms and the input
// functions it was asked of compiled with its DEFS and the checks data
// (compile.Builder.BuildEvaluator), started again of every atom asked
// before whenever it is asked of a new one.
package goglue

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyprotocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

// Convention is the name of the file of the Go glue's convention
// (docs/GLUE_COMMANDS.md, Definitions).
const Convention = "csdf-defs.go"

// Protocol is the version of the evaluator protocol the glue speaks.
const Protocol = 3

// Evaluator answers the requests of evaluation (inprocess.Serve): Ask is
// its answer, one line of JSON, to the request, one line of JSON.
type Evaluator interface {
	Ask(request []byte) ([]byte, error)
	Close() error
}

// Start is the Evaluator of in, started.
type Start func(in compile.EvaluatorInputs) (Evaluator, error)

// Emit is the files of the model of in, by their slash-separated paths
// (compile.Builder.Emit).
type Emit func(in compile.EmitInputs) (map[string][]byte, error)

// Glue is csdfglue-go of the files of its DEFS.
type Glue struct {
	defs  []string
	start Start
	// provides are the services the glue provides, and emitted its answer
	// to emit of the diagram and the checks data.
	provides []string
	emitted  func(diagram, checks json.RawMessage) ([]byte, error)
	// atoms and inputs are what the glue was asked of, in order; checks
	// the checks data the checks request carried, nil before.
	atoms  []compile.Atom
	inputs []compile.Input
	checks []byte
	// evaluator is the one started of atoms, inputs and checks, nil when
	// none is.
	evaluator Evaluator
}

// New is the glue of the files defs, starting its evaluators by start; it
// does not provide emit, and refuses it.
func New(defs []string, start Start) *Glue {
	return &Glue{defs: slices.Clone(defs), start: start, provides: []string{"evaluation", "rendering"}, emitted: refuseEmit}
}

// NewEmitting is the glue of New that also provides emit, emitting its
// models by emit.
func NewEmitting(defs []string, start Start, emit Emit) *Glue {
	g := New(defs, start)
	g.provides = []string{"evaluation", "rendering", "emit"}
	g.emitted = func(diagram, checks json.RawMessage) ([]byte, error) { return emitted(emit, g.defs, diagram, checks) }
	return g
}

// Serve answers each request, one JSON object per line of in, by one line
// of out, in order, until in ends, and closes the evaluator. The error it
// gives is of reading in or writing out.
func (g *Glue) Serve(in io.Reader, out io.Writer) error {
	defer g.Close()
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<30)
	w := bufio.NewWriter(out)
	for scanner.Scan() {
		w.Write(append(g.Answer(scanner.Bytes()), '\n'))
		if err := w.Flush(); err != nil {
			return fmt.Errorf("goglue.Serve: %w", err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("goglue.Serve: %w", err)
	}
	return nil
}

// Close closes the evaluator started, if any.
func (g *Glue) Close() error {
	if g.evaluator == nil {
		return nil
	}
	err := g.evaluator.Close()
	g.evaluator = nil
	return err
}

// request is a request of the protocol, as far as the glue reads it
// before answering it or passing it on.
type request struct {
	Op       string            `json:"op"`
	Protocol int               `json:"protocol"`
	Atom     clause.AtomWire   `json:"atom"`
	Role     core.Role         `json:"role"`
	Primed   []bool            `json:"primed"`
	Form     forms.Form        `json:"form"`
	Markers  string            `json:"markers"`
	Function string            `json:"function"`
	Values   []json.RawMessage `json:"values"`
	Data     json.RawMessage   `json:"data"`
	Diagram  json.RawMessage   `json:"diagram"`
	Checks   json.RawMessage   `json:"checks"`
}

// supports are the optional requests the glue answers.
var supports = []string{"lift", "lint", "lint_function", "boundaries", "inputs", "checks", "decide", "apply", "ghosts", "invariants"}

// aboutChecks are the requests about the checks, answered after checks.
var aboutChecks = []string{"decide", "apply", "ghosts", "invariants"}

// Answer is the glue's answer to the request line, {"error": MESSAGE}
// when it cannot answer.
func (g *Glue) Answer(line []byte) []byte {
	out, err := g.answer(line)
	if err != nil {
		out, _ = json.Marshal(map[string]string{"error": err.Error()})
	}
	return out
}

func (g *Glue) answer(line []byte) ([]byte, error) {
	// A literal of a form is a number as it is written, an integer or not.
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	var r request
	if err := dec.Decode(&r); err != nil {
		return nil, err
	}
	switch r.Op {
	case "hello":
		if r.Protocol != Protocol {
			return nil, fmt.Errorf("the glue speaks protocol %d, not %d", Protocol, r.Protocol)
		}
		return json.Marshal(map[string]any{"language": gomarkers.Language, "protocol": Protocol, "provides": g.provides,
			"markers": gomarkers.Markers, "reads": gomarkers.Reads, "supports": supports})
	case "render":
		atom, err := gomarkers.Glue{}.Render(r.Form, r.Role, r.Primed)
		if err != nil {
			return nil, err
		}
		return json.Marshal(map[string]any{"atom": atom})
	case "lift":
		lifted, ok, err := gomarkers.Glue{}.Lift(r.Atom, r.Role, r.Markers)
		form := lifted.Form
		if err != nil {
			return nil, err
		}
		if !ok {
			return []byte(`{"lifted":null}`), nil
		}
		return liftAnswer(form, r.Role, r.Atom.Primed)
	case "lint":
		if r.Role != core.RoleGuard && r.Role != core.RolePost {
			return nil, fmt.Errorf("lint asks of an atom in the role 'guard' or 'post', not '%s'", r.Role)
		}
		if why := compile.Lint(r.Atom, r.Role == core.RoleGuard); why != "" {
			return json.Marshal(map[string]any{"ok": false, "why": why})
		}
		return []byte(`{"ok":true}`), nil
	case "lint_function":
		if r.Role != core.RolePost {
			return nil, fmt.Errorf("lint_function asks of an atom in the role 'post', not '%s'", r.Role)
		}
		if r.Atom.Primed == nil {
			return nil, errors.New("lint_function asks of an atom carrying primed")
		}
		if why := compile.LintFunction(r.Atom); why != "" {
			return json.Marshal(map[string]any{"ok": false, "why": why})
		}
		return []byte(`{"ok":true}`), nil
	case "boundaries":
		return json.Marshal(map[string]any{"tree": boundaries(r.Atom, string(r.Role))})
	case "checks":
		return g.checksOf(r.Data)
	case "emit":
		return g.emitted(r.Diagram, r.Checks)
	case "guard", "post":
		return g.ask(line, len(r.Values), func() bool {
			return slices.ContainsFunc(g.atoms, func(a compile.Atom) bool { return inprocess.Key(a.Wire) == inprocess.Key(r.Atom) })
		}, func() { g.atoms = append(g.atoms, compile.Atom{Wire: r.Atom}) })
	case "inputs":
		inputs := 0
		if len(r.Values) > 0 {
			var first []json.RawMessage
			if err := json.Unmarshal(r.Values[0], &first); err != nil {
				return nil, err
			}
			inputs = len(first)
		}
		return g.ask(line, len(r.Values), func() bool {
			return slices.ContainsFunc(g.inputs, func(in compile.Input) bool { return in.Function == r.Function })
		}, func() { g.inputs = append(g.inputs, compile.Input{Function: r.Function, Inputs: inputs}) })
	}
	if slices.Contains(aboutChecks, r.Op) {
		if g.checks == nil {
			return nil, fmt.Errorf("%s asks about the checks; send checks first, carrying the checks data", r.Op)
		}
		return g.ask(line, -1, func() bool { return true }, nil)
	}
	return nil, fmt.Errorf("protocol %d has no request %q the Go glue answers", Protocol, r.Op)
}

// ask is the evaluator's answer to line, of n lists of values, n -1 when
// unknown; when compiled says the evaluator was not compiled of what line
// asks of, add adds it and the evaluator is started again. Of no values
// no evaluator is asked.
func (g *Glue) ask(line []byte, n int, compiled func() bool, add func()) ([]byte, error) {
	if n == 0 {
		return []byte(`{"results":[]}`), nil
	}
	atoms, inputs := len(g.atoms), len(g.inputs)
	if !compiled() {
		add()
		g.stop()
	}
	if g.evaluator == nil {
		e, err := g.start(compile.EvaluatorInputs{Atoms: slices.Clone(g.atoms), InputFunctions: slices.Clone(g.inputs), Defs: g.defs, Checks: g.checksData()})
		if err != nil {
			// What does not compile is not kept, so the rest still is.
			g.atoms, g.inputs = g.atoms[:atoms], g.inputs[:inputs]
			return nil, err
		}
		g.evaluator = e
	}
	answer, err := g.evaluator.Ask(line)
	if err != nil {
		// An evaluator that cannot answer is started again on the next request.
		g.stop()
		return nil, err
	}
	return answer, nil
}

// checksData is the checks data the checks request carried, NoChecks
// before.
func (g *Glue) checksData() []byte {
	if g.checks == nil {
		return compile.NoChecks
	}
	return g.checks
}

// stop stops the evaluator running, if any, to be started again; how it
// ended it has said on the glue's standard error.
func (g *Glue) stop() { _ = g.Close() }

// checksOf is the answer to checks carrying the checks data raw: the
// summary (checks.Module.Summary) of the module the DEFS give it. The
// evaluator is started again of the data.
func (g *Glue) checksOf(raw json.RawMessage) ([]byte, error) {
	if raw == nil {
		return nil, errors.New("checks carries no checks data; the Go glue reads no checks module")
	}
	d, err := checks.ReadData(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	fs := checks.Functions{}
	if len(g.defs) > 0 {
		if fs, err = compile.DefsFunctions(g.defs); err != nil {
			return nil, err
		}
	}
	m, err := d.Module(fs)
	if err != nil {
		return nil, err
	}
	g.checks = slices.Clone(raw)
	g.stop()
	return json.Marshal(m.Summary())
}

// refuseEmit is the answer to emit of a glue that does not provide it.
func refuseEmit(json.RawMessage, json.RawMessage) ([]byte, error) {
	return nil, errors.New("the glue was started with no emitter; it does not provide emit")
}

// emitted is the answer to emit of the diagram and the checks data by
// emit of defs: the files of the model, each as text.
func emitted(emit Emit, defs []string, diagram, checks json.RawMessage) ([]byte, error) {
	if diagram == nil {
		return nil, errors.New("emit carries no diagram")
	}
	if checks == nil {
		return nil, errors.New("emit carries no checks data")
	}
	files, err := emit(compile.EmitInputs{Diagram: slices.Clone(diagram), Defs: defs, Checks: slices.Clone([]byte(checks))})
	if err != nil {
		return nil, err
	}
	texts := make(map[string]string, len(files))
	for p, bs := range files {
		texts[p] = string(bs)
	}
	return json.Marshal(map[string]any{"files": texts})
}

// liftAnswer is the answer to lift of the form lifted of an atom in the
// role with the primed: with its conjuncts, each spelled by the Go glue's
// render (pyprotocol.LiftAnswer).
func liftAnswer(lifted forms.Form, role core.Role, primed []bool) ([]byte, error) {
	form, err := pyvalue.FromGo(lifted)
	if err != nil {
		return nil, err
	}
	answer, err := pyprotocol.LiftAnswer(form, func(f any) (any, error) {
		var conjunct forms.Form
		if err := pyvalue.ToGo(f, &conjunct); err != nil {
			return nil, err
		}
		atom, err := gomarkers.Glue{}.Render(conjunct, role, primed)
		if err != nil {
			return nil, err
		}
		return pyvalue.FromGo(atom)
	})
	if err != nil {
		return nil, err
	}
	var out map[string]json.RawMessage
	if err := pyvalue.ToGo(answer, &out); err != nil {
		return nil, err
	}
	return json.Marshal(out)
}
