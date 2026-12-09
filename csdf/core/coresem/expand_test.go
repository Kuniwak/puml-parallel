package coresem_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coresem"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ltsrefine"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

func mustParse(t *testing.T, text string) clause.And {
	t.Helper()
	f, err := clause.ParseStep2(text)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func assertErrorContains(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want one containing %q", err, want)
	}
}

// counter counts x from 0 up to 1 on inc!x and back to 0 on reset.
func counter(t *testing.T) (*core.Diagram, core.Env) {
	d := &core.Diagram{
		States:   []string{"s"},
		Vars:     map[string][]string{"s": {"x"}},
		Types:    map[string]types.Type{"x": types.Named("N")},
		Channels: map[string][]types.Type{"inc": {types.Named("N")}},
		Init:     "s",
		InitPost: mustParse(t, "$x' = 0"),
		Edges: []core.Edge{
			{Src: "s", Dst: "s", Event: core.Event{Channel: "inc", Fields: []core.Field{{Send: true, Name: "x"}}},
				Guard: mustParse(t, "$x < 1"), Post: mustParse(t, "$x' = $x + 1")},
			{Src: "s", Dst: "s", Event: core.Event{Channel: "reset"},
				Post: mustParse(t, "$x' = 0")},
		},
	}
	env := core.Env{
		Types: map[string][]core.Value{"N": {0, 1}},
		Atoms: map[string]func([]core.Value) bool{
			"#0 = 0":      func(a []core.Value) bool { return a[0] == 0 },
			"#0 < 1":      func(a []core.Value) bool { return a[0].(int) < 1 },
			"#0 = #1 + 1": func(a []core.Value) bool { return a[0] == a[1].(int)+1 },
		},
	}
	return d, env
}

func TestExpandWalksTheValues(t *testing.T) {
	// Setup
	d, env := counter(t)
	want := lts.New(0)
	want.Add(0, "inc.0", 1)
	want.Add(0, "reset", 0)
	want.Add(1, "reset", 0)

	// Execute
	got, err := coresem.Expand(d, env)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !ltsrefine.StableFailuresEqual(got, want) {
		t.Errorf("not stable-failures equivalent: %#v", got.Trans)
	}
}

func TestExpandRefusesANameWithoutAType(t *testing.T) {
	cases := map[string]struct {
		d    *core.Diagram
		want string
	}{
		"a state variable": {d: &core.Diagram{
			States: []string{"s"}, Vars: map[string][]string{"s": {"y"}}, Init: "s", InitPost: mustParse(t, "@eq(y', y')"),
		}, want: "s: the variable y has no type"},
		"a state variable of a type the environment does not give": {d: &core.Diagram{
			States: []string{"s"}, Vars: map[string][]string{"s": {"y"}}, Types: map[string]types.Type{"y": types.Named("Y")}, Init: "s", InitPost: mustParse(t, "@eq(y', y')"),
		}, want: "no type Y"},
		"a received field": {d: &core.Diagram{
			States: []string{"s"}, Init: "s",
			Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "put", Fields: []core.Field{{Name: "y"}}}}},
		}, want: "put carries y, but declares no type of it"},
		"a variable bound by ∃": {d: &core.Diagram{
			States: []string{"s"}, Init: "s",
			Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "go"}, Guard: mustParse(t, "@exists(v : Y) (@eq(v, v))")}},
		}, want: "no type Y"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			env := core.Env{Types: map[string][]core.Value{"x": {0}}}

			// Execute
			_, err := coresem.Expand(c.d, env)

			// Assert
			assertErrorContains(t, err, c.want)
		})
	}
}

func TestExpandTerminatesByAnEndEdge(t *testing.T) {
	// Setup
	d, env := counter(t)
	d.States = append(d.States, "t")
	d.Vars["t"] = []string{"x"}
	d.Edges = append(d.Edges, core.Edge{Src: "s", Dst: "t", Event: core.Event{Channel: "stop"}, Post: mustParse(t, "$x' < 1")})
	d.Ends = []core.End{{Src: "t"}}
	want := lts.New(0)
	want.Add(0, "inc.0", 1)
	want.Add(0, "reset", 0)
	want.Add(1, "reset", 0)
	for _, s := range []lts.State{0, 1} {
		want.Add(s, "stop", 2)
	}
	want.Add(2, lts.Tick, 3)

	// Execute
	got, err := coresem.Expand(d, env)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !ltsrefine.StableFailuresEqual(got, want) {
		t.Errorf("not stable-failures equivalent: %#v", got.Trans)
	}
}

func TestExpandRangesOverTheDeclaredTypes(t *testing.T) {
	// Setup: n and the field v are named apart from their type, Bit.
	d := &core.Diagram{
		States:   []string{"c"},
		Vars:     map[string][]string{"c": {"n"}},
		Types:    map[string]types.Type{"n": types.Named("Bit")},
		Channels: map[string][]types.Type{"put": {types.Named("Bit")}},
		Init:     "c",
		InitPost: mustParse(t, "$n' = 0"),
		Edges: []core.Edge{
			{Src: "c", Dst: "c", Event: core.Event{Channel: "put", Fields: []core.Field{{Name: "v"}}}, Post: mustParse(t, "$n' = $v")},
		},
	}
	env := core.Env{
		Types: map[string][]core.Value{"Bit": {0, 1}},
		Atoms: map[string]func([]core.Value) bool{
			"#0 = 0":  func(a []core.Value) bool { return a[0] == 0 },
			"#0 = #1": func(a []core.Value) bool { return a[0] == a[1] },
		},
	}

	// Execute
	got, err := coresem.Expand(d, env)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := lts.New(0)
	want.Add(0, lts.Tau, 1)
	want.Add(1, "put.0", 1)
	want.Add(1, "put.1", 2)
	want.Add(2, "put.0", 1)
	want.Add(2, "put.1", 2)
	if !ltsrefine.StableFailuresEqual(got, want) {
		t.Errorf("not stable-failures equivalent:\ngot  %#v\nwant %#v", got.Trans, want.Trans)
	}
}

func TestExpandRefusesToEnumerateAny(t *testing.T) {
	tests := map[string]*core.Diagram{
		"a variable of any the post leaves free": {
			States: []string{"c"}, Vars: map[string][]string{"c": {"n"}}, Types: map[string]types.Type{"n": types.AnyType}, Init: "c",
			Edges: []core.Edge{{Src: "c", Dst: "c", Event: core.Event{Channel: "go"}}},
		},
		"a field of any received": {
			States: []string{"c"}, Channels: map[string][]types.Type{"put": {types.AnyType}}, Init: "c",
			Edges: []core.Edge{{Src: "c", Dst: "c", Event: core.Event{Channel: "put", Fields: []core.Field{{Name: "v"}}}}},
		},
	}
	for name, d := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := coresem.Expand(d, core.Env{Types: map[string][]core.Value{"Bit": {0, 1}}})

			// Assert
			if err == nil || !strings.Contains(err.Error(), "the type any has no values to range over") {
				t.Errorf("Expand: got %v, want a refusal to enumerate any", err)
			}
		})
	}
}
