package coresem_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coresem"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ltsrefine"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// counter counts x from 0 up to 1 on inc!x and back to 0 on reset.
func counter(t *testing.T) (*core.Diagram, core.Env) {
	d := coretest.Typed(coretest.OneState(t, "s", []string{"x"}, "$x' = 0",
		coretest.Loop(t, "s", coretest.Ev("inc", coretest.Send("x")), "$x < 1", "$x' = $x + 1"),
		coretest.Loop(t, "s", coretest.Ev("reset"), "", "$x' = 0")),
		map[string]types.Type{"x": types.Named("N")}, map[string][]types.Type{"inc": {types.Named("N")}})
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

func TestExpandIsStableFailuresEquivalentToTheMeaning(t *testing.T) {
	tests := map[string]struct {
		build func(t *testing.T) (*core.Diagram, core.Env)
		want  *lts.LTS
	}{
		"walks the values": {
			build: counter,
			want:  coretest.HandLTS(coretest.Tr(0, "inc.0", 1), coretest.Tr(0, "reset", 0), coretest.Tr(1, "reset", 0)),
		},
		"terminates by an end edge": {
			build: func(t *testing.T) (*core.Diagram, core.Env) {
				d, env := counter(t)
				d.States = append(d.States, "t")
				d.Vars["t"] = []string{"x"}
				d.Edges = append(d.Edges, core.Edge{Src: "s", Dst: "t", Event: core.Event{Channel: "stop"}, Post: coretest.MustParse(t, "$x' < 1")})
				d.Ends = []core.End{{Src: "t"}}
				return d, env
			},
			want: coretest.HandLTS(coretest.Tr(0, "inc.0", 1), coretest.Tr(0, "reset", 0), coretest.Tr(1, "reset", 0),
				coretest.Tr(0, "stop", 2), coretest.Tr(1, "stop", 2), coretest.Tr(2, lts.Tick, 3)),
		},
		"ranges over the declared types, n and the field v named apart from their type Bit": {
			build: func(t *testing.T) (*core.Diagram, core.Env) {
				d := coretest.Typed(coretest.OneState(t, "c", []string{"n"}, "$n' = 0",
					coretest.Loop(t, "c", coretest.Ev("put", coretest.Recv("v")), "", "$n' = $v")),
					map[string]types.Type{"n": types.Named("Bit")}, map[string][]types.Type{"put": {types.Named("Bit")}})
				return d, coretest.Bits()
			},
			want: coretest.HandLTS(coretest.Tr(0, lts.Tau, 1), coretest.Tr(1, "put.0", 1), coretest.Tr(1, "put.1", 2), coretest.Tr(2, "put.0", 1), coretest.Tr(2, "put.1", 2)),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, env := tt.build(t)

			// Execute
			got, err := coresem.Expand(d, env)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if !ltsrefine.StableFailuresEqual(got, tt.want) {
				t.Errorf("not stable-failures equivalent:\ngot  %#v\nwant %#v", got.Trans, tt.want.Trans)
			}
		})
	}
}

func TestExpandRefuses(t *testing.T) {
	noX := core.Env{Types: map[string][]core.Value{"x": {0}}}
	tests := map[string]struct {
		d    *core.Diagram
		env  core.Env
		want string
	}{
		"a state variable without a type": {d: &core.Diagram{
			States: []string{"s"}, Vars: map[string][]string{"s": {"y"}}, Init: "s", InitPost: coretest.MustParse(t, "@eq(y', y')"),
		}, env: noX, want: "s: the variable y has no type"},
		"a state variable of a type the environment does not give": {d: &core.Diagram{
			States: []string{"s"}, Vars: map[string][]string{"s": {"y"}}, Types: map[string]types.Type{"y": types.Named("Y")}, Init: "s", InitPost: coretest.MustParse(t, "@eq(y', y')"),
		}, env: noX, want: "no type Y"},
		"a received field without a type": {d: &core.Diagram{
			States: []string{"s"}, Init: "s",
			Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "put", Fields: []core.Field{{Name: "y"}}}}},
		}, env: noX, want: "put carries y, but declares no type of it"},
		"a variable bound by ∃ of a type the environment does not give": {d: &core.Diagram{
			States: []string{"s"}, Init: "s",
			Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "go"}, Guard: coretest.MustParse(t, "@exists(v : Y) (@eq(v, v))")}},
		}, env: noX, want: "no type Y"},
		"to enumerate a variable of any the post leaves free": {
			d: coretest.Typed(coretest.OneState(t, "c", []string{"n"}, "", coretest.Loop(t, "c", coretest.Ev("go"), "", "")),
				map[string]types.Type{"n": types.AnyType}, nil),
			env: coretest.Bits(), want: "the type any has no values to range over"},
		"to enumerate a field of any received": {
			d: coretest.Typed(coretest.OneState(t, "c", nil, "", coretest.Loop(t, "c", coretest.Ev("put", coretest.Recv("v")), "", "")),
				nil, map[string][]types.Type{"put": {types.AnyType}}),
			env: coretest.Bits(), want: "the type any has no values to range over"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, env := tt.d, tt.env

			// Execute
			_, err := coresem.Expand(d, env)

			// Verify
			coretest.AssertErrorContains(t, err, tt.want)
		})
	}
}
