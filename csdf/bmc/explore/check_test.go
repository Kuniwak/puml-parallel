package explore

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func parsed(t *testing.T, source string) clause.And {
	t.Helper()
	if source == "" {
		return clause.And{}
	}
	f, err := step2test.Clause(source)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// oneEdge is the diagram of the state s holding n, of the type Small, with
// the edge from s to s receiving or sending the fields of the channel c,
// each of the type Small, under guard and post.
func oneEdge(t *testing.T, fields []core.Field, guard, post string) []byte {
	t.Helper()
	chans := make([]types.Type, len(fields))
	for i := range chans {
		chans[i] = types.Named("Small")
	}
	d := &core.Diagram{PostMode: core.PostModePredicate, States: []string{"s"}, Vars: map[string][]string{"s": {"n"}}, Types: map[string]types.Type{"n": types.Named("Small")},
		Channels: map[string][]types.Type{"c": chans}, Init: "s", InitPost: parsed(t, "@eq(n', 0)"),
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "c", Fields: fields}, Guard: parsed(t, guard), Post: parsed(t, post)}}}
	data, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRunRefusesBeforeTheWalkWhatCsdfbmcRefuses(t *testing.T) {
	small := &[]*value.Value{value.Int(0), value.Int(1)}
	checks := glue.Checks{Types: map[string]glue.Type{"Small": {Domain: glue.Domain{Values: small}}}}
	tests := map[string]struct {
		fields      []core.Field
		guard, post string
		noTypes     bool
		want        error
	}{
		"a field of a type TYPES has not":          {fields: []core.Field{{Name: "x"}}, post: "@eq(n', 0)", noTypes: true, want: &FieldError{}},
		"a field named like a state variable":      {fields: []core.Field{{Name: "n"}}, post: "@eq(n', 0)", want: &FieldError{}},
		"a field sent that the step does not bind": {fields: []core.Field{{Name: "y", Send: true}}, post: "@eq(n', 0)", want: &FieldError{}},
		"an ∃ over any":                            {guard: "@exists(v : any) (@eq(v, n))", post: "@eq(n', 0)", want: &ExistsError{}},
		"a literal its type cannot hold":           {guard: "@eq(n, 5)", post: "@eq(n', 0)", want: &LiteralError{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := loaded(t, oneEdge(t, tc.fields, tc.guard, tc.post))
			given := checks
			if tc.noTypes {
				given = glue.Checks{}
			}

			// Execute
			_, err := Run(m, given, &fakeSide{}, Options{MaxStates: report.DefaultMaxStates})

			// Assert
			if !errors.As(err, reflect.New(reflect.TypeOf(tc.want)).Interface()) {
				t.Errorf("got %v, want a %T", err, tc.want)
			}
		})
	}
}

func TestRunRefusesANextStateFunctionWhichTheWalkDoesNotEvaluate(t *testing.T) {
	// Setup: the edge's post is the next-state function next($n), its key
	// n binding n'.
	small := &[]*value.Value{value.Int(0), value.Int(1)}
	checks := glue.Checks{Types: map[string]glue.Type{"Small": {Domain: glue.Domain{Values: small}}}}
	post := clause.And{Conjuncts: []clause.Formula{clause.Apply{
		Post: parsed(t, "next($n)").Conjuncts[0].(clause.Atom),
		Out:  []clause.Output{{Var: clause.Free{Name: "n", Primed: true}, Key: "n"}},
	}}}
	d := &core.Diagram{PostMode: core.PostModeNextStateFunc, States: []string{"s"}, Vars: map[string][]string{"s": {"n"}}, Types: map[string]types.Type{"n": types.Named("Small")},
		Channels: map[string][]types.Type{"c": nil}, Init: "s",
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "c"}, Post: post}}}
	m, err := LoadDiagram(d)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = Run(m, checks, &fakeSide{}, Options{MaxStates: report.DefaultMaxStates})

	// Assert
	var want *ApplyError
	if !errors.As(err, &want) {
		t.Errorf("got %v, want an ApplyError", err)
	}
}

