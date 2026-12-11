package goglue

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/compile"
	"github.com/google/go-cmp/cmp"
)

// spyEvaluator answers each request with answer and keeps the requests.
type spyEvaluator struct {
	answer   string
	fail     bool
	requests []string
	closed   bool
}

func (s *spyEvaluator) Ask(request []byte) ([]byte, error) {
	s.requests = append(s.requests, string(request))
	if s.fail {
		return nil, errors.New("the evaluator ended")
	}
	return []byte(s.answer), nil
}

func (s *spyEvaluator) Close() error {
	s.closed = true
	return nil
}

// spyStart starts a spyEvaluator per call, keeping the inputs and the
// evaluators; it refuses to start of an atom whose key broken has.
type spyStart struct {
	broken     map[string]bool
	inputs     []compile.EvaluatorInputs
	evaluators []*spyEvaluator
}

func (s *spyStart) start(in compile.EvaluatorInputs) (Evaluator, error) {
	s.inputs = append(s.inputs, in)
	for _, k := range keys(in) {
		if s.broken[k] {
			return nil, fmt.Errorf("%s does not compile", k)
		}
	}
	e := &spyEvaluator{answer: `{"results":[true]}`}
	s.evaluators = append(s.evaluators, e)
	return e, nil
}

// keys are the keys of the atoms of in.
func keys(in compile.EvaluatorInputs) []string {
	var out []string
	for _, a := range in.Atoms {
		out = append(out, inprocess.Key(a.Wire))
	}
	return out
}

