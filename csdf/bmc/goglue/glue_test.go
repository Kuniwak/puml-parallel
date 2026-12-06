package goglue

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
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
// evaluators.
type spyStart struct {
	inputs     []compile.EvaluatorInputs
	evaluators []*spyEvaluator
}

func (s *spyStart) start(in compile.EvaluatorInputs) (Evaluator, error) {
	s.inputs = append(s.inputs, in)
	if slices.Contains(keys(in), "Broken($_0)") {
		return nil, errors.New("Broken does not compile")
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
		emit     Emit
		provides string
	}{
		"with an emitter": {emit: emit, provides: `["evaluation","rendering","emit"]`},
		"with no emitter": {emit: nil, provides: `["evaluation","rendering"]`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := served(t, New(nil, (&spyStart{}).start, tc.emit), `{"op": "hello", "protocol": 3}`)

			// Assert
			want := `{"language":"go","markers":"2","protocol":3,"provides":` + tc.provides + `,"reads":["1","2"],"supports":["lift","lint","lint_function","boundaries","inputs","checks","decide","apply","ghosts","invariants"]}`
			if d := cmp.Diff([]string{want}, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestRenderAndLiftSpellTheConstructsAsTheMarkersOfTheGoGlue(t *testing.T) {
	// Execute
	got := served(t, New(nil, (&spyStart{}).start, nil),
		`{"op": "render", "form": {"eq": [{"arg": 0}, {"value": 1}]}, "role": "post", "primed": [true]}`,
		`{"op": "lift", "atom": {"text": ["csdfbuiltin.Eq(", ", csdfbuiltin.Int(1))"], "holes": [0], "primed": [true]}, "role": "post"}`,
		`{"op": "lift", "atom": `+lessThan3+`, "role": "guard"}`)

	// Assert
	want := []string{
		`{"atom":{"text":["csdfbuiltin.Eq(",", csdfbuiltin.Int(1))"],"holes":[0],"primed":[true]}}`,
		`{"lifted":{"eq":[{"arg":0},{"value":1}]}}`,
		`{"lifted":null}`,
	}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestLiftReadsTheBinderOfAnExistsAtABoundHole(t *testing.T) {
	// Execute
	got := served(t, New(nil, (&spyStart{}).start, nil),
		`{"op": "lift", "atom": {"text": ["csdfbuiltin.Exists(\"Nat\", ", ", csdfbuiltin.Eq(", ", ", "))"], "holes": [1, 0, 1], "primed": [true, false], "bound": [false, true]}, "role": "post"}`)

	// Assert
	want := []string{`{"lifted":{"exists":{"body":{"eq":[{"arg":0},{"arg":1}]},"bound":1,"type":"Nat"}}}`}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestAnAtomIsCompiledWhenFirstAskedOfWithEveryAtomAskedBefore(t *testing.T) {
	// Setup
	s := &spyStart{}
	g := New([]string{"defs.go"}, s.start, nil)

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

func TestAnInputFunctionIsCompiledOfAsManyInputsAsItIsGivenValues(t *testing.T) {
	// Setup
	s := &spyStart{}

	// Execute
	served(t, New(nil, s.start, nil), `{"op": "inputs", "function": "Jobs", "values": [[1, 2]]}`)

	// Assert
	if d := cmp.Diff([]compile.Input{{Function: "Jobs", Inputs: 2}}, s.inputs[0].InputFunctions); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestNoValuesAreAnsweredWithNoResultsAndNoBuild(t *testing.T) {
	// Setup
	s := &spyStart{}

	// Execute
	got := served(t, New(nil, s.start, nil), `{"op": "inputs", "function": "Jobs", "values": []}`)

	// Assert
	if got[0] != `{"results":[]}` || len(s.inputs) != 0 {
		t.Errorf("answered %v, started %d evaluators; want no results and none", got, len(s.inputs))
	}
}

const defs = `package defs

import "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"

func Added(total, n *value.Value) *value.Value { return n }

func Small(total *value.Value) bool { return true }
`

func TestChecksSaysWhatTheFunctionsTheDataNamesReadAndCompilesWithTheData(t *testing.T) {
	// Setup
	path := filepath.Join(t.TempDir(), "defs.go")
	if err := os.WriteFile(path, []byte(defs), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &spyStart{}
	data := `{"csdf-checks": 1, "types": {}, "ghosts": [{"name": "total", "initial": 0, "updates": {"add": "Added"}}],` +
		` "invariants": [{"name": "small", "holds": "Small"}], "environment": {"$_0 fits": {"decide": "Small"}, "$_0 rains": true}}`

	// Execute
	got := served(t, New([]string{path}, s.start, nil), `{"op": "checks", "data": `+data+`}`, `{"op": "decide", "function": "$_0 fits", "values": [[1]]}`)

	// Assert
	want := []string{
		`{"environment":{"$_0 fits":"function"},"ghosts":[{"name":"total","updates":{"add":["n","total"]}}],"invariants":[{"name":"small","reads":["total"]}]}`,
		`{"results":[true]}`,
	}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
	if len(s.inputs) != 1 || string(s.inputs[0].Checks) != data {
		t.Errorf("the evaluator is started of the checks data: %+v", s.inputs)
	}
}

func TestChecksRefusesAFunctionTheDefinitionsDoNotDefine(t *testing.T) {
	// Execute
	got := served(t, New(nil, (&spyStart{}).start, nil), `{"op": "checks", "data": {"csdf-checks": 1, "types": {}, "invariants": [{"name": "i", "holds": "Missing"}]}}`)

	// Assert
	if !strings.Contains(got[0], `"error"`) || !strings.Contains(got[0], "Missing") {
		t.Errorf("answered %s, want an error naming Missing", got[0])
	}
}

func TestARequestAboutTheChecksBeforeChecksIsRefused(t *testing.T) {
	// Execute
	got := served(t, New(nil, (&spyStart{}).start, nil), `{"op": "ghosts", "event": "e", "envs": []}`)

	// Assert
	if !strings.Contains(got[0], "send checks first") {
		t.Errorf("answered %s", got[0])
	}
}

func TestAnAtomThatDoesNotCompileIsNotKeptForTheAtomsAskedAfter(t *testing.T) {
	// Setup
	s := &spyStart{}
	broken := `{"text": ["Broken(", ")"], "holes": [0], "primed": [false]}`

	// Execute
	got := served(t, New(nil, s.start, nil),
		`{"op": "guard", "atom": `+broken+`, "values": [[1]]}`,
		`{"op": "guard", "atom": `+lessThan3+`, "values": [[1]]}`)

	// Assert
	if !strings.Contains(got[0], "Broken does not compile") || got[1] != `{"results":[true]}` {
		t.Errorf("answered %v", got)
	}
}

func TestAnEvaluatorThatCannotAnswerIsStartedAgainOnTheNextRequest(t *testing.T) {
	// Setup
	s := &spyStart{}
	g := New(nil, s.start, nil)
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

func TestLintFunctionSaysWhyANextStateFunctionIsNotOneOfTheGoGlue(t *testing.T) {
	tests := map[string]struct {
		request string
		want    string
	}{
		"a call (representative value)": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ")"], "holes": [0], "primed": [false]}}`,
			`{"ok":true}`,
		},
		"no Go expression": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ","], "holes": [0], "primed": [false]}}`,
			`{"ok":false,"why":"is no Go expression: 1:8: expected ')', found 'EOF'"}`,
		},
		"a name of a hole": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ", _1)"], "holes": [0], "primed": [false]}}`,
			`{"ok":false,"why":"uses a name _N, which stands for a hole"}`,
		},
		"a primed hole": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ")"], "holes": [0], "primed": [true]}}`,
			`{"ok":false,"why":"is a next-state function reading a value after the step, which it returns instead"}`,
		},
		"no Go expression, with a primed hole": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ","], "holes": [0], "primed": [true]}}`,
			`{"ok":false,"why":"is a next-state function reading a value after the step, which it returns instead"}`,
		},
		"an atom without primed": {
			`{"op": "lint_function", "role": "post", "atom": {"text": ["Dec(", ")"], "holes": [0]}}`,
			`{"error":"lint_function asks of an atom carrying primed"}`,
		},
		"a role other than post": {
			`{"op": "lint_function", "role": "guard", "atom": ` + lessThan3 + `}`,
			`{"error":"lint_function asks of an atom in the role 'post', not 'guard'"}`,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := served(t, New(nil, (&spyStart{}).start, nil), tc.request)

			// Assert
			if d := cmp.Diff([]string{tc.want}, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestLintSaysWhyAnAtomIsNotOneOfTheGoGlue(t *testing.T) {
	tests := map[string]struct {
		request string
		want    string
	}{
		"a guard": {
			`{"op": "lint", "role": "guard", "atom": ` + lessThan3 + `}`,
			`{"ok":true}`,
		},
		"a post": {
			`{"op": "lint", "role": "post", "atom": {"text": ["Eq(", ", Int(1))"], "holes": [0], "primed": [true]}}`,
			`{"ok":true}`,
		},
		"no Go expression": {
			`{"op": "lint", "role": "guard", "atom": {"text": ["Lt(", ","], "holes": [0], "primed": [false]}}`,
			`{"ok":false,"why":"is no Go expression: 1:7: expected ')', found 'EOF'"}`,
		},
		"a post of another shape": {
			`{"op": "lint", "role": "post", "atom": {"text": ["Gt(", ", Int(1))"], "holes": [0], "primed": [true]}}`,
			`{"ok":false,"why":"is no post atom of the Go glue: Eq($x', e), In($x', e), Eq(Tup($x', $y'), e) or In(Tup($x', $y'), e), the left naming every value after the step once and e none"}`,
		},
		"a name of a hole": {
			`{"op": "lint", "role": "guard", "atom": {"text": ["Lt(", ", _1)"], "holes": [0], "primed": [false]}}`,
			`{"ok":false,"why":"uses a name _N, which stands for a hole"}`,
		},
		"a guard with a primed hole": {
			`{"op": "lint", "role": "guard", "atom": {"text": ["Eq(", ", Int(1))"], "holes": [0], "primed": [true]}}`,
			`{"ok":false,"why":"is a guard reading a value after the step, which only a post reads"}`,
		},
		"a role it does not know": {
			`{"op": "lint", "role": "Post", "atom": ` + lessThan3 + `}`,
			`{"error":"lint asks of an atom in the role 'guard' or 'post', not 'Post'"}`,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := served(t, New(nil, (&spyStart{}).start, nil), tc.request)

			// Assert
			if d := cmp.Diff([]string{tc.want}, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