func loaded(t *testing.T, data []byte) *Model {
	t.Helper()
	m, err := Load(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestRunAsksAConjunctBeforeTheEqualityBindingTheFieldItReads(t *testing.T) {
	// Setup: n holds 0, so the equality binds x to 0, which $x > 0 rejects.
	small := &[]*value.Value{value.Int(0), value.Int(1)}
	checks := glue.Checks{Types: map[string]glue.Type{"Small": {Domain: glue.Domain{Values: small}}}}
	m := loaded(t, oneEdge(t, []core.Field{{Name: "x"}}, "$x > 0 ∧ @eq(x, n)", "@eq(n', n)"))
	side := &fakeSide{guard: func(_ clause.AtomWire, vs []*value.Value) bool { return vs[0].BigInt().Sign() > 0 }}

	// Execute
	got, err := Run(m, checks, side, Options{MaxStates: report.DefaultMaxStates})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Deadlocks) != 1 {
		t.Errorf("want the deadlock at s, got %v", got.Deadlocks)
	}
}

func TestRunAsksAConjunctReadingAFieldBoundFromAnEarlyFieldBeforeALaterFieldRanges(t *testing.T) {
	// Setup: the equality binds k to a, a field before w, which the first
	// conjunct reads; $k > 0 rejects a = 0 before w ranges.
	small := &[]*value.Value{value.Int(0), value.Int(1), value.Int(2)}
	checks := glue.Checks{Types: map[string]glue.Type{"Small": {Domain: glue.Domain{Values: small}}}}
	m := loaded(t, oneEdge(t, []core.Field{{Name: "a"}, {Name: "w"}, {Name: "k"}}, "$w >= 0 ∧ @eq(k, a) ∧ $k > 0", "@eq(n', n)"))
	asked := 0
	side := &fakeSide{guard: func(atom clause.AtomWire, vs []*value.Value) bool {
		if atom.Text[1] == " >= 0" {
			asked++
			return true
		}
		return vs[0].BigInt().Sign() > 0
	}}

	// Execute
	_, err := Run(m, checks, side, Options{MaxStates: report.DefaultMaxStates})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if asked != 6 {
		t.Errorf("$w >= 0 asked of %d values, want 6, those with a > 0", asked)
	}
}

// failingSide is a fakeSide whose guards, posts, applications of
// functions, ghost updates and invariants fail with err.
type failingSide struct {
	fakeSide
	err error
}

func (f *failingSide) Guard(clause.AtomWire, [][]*value.Value) ([]bool, error) { return nil, f.err }

func (f *failingSide) Post(clause.AtomWire, [][]*value.Value) ([][][]*value.Value, error) {
	return nil, f.err
}

func (f *failingSide) Apply(string, [][]*value.Value) ([]*value.Value, error) { return nil, f.err }

func (f *failingSide) Ghosts(string, []glue.Binding) ([][]*value.Value, error) { return nil, f.err }

func (f *failingSide) Invariants([]glue.Binding) ([][]string, error) { return nil, f.err }

func TestRunStartsWhatACheckFailsOnWithWhereItWasAsked(t *testing.T) {
	small := &[]*value.Value{value.Int(0), value.Int(1)}
	tests := map[string]struct {
		checks glue.Checks
		want   string
	}{
		"a ghost update": {checks: glue.Checks{Ghosts: []glue.Ghost{{Name: "g", Initial: value.Int(0), Updates: map[string]*[]string{"c": nil}}}},
			want: "explore.Run: s --> s : c: the side failed"},
		"an invariant": {checks: glue.Checks{Invariants: []glue.Invariant{{Name: "inv"}}}, want: "explore.Run: the state s: the side failed"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := loaded(t, oneEdge(t, nil, "", "@eq(n', n)"))
			checks := tc.checks
			checks.Types = map[string]glue.Type{"Small": {Domain: glue.Domain{Values: small}}}

			// Execute
			_, err := Run(m, checks, &failingSide{err: errSide}, Options{MaxStates: report.DefaultMaxStates})

			// Assert
			if !errors.Is(err, errSide) || err.Error() != tc.want {
				t.Errorf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestRunStartsWhatTheSideFailsOnWithTheEdgeItAnsweredFor(t *testing.T) {
	small := &[]*value.Value{value.Int(0), value.Int(1)}
	tests := map[string]struct {
		fields      []core.Field
		guard, post string
		initPost    string
		want        string
	}{
		"a guard of the state": {guard: "$n > 0", post: "@eq(n', n)", want: "explore.Run: s --> s : c: the side failed"},
		"a guard of a field":   {fields: []core.Field{{Name: "x"}}, guard: "$x > 0", post: "@eq(n', n)", want: "explore.Run: s --> s : c?x: the side failed"},
		"a post":               {post: "$n' == $n", want: "explore.Run: s --> s : c: the side failed"},
		"a function applied":   {post: "@eq(n', f(n))", want: "explore.Run: s --> s : c: the side failed"},
		"the start edge":       {post: "@eq(n', n)", initPost: "$n' == 0", want: "explore.Run: the start edge: the side failed"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			data := oneEdge(t, tc.fields, tc.guard, tc.post)
			if tc.initPost != "" {
				data = withInitPost(t, data, tc.initPost)
			}
			m := loaded(t, data)
			checks := glue.Checks{Types: map[string]glue.Type{"Small": {Domain: glue.Domain{Values: small}}},
				Environment: map[string]glue.Given{"f": {Function: true}}}

			// Execute
			_, err := Run(m, checks, &failingSide{err: errSide}, Options{MaxStates: report.DefaultMaxStates})

			// Assert
			if !errors.Is(err, errSide) || err.Error() != tc.want {
				t.Errorf("got %v, want %q", err, tc.want)
			}
		})
	}
}

// withInitPost is the diagram data with the start edge's post initPost.
func withInitPost(t *testing.T, data []byte, initPost string) []byte {
	t.Helper()
	d, err := core.ReadDiagram(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	d.InitPost = parsed(t, initPost)
	out, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
