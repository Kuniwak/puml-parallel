// Package golang is csdfglue-go (docs/GLUE_COMMANDS.md): the Go glue
// speaking the evaluator protocol (csdfbmc/protocol.py). It renders and
// lifts the constructs as the markers of csdf/glue/golang/markers in its own
// process, answers lint by parsing the atom (compile.Lint), and answers
// the requests of evaluation by an Evaluator, the atoms and the input
// functions it was asked of compiled with its DEFS and the checks data
// (compile.Builder.BuildEvaluator), started again of every atom asked
// before whenever it is asked of a new one.
package golang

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
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/boundaries"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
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
			return fmt.Errorf("golang.Serve: %w", err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("golang.Serve: %w", err)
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
	Op       protocol.Op       `json:"op"`
	Protocol int               `json:"protocol"`
	Atom     clause.AtomWire   `json:"atom"`
	Post     clause.AtomWire   `json:"post"`
	Role     core.Role         `json:"role"`
	Primed   []bool            `json:"primed"`
	Form     forms.Form        `json:"form"`
	Markers  string            `json:"markers"`
	Function string            `json:"function"`
	Values   []json.RawMessage `json:"values"`
	Data     json.RawMessage   `json:"data"`
	Diagram  json.RawMessage   `json:"diagram"`
	Checks   json.RawMessage   `json:"checks"`
	// The fields of symmetric and module_symmetric, read by symmetryOf:
	// params (symmetric) or names (module_symmetric), maps and groups each
	// required, the rest optional. Maps, valued, records and scalars name
	// arguments by index (symmetric) or names by name (module_symmetric).
	Params       json.RawMessage `json:"params"`
	Names        json.RawMessage `json:"names"`
	Groups       json.RawMessage `json:"groups"`
	Maps         json.RawMessage `json:"maps"`
	Fields       []string        `json:"fields"`
	ScalarFields []string        `json:"scalar_fields"`
	Valued       json.RawMessage `json:"valued"`
	Records      json.RawMessage `json:"records"`
	Scalars      json.RawMessage `json:"scalars"`
}

// supports are the optional requests the glue answers.
var supports = []protocol.Op{protocol.OpLift, protocol.OpLint, protocol.OpLintFunction, protocol.OpBoundaries, protocol.OpInputs, protocol.OpTransform, protocol.OpChecks, protocol.OpDecide, protocol.OpApply, protocol.OpGhosts, protocol.OpInvariants, protocol.OpSymmetric, protocol.OpModuleSymmetric}

// aboutChecks are the requests about the checks, answered after checks.
var aboutChecks = []protocol.Op{protocol.OpDecide, protocol.OpApply, protocol.OpGhosts, protocol.OpInvariants}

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
	case protocol.OpHello:
		if r.Protocol != Protocol {
			return nil, fmt.Errorf("the glue speaks protocol %d, not %d", Protocol, r.Protocol)
		}
		return json.Marshal(map[string]any{"language": markers.Language, "protocol": Protocol, "provides": g.provides,
			"markers": markers.Markers, "reads": markers.Reads, "supports": supports})
	case protocol.OpRender:
		atom, err := markers.Glue{}.Render(r.Form, r.Role, r.Primed)
		if err != nil {
			return nil, err
		}
		return json.Marshal(map[string]any{"atom": atom})
	case protocol.OpLift:
		lifted, ok, err := markers.Glue{}.Lift(r.Atom, r.Role, r.Markers)
		if err != nil {
			return nil, err
		}
		if !ok {
			return []byte(`{"lifted":null}`), nil
		}
		return json.Marshal(map[string]any{"lifted": lifted.Form, "conjuncts": lifted.Conjuncts})
	case protocol.OpLint:
		if r.Role != core.RoleGuard && r.Role != core.RolePost {
			return nil, fmt.Errorf("lint asks of an atom in the role 'guard' or 'post', not '%s'", r.Role)
		}
		return lintAnswer(compile.Lint(r.Atom, r.Role == core.RoleGuard))
	case protocol.OpLintFunction:
		if r.Role != core.RolePost {
			return nil, fmt.Errorf("lint_function asks of an atom in the role 'post', not '%s'", r.Role)
		}
		if r.Atom.Primed == nil {
			return nil, errors.New("lint_function asks of an atom carrying primed")
		}
		return lintAnswer(compile.LintFunction(r.Atom))
	case protocol.OpBoundaries:
		return json.Marshal(map[string]any{"tree": boundaries.Of(r.Atom, string(r.Role))})
	case protocol.OpChecks:
		return g.checksOf(r.Data)
	case protocol.OpEmit:
		return g.emitted(r.Diagram, r.Checks)
	case protocol.OpSymmetric:
		return g.atomSymmetric(r)
	case protocol.OpModuleSymmetric:
		return g.moduleSymmetric(r)
	case protocol.OpGuard, protocol.OpPost, protocol.OpTransform:
		atom := compile.Atom{Wire: r.Atom}
		if r.Op == protocol.OpTransform {
			atom = compile.Atom{Wire: r.Post, Transform: true}
		}
		return g.ask(line, len(r.Values), func() bool {
			return slices.ContainsFunc(g.atoms, func(a compile.Atom) bool { return a.Key() == atom.Key() })
		}, func() { g.atoms = append(g.atoms, atom) })
	case protocol.OpInputs:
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
// summary (checks.Module.Summary) of the module the DEFS give it, its
// types and initial values among it, which only the DEFS compiled give:
// the evaluator is started again of the data and asked it. A FUNCTION
// the DEFS do not define as named is refused before anything compiles.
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
	if _, err := d.Module(fs); err != nil {
		return nil, err
	}
	g.checks = slices.Clone(raw)
	g.stop()
	request, err := json.Marshal(map[string]protocol.Op{"op": protocol.OpChecks})
	if err != nil {
		return nil, err
	}
	return g.ask(request, -1, func() bool { return true }, nil)
}

