package explore_test

import (
	"encoding/json"
	"testing"
)

// The terms and formulas of the diagram JSON, as csdfpromote writes it,
// of the diagrams whose one state running holds the map cs of the
// instances of K, each keyed by the field k.

func free(name string) map[string]any { return map[string]any{"kind": "free", "name": name} }

func primed(name string) map[string]any {
	return map[string]any{"kind": "free", "name": name, "primed": true}
}

// entry is m[k].
func entry(m map[string]any) map[string]any {
	return map[string]any{"kind": "index", "map": m, "key": free("k")}
}

// fieldOf is m[k].f.
func fieldOf(m map[string]any, f string) map[string]any {
	return map[string]any{"kind": "field", "name": f, "of": entry(m)}
}

// at is @at(m[k], s).
func at(m map[string]any, s string) map[string]any {
	return map[string]any{"kind": "builtin", "op": "at", "state": s, "args": []any{entry(m)}}
}

func atom(function string, holes []int, primed []bool, pieces []string, args ...any) map[string]any {
	return map[string]any{"kind": "atom", "function": function, "holes": holes, "primed": primed, "pieces": pieces, "text": pieces, "args": args}
}

// framed is @frame(cs', cs, k).
var framed = map[string]any{"kind": "builtin", "op": "frame", "args": []any{primed("cs"), free("cs"), free("k")}}

// received are the fields names receives, in order.
func received(names ...string) []any {
	out := make([]any, len(names))
	for i, n := range names {
		out[i] = map[string]any{"dir": "?", "name": n}
	}
	return out
}

// makeEdge is the edge make?k, which makes the instance of k at the
// local state s0, post giving its fields.
func makeEdge(post ...any) map[string]any {
	return map[string]any{
		"src": "running", "dst": "running", "channel": "make", "fields": received("k"), "label": "make?k", "drawn": []any{},
		"guard": []any{map[string]any{"kind": "builtin", "op": "notin", "args": []any{free("k"), free("cs")}}},
		"post":  append([]any{framed, at(primed("cs"), "s0")}, post...),
	}
}

// promotedDiagram is the diagram JSON named name of the map cs, starting
// empty, of the instances of K, at the local states states besides none,
// each holding the fields stateVars gives it; channels are its channels
// but make, and edges its edges after make.
func promotedDiagram(t testing.TB, name string, states []string, stateVars map[string]any, channels map[string]any, makes map[string]any, edges ...any) []byte {
	t.Helper()
	channels["make"] = []string{"K"}
	stateVars["none"] = []any{}
	d := map[string]any{
		"version": 7, "post_mode": "predicate", "name": name, "states": []string{"running"}, "labels": map[string]any{},
		"vars":     map[string]any{"running": []any{map[string]any{"name": "cs", "type": "K ⇸ Cell"}}},
		"channels": channels, "init": "running", "init_drawn": []any{},
		"init_post": []any{map[string]any{"kind": "builtin", "op": "empty", "args": []any{primed("cs")}}},
		"edges":     append([]any{makes}, edges...), "ends": []any{}, "assumes": []any{},
		"families": []any{map[string]any{"map": "cs", "key": "k", "key_type": "K", "init": "none", "states": append([]string{"none"}, states...), "vars": stateVars, "blocks": map[string]any{"running": "runningCs"}, "labels": map[string]any{}}},
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