// served is what g answers to the lines of requests.
func served(t *testing.T, g *Glue, requests ...string) []string {
	t.Helper()
	var out bytes.Buffer
	if err := g.Serve(strings.NewReader(strings.Join(requests, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
}

const (
	lessThan3 = `{"text": ["Lt(", ", Int(3))"], "holes": [0], "primed": [false]}`
	positive  = `{"text": ["Gt(", ", Int(0))"], "holes": [0], "primed": [false]}`
)

func TestHelloSaysTheLanguageAndWhatTheGlueAnswers(t *testing.T) {
	emit := func(compile.EmitInputs) (map[string][]byte, error) { return nil, nil }
	tests := map[string]struct {
		glue     *Glue
		provides string
	}{
		"with an emitter": {glue: NewEmitting(nil, (&spyStart{}).start, emit), provides: `["evaluation","rendering","emit"]`},
		"with no emitter": {glue: New(nil, (&spyStart{}).start), provides: `["evaluation","rendering"]`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := served(t, tc.glue, `{"op": "hello", "protocol": 3}`)

			// Assert
			want := `{"language":"go","markers":"2","protocol":3,"provides":` + tc.provides + `,"reads":["1","2"],"supports":["lift","lint","lint_function","boundaries","inputs","transform","checks","decide","apply","ghosts","invariants","symmetric","module_symmetric"]}`
			if d := cmp.Diff([]string{want}, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestRenderAndLiftSpellTheConstructsAsTheMarkersOfTheGoGlue(t *testing.T) {
	// Execute
	got := served(t, New(nil, (&spyStart{}).start),
		`{"op": "render", "form": {"eq": [{"arg": 0}, {"value": 1}]}, "role": "post", "primed": [true]}`,
		`{"op": "lift", "atom": {"text": ["csdfbuiltin.Eq(", ", csdfbuiltin.Int(1))"], "holes": [0], "primed": [true]}, "role": "post"}`,
		`{"op": "lift", "atom": `+lessThan3+`, "role": "guard"}`)

	// Assert
	want := []string{
		`{"atom":{"text":["csdfbuiltin.Eq(",", csdfbuiltin.Int(1))"],"holes":[0],"primed":[true]}}`,
		`{"conjuncts":[{"text":["csdfbuiltin.Eq(",", csdfbuiltin.Int(1))"],"holes":[0],"primed":[true]}],"lifted":{"eq":[{"arg":0},{"value":1}]}}`,
		`{"lifted":null}`,
	}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestLiftReadsTheBinderOfAnExistsAtABoundHole(t *testing.T) {
	// Execute
	got := served(t, New(nil, (&spyStart{}).start),
		`{"op": "lift", "atom": {"text": ["csdfbuiltin.Exists(\"Nat\", ", ", csdfbuiltin.Eq(", ", ", "))"], "holes": [1, 0, 1], "primed": [true, false], "bound": [false, true]}, "role": "post"}`)

	// Assert
	want := []string{`{"conjuncts":[{"text":["csdfbuiltin.Exists(\"Nat\", ",", csdfbuiltin.Eq(",", ","))"],"holes":[1,0,1],"primed":[true,false]}],"lifted":{"exists":{"body":{"eq":[{"arg":0},{"arg":1}]},"bound":1,"type":"Nat"}}}`}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestAnAtomIsCompiledWhenFirstAskedOfWithEveryAtomAskedBefore(t *testing.T) {
	// Setup
	s := &spyStart{}
	g := New([]string{"defs.go"}, s.start)

	// Execute
	got := served(t, g,
		`{"op": "guard", "atom": `+lessThan3+`, "values": [[1]]}`,
		`{"op": "guard", "atom": `+lessThan3+`, "values": [[4]]}`,
		`{"op": "guard", "atom": `+positive+`, "values": [[1]]}`)

	// Assert
	if d := cmp.Diff([]string{`{"results":[true]}`, `{"results":[true]}`, `{"results":[true]}`}, got); d != "" {
		t.Errorf("answers (-want +got):\n%s", d)
	}
	var started [][]string
	for _, in := range s.inputs {
		started = append(started, keys(in))
	}
	if d := cmp.Diff([][]string{{"Lt($_0, Int(3))"}, {"Lt($_0, Int(3))", "Gt($_0, Int(0))"}}, started); d != "" {
		t.Errorf("the evaluators started of (-want +got):\n%s", d)
	}
	if !s.evaluators[0].closed || len(s.evaluators[0].requests) != 2 || len(s.evaluators[1].requests) != 1 {
		t.Errorf("the first evaluator answers twice and is closed, the second answers once: %+v %+v", s.evaluators[0], s.evaluators[1])
	}
	if d := cmp.Diff([]string{"defs.go"}, s.inputs[0].Defs); d != "" {
		t.Errorf("the definitions (-want +got):\n%s", d)
	}
}

func TestANextStateFunctionIsCompiledApartFromAGuardOfItsText(t *testing.T) {
	// Setup
	s := &spyStart{}
	g := New(nil, s.start)

	// Execute
	served(t, g,
		`{"op": "guard", "atom": `+lessThan3+`, "values": [[1]]}`,
		`{"op": "transform", "post": `+lessThan3+`, "values": [[1]]}`,
		`{"op": "transform", "post": `+lessThan3+`, "values": [[2]]}`)

	// Assert
	if len(s.inputs) != 2 {
		t.Fatalf("started %d evaluators, want 2: one of the guard, one of both", len(s.inputs))
	}
	want := []compile.Atom{{Wire: s.inputs[0].Atoms[0].Wire}, {Wire: s.inputs[0].Atoms[0].Wire, Transform: true}}
	if d := cmp.Diff(want, s.inputs[1].Atoms); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestAnInputFunctionIsCompiledOfAsManyInputsAsItIsGivenValues(t *testing.T) {
	// Setup
	s := &spyStart{}

	// Execute
	served(t, New(nil, s.start), `{"op": "inputs", "function": "Jobs", "values": [[1, 2]]}`)

	// Assert
	if d := cmp.Diff([]compile.Input{{Function: "Jobs", Inputs: 2}}, s.inputs[0].InputFunctions); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestNoValuesAreAnsweredWithNoResultsAndNoBuild(t *testing.T) {
	// Setup
	s := &spyStart{}

	// Execute
	got := served(t, New(nil, s.start), `{"op": "inputs", "function": "Jobs", "values": []}`)

	// Assert
	if got[0] != `{"results":[]}` || len(s.inputs) != 0 {
		t.Errorf("answered %v, started %d evaluators; want no results and none", got, len(s.inputs))
	}
}

const defs = `package defs

import "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"

func Zero() *value.Value { return value.Int(0) }

func Added(total, n *value.Value) *value.Value { return n }

func Small(total *value.Value) bool { return true }
`

func TestChecksIsAnsweredByTheEvaluatorStartedOfTheData(t *testing.T) {
	// Setup
	path := filepath.Join(t.TempDir(), "defs.go")
	if err := os.WriteFile(path, []byte(defs), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &spyStart{}
	data := `{"csdf-checks": 2, "types": {}, "ghosts": [{"name": "total", "initial": "Zero", "updates": {"add": "Added"}}],` +
		` "invariants": [{"name": "small", "holds": "Small"}], "environment": {"$_0 fits": {"decide": "Small"}, "$_0 rains": true}}`

	// Execute
	got := served(t, New([]string{path}, s.start), `{"op": "checks", "data": `+data+`}`)

	// Assert
	if want := []string{`{"results":[true]}`}; !slices.Equal(got, want) {
		t.Errorf("answered %v, want the evaluator's answer %v", got, want)
	}
	if len(s.inputs) != 1 || string(s.inputs[0].Checks) != data {
		t.Fatalf("the evaluator is started of the checks data: %+v", s.inputs)
	}
	if want := []string{`{"op":"checks"}`}; !slices.Equal(s.evaluators[0].requests, want) {
		t.Errorf("the evaluator is asked %v, want %v", s.evaluators[0].requests, want)
	}
}

func TestTheGlueRefusesARequestItCannotAnswer(t *testing.T) {
	tests := map[string]struct{ request, want string }{
		"checks naming a function the definitions do not define": {
			`{"op": "checks", "data": {"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "Missing"}]}}`,
			"Missing",
		},
		"a request about the checks before checks": {
			`{"op": "ghosts", "event": "e", "envs": []}`,
			"send checks first",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := served(t, New(nil, (&spyStart{}).start), tc.request)

			// Assert
			if len(got) != 1 || !strings.Contains(got[0], `"error"`) || !strings.Contains(got[0], tc.want) {
				t.Errorf("got %q, want an error saying %q", got, tc.want)
			}
		})
	}
}

func TestAnAtomThatDoesNotCompileIsNotKeptForTheAtomsAskedAfter(t *testing.T) {
	// Setup
	s := &spyStart{broken: map[string]bool{"Broken($_0)": true}}
	broken := `{"text": ["Broken(", ")"], "holes": [0], "primed": [false]}`

	// Execute
	got := served(t, New(nil, s.start),
		`{"op": "guard", "atom": `+broken+`, "values": [[1]]}`,
		`{"op": "guard", "atom": `+lessThan3+`, "values": [[1]]}`)

	// Assert
	if !strings.Contains(got[0], "Broken($_0) does not compile") || got[1] != `{"results":[true]}` {
		t.Errorf("answered %v", got)
	}
}

func TestAnEvaluatorThatCannotAnswerIsStartedAgainOnTheNextRequest(t *testing.T) {
	// Setup
	s := &spyStart{}
	g := New(nil, s.start)
	g.Answer([]byte(`{"op": "guard", "atom": ` + lessThan3 + `, "values": [[1]]}`))
	s.evaluators[0].fail = true

	// Execute
	got := served(t, g,
		`{"op": "guard", "atom": `+lessThan3+`, "values": [[1]]}`,
		`{"op": "guard", "atom": `+lessThan3+`, "values": [[1]]}`)

	// Assert
	if !strings.Contains(got[0], "the evaluator ended") || got[1] != `{"results":[true]}` || len(s.evaluators) != 2 {
		t.Errorf("answered %v, started %d evaluators", got, len(s.evaluators))
	}
}

func TestLintAndLintFunctionSayWhyAnAtomIsNotOneOfTheGoGlue(t *testing.T) {
	tests := map[string]struct {
		request string
		want    string
	}{
		"lint: a guard": {
			`{"op": "lint", "role": "guard", "atom": ` + lessThan3 + `}`,
			`{"ok":true}`,
		},
		"lint: a post": {
			`{"op": "lint", "role": "post", "atom": {"text": ["Eq(", ", Int(1))"], "holes": [0], "primed": [true]}}`,
			`{"ok":true}`,
		},
		"lint: no Go expression": {
			`{"op": "lint", "role": "guard", "atom": {"text": ["Lt(", ","], "holes": [0], "primed": [false]}}`,
			`{"ok":false,"why":"is no Go expression: 1:7: expected ')', found 'EOF'"}`,
		},
		"lint: a post of another shape": {
			`{"op": "lint", "role": "post", "atom": {"text": ["Gt(", ", Int(1))"], "holes": [0], "primed": [true]}}`,
			`{"ok":false,"why":"is no post atom of the Go glue: Eq($x', e), In($x', e), Eq(Tup($x', $y'), e) or In(Tup($x', $y'), e), the left naming every value after the step once and e none"}`,
		},
		"lint: a name of a hole": {
			`{"op": "lint", "role": "guard", "atom": {"text": ["Lt(", ", _1)"], "holes": [0], "primed": [false]}}`,
			`{"ok":false,"why":"uses a name _N, which stands for a hole"}`,
		},
		"lint: a guard with a primed hole": {
			`{"op": "lint", "role": "guard", "atom": {"text": ["Eq(", ", Int(1))"], "holes": [0], "primed": [true]}}`,
			`{"ok":false,"why":"is a guard reading a value after the step, which only a post reads"}`,
		},
		"lint: a role it does not know": {
			`{"op": "lint", "role": "Post", "atom": ` + lessThan3 + `}`,
			`{"error":"lint asks of an atom in the role 'guard' or 'post', not 'Post'"}`,
		},
		"lint_function: a call (representative value)": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ")"], "holes": [0], "primed": [false]}}`,
			`{"ok":true}`,
		},
		"lint_function: no Go expression": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ","], "holes": [0], "primed": [false]}}`,
			`{"ok":false,"why":"is no Go expression: 1:8: expected ')', found 'EOF'"}`,
		},
		"lint_function: a name of a hole": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ", _1)"], "holes": [0], "primed": [false]}}`,
			`{"ok":false,"why":"uses a name _N, which stands for a hole"}`,
		},
		"lint_function: a primed hole": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ")"], "holes": [0], "primed": [true]}}`,
			`{"ok":false,"why":"is a next-state function reading a value after the step, which it returns instead"}`,
		},
		"lint_function: no Go expression, with a primed hole": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ","], "holes": [0], "primed": [true]}}`,
			`{"ok":false,"why":"is a next-state function reading a value after the step, which it returns instead"}`,
		},
		"lint_function: an atom without primed": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ")"], "holes": [0]}}`,
			`{"error":"lint_function asks of an atom carrying primed"}`,
		},
		"lint_function: a role other than post": {
			`{"op": "lint_function", "role": "guard", "atom": ` + lessThan3 + `}`,
			`{"error":"lint_function asks of an atom in the role 'post', not 'guard'"}`,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := served(t, New(nil, (&spyStart{}).start), tc.request)

			// Assert
			if d := cmp.Diff([]string{tc.want}, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

// liftAnswered is the answer of the glue, decoded, to a lift of the atom in
// the role post.
type liftAnswered struct {
	Lifted    any
	Conjuncts []json.RawMessage
}

// decoded is each answer of answers, decoded into a T.
func decoded[T any](t *testing.T, answers []string) []T {
	t.Helper()
	out := make([]T, len(answers))
	for i, a := range answers {
		dec := json.NewDecoder(strings.NewReader(a))
		dec.UseNumber()
		if err := dec.Decode(&out[i]); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// liftRequest is the request to lift the atom in the role post.
func liftRequest(atom json.RawMessage) string {
	return `{"op": "lift", "atom": ` + string(atom) + `, "role": "post"}`
}

func TestALiftAnswersItsConjunctsEachLiftingBackToTheConjunctInItsPlace(t *testing.T) {
	// Setup
	g := New(nil, (&spyStart{}).start)
	conjunction := `{"and":[{"eq":[{"arg":0},{"value":1}]},{"ne":[{"arg":1},{"value":3}]}]}`
	rendered := decoded[struct{ Atom json.RawMessage }](t, served(t, g,
		`{"op": "render", "form": `+conjunction+`, "role": "post", "primed": [true, false]}`))
	lifted := decoded[liftAnswered](t, served(t, g, liftRequest(rendered[0].Atom)))
	var requests []string
	for _, c := range lifted[0].Conjuncts {
		requests = append(requests, liftRequest(c))
	}

	// Execute
	got := decoded[liftAnswered](t, served(t, g, requests...))

	// Assert
	want := decoded[struct{ And []any }](t, []string{conjunction})[0].And
	var gotLifted []any
	for _, a := range got {
		gotLifted = append(gotLifted, a.Lifted)
	}
	if d := cmp.Diff(want, gotLifted); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestSymmetricSaysHowAnAtomTellsApartTwoIDsOfAGroup(t *testing.T) {
	tests := map[string]struct{ atom, params, want string }{
		"reading the ID only as an ID": {
			atom:   `{"text": ["Eq(", ", ", ")"], "holes": [0, 1], "primed": [false, false]}`,
			params: `[0, 1]`,
			want:   `{"symmetric":true}`,
		},
		"naming an ID": {
			atom:   `{"text": ["Eq(", ", Str(\"a\"))"], "holes": [0], "primed": [false]}`,
			params: `[0]`,
			want:   `{"symmetric":false,"why":"the constant 'a' names one symmetric ID, so the IDs are not interchangeable"}`,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := &spyStart{}

			// Execute
			got := served(t, New(nil, s.start), `{"op": "symmetric", "atom": `+tc.atom+`, "params": `+tc.params+`, "maps": [], "groups": [["a", "b"]]}`)

			// Assert
			if d := cmp.Diff([]string{tc.want}, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
			if len(s.inputs) != 0 {
				t.Errorf("symmetric started an evaluator: %+v", s.inputs)
			}
		})
	}
}

// namingA is the definitions of a function the checks data may name that
// reads an ID by its spelling.
const namingA = `package defs

import "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"

func Holder(holder *value.Value) bool { return holder.String() == "a" }
`

func TestModuleSymmetricSaysHowTheFunctionsTheChecksDataNamesTellApartTwoIDs(t *testing.T) {
	tests := map[string]struct{ data, want string }{
		"naming no function": {
			data: `{"csdf-checks": 2, "types": {}}`,
			want: `{"symmetric":true}`,
		},
		"naming a function telling the IDs apart": {
			data: `{"csdf-checks": 2, "types": {}, "invariants": [{"name": "held", "holds": "Holder"}]}`,
			want: `{"symmetric":false,"why":"the checks data:19: Holder tells the IDs apart: holder is read by what tells an ID by its spelling, code or hash, in holder.String(); holder is given what may hold an ID, so the IDs are not interchangeable"}`,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			path := filepath.Join(t.TempDir(), "defs.go")
			if err := os.WriteFile(path, []byte(namingA), 0o600); err != nil {
				t.Fatal(err)
			}

			// Execute
			got := served(t, New([]string{path}, (&spyStart{}).start), `{"op": "checks", "data": `+tc.data+`}`,
				`{"op": "module_symmetric", "names": ["holder"], "maps": [], "groups": [["a", "b"]]}`)

			// Assert
			if d := cmp.Diff(tc.want, got[1]); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestModuleSymmetricAsksForTheChecksDataFirst(t *testing.T) {
	// Execute
	got := served(t, New(nil, (&spyStart{}).start), `{"op": "module_symmetric", "names": [], "maps": [], "groups": [["a", "b"]]}`)

	// Assert
	want := []string{`{"error":"module_symmetric asks about the checks; send checks first, carrying the checks data"}`}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestSymmetricRequestsMissingARequiredFieldAreRefused(t *testing.T) {
	const checks = `{"op": "checks", "data": {"csdf-checks": 2, "types": {}}}`
	tests := map[string]struct{ request, want string }{
		"symmetric of no params": {`{"op": "symmetric", "atom": ` + lessThan3 + `, "maps": [], "groups": [["a", "b"]]}`,
			`{"error":"a request 'symmetric' carries 'params'"}`},
		"symmetric of no maps": {`{"op": "symmetric", "atom": ` + lessThan3 + `, "params": [0], "groups": [["a", "b"]]}`,
			`{"error":"a request 'symmetric' carries 'maps'"}`},
		"symmetric of no groups": {`{"op": "symmetric", "atom": ` + lessThan3 + `, "params": [0], "maps": []}`,
			`{"error":"a request 'symmetric' carries 'groups'"}`},
		"module_symmetric of no names": {`{"op": "module_symmetric", "maps": [], "groups": [["a", "b"]]}`,
			`{"error":"a request 'module_symmetric' carries 'names'"}`},
		"module_symmetric of no maps": {`{"op": "module_symmetric", "names": [], "groups": [["a", "b"]]}`,
			`{"error":"a request 'module_symmetric' carries 'maps'"}`},
		"module_symmetric of no groups": {`{"op": "module_symmetric", "names": [], "maps": []}`,
			`{"error":"a request 'module_symmetric' carries 'groups'"}`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := served(t, New(nil, (&spyStart{}).start), checks, tc.request)

			// Assert
			if d := cmp.Diff(tc.want, got[1]); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