// atomSymmetric is the answer to symmetric r: how its atom tells apart
// two IDs of a group, read as Go with the definitions
// (inprocess.Parsed.AtomTellsApart), as the in-process walk reads it. No
// evaluator is started.
func (g *Glue) atomSymmetric(r request) ([]byte, error) {
	s, err := symmetryOf[int](r, "params", r.Params)
	if err != nil {
		return nil, err
	}
	p, err := g.parsed(compile.NoChecks)
	if err != nil {
		return nil, err
	}
	return symmetricAnswer(p.AtomTellsApart(r.Atom, s.args, s.maps, s.holding, s.groups))
}

// moduleSymmetric is the answer to module_symmetric r: how the checks
// module tells apart two IDs of a group, read as Go of the module written
// of the checks data and of the definitions whose functions it names
// (inprocess.Parsed.TellsApart), as the in-process walk reads it. Checks
// data naming no function tells no IDs apart, as it has no code
// (docs/GLUE_COMMANDS.md, Checks data and checks code).
func (g *Glue) moduleSymmetric(r request) ([]byte, error) {
	if g.checks == nil {
		return nil, fmt.Errorf("%s asks about the checks; send checks first, carrying the checks data", r.Op)
	}
	s, err := symmetryOf[string](r, "names", r.Names)
	if err != nil {
		return nil, err
	}
	d, err := checks.ReadData(bytes.NewReader(g.checks))
	if err != nil {
		return nil, err
	}
	if len(d.Functions()) == 0 {
		return symmetricAnswer("", nil)
	}
	p, err := g.parsed(g.checks)
	if err != nil {
		return nil, err
	}
	return symmetricAnswer(p.TellsApart(s.args, s.maps, s.holding, s.groups))
}

// parsed is the definitions and the checks module of the checks data
// data, read for symmetry reduction.
func (g *Glue) parsed(data []byte) (inprocess.Parsed, error) {
	m, err := checkerBuilder().SymmetryModule(g.defs, data)
	if err != nil {
		return inprocess.Parsed{}, err
	}
	return m.Parse()
}

// symmetry is what a symmetric or module_symmetric request asks of: the
// arguments (params or names) ranging over the IDs, the maps keyed by
// them, what else may hold one, and the groups of IDs.
type symmetry[A comparable] struct {
	args, maps []A
	holding    protocol.Holding[A]
	groups     [][]string
}

// symmetryOf is what r asks of, its arguments the field named args, raw,
// named by A: int for symmetric, string for module_symmetric. The
// arguments, maps and groups are required, as the Python glue requires
// them (csdfbmc.protocol.field); only the holding fields may be left out,
// one left out nil, which the judge takes at its safe side.
func symmetryOf[A comparable](r request, args string, raw json.RawMessage) (symmetry[A], error) {
	out := symmetry[A]{holding: protocol.Holding[A]{Fields: r.Fields, ScalarFields: r.ScalarFields}}
	for _, f := range []struct {
		name string
		raw  json.RawMessage
		to   any
	}{{args, raw, &out.args}, {"maps", r.Maps, &out.maps}, {"groups", r.Groups, &out.groups}} {
		if f.raw == nil {
			return symmetry[A]{}, fmt.Errorf("a request '%s' carries '%s'", r.Op, f.name)
		}
		if err := json.Unmarshal(f.raw, f.to); err != nil {
			return symmetry[A]{}, err
		}
	}
	for _, f := range []struct {
		raw json.RawMessage
		to  *[]A
	}{{r.Valued, &out.holding.Valued}, {r.Records, &out.holding.Records}, {r.Scalars, &out.holding.Scalars}} {
		if f.raw == nil {
			continue
		}
		if err := json.Unmarshal(f.raw, f.to); err != nil {
			return symmetry[A]{}, err
		}
	}
	return out, nil
}

// symmetricAnswer is the answer to symmetric or module_symmetric whose
// judge said why, "" when the IDs are interchangeable, or failed by err.
func symmetricAnswer(why string, err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}
	return verdictAnswer("symmetric", why)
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

// lintAnswer is the answer of lint or lint_function whose reason why the
// atom is refused is why, empty when it is not.
func lintAnswer(why string) ([]byte, error) { return verdictAnswer("ok", why) }

// verdictAnswer is pyprotocol.VerdictAnswer over field of why, empty for
// yes, as compact JSON.
func verdictAnswer(field, why string) ([]byte, error) {
	var reason *string
	if why != "" {
		reason = &why
	}
	var out bytes.Buffer
	if err := json.Compact(&out, []byte(pyvalue.Dumps(pyprotocol.VerdictAnswer(field, reason)))); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
