package cspm

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestMarshalSyntaxTreeWritesEveryDeclarationAndExpression(t *testing.T) {
	// Setup
	script, err := Parse("a.csp", strings.NewReader(`channel a, b
A = {| a |}
P = a -> P [] b -> SKIP ; STOP |~| Q
Q = (P [| {a} |] P) [A || {}] (P ||| P) \ A [[ a <- b ]]
assert P [T= Q
`))

	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := `{"kind": "cspm-syntax-tree", "version": 1, "path": "a.csp", "body": [
  {"kind": "channel", "line": 1, "col": 1, "names": [{"line": 1, "col": 9, "name": "a"}, {"line": 1, "col": 12, "name": "b"}]},
  {"kind": "definition", "line": 2, "col": 1, "name": {"line": 2, "col": 1, "name": "A"},
    "body": {"kind": "set", "line": 2, "col": 5, "closure": true, "events": [{"line": 2, "col": 8, "name": "a"}]}},
  {"kind": "definition", "line": 3, "col": 1, "name": {"line": 3, "col": 1, "name": "P"},
    "body": {"kind": "internal_choice", "line": 3, "col": 5,
      "left": {"kind": "external_choice", "line": 3, "col": 5,
        "left": {"kind": "prefix", "line": 3, "col": 5, "event": {"line": 3, "col": 5, "name": "a"},
          "proc": {"kind": "name", "line": 3, "col": 10, "name": "P"}},
        "right": {"kind": "sequential", "line": 3, "col": 15,
          "left": {"kind": "prefix", "line": 3, "col": 15, "event": {"line": 3, "col": 15, "name": "b"},
            "proc": {"kind": "skip", "line": 3, "col": 20}},
          "right": {"kind": "stop", "line": 3, "col": 27}}},
      "right": {"kind": "name", "line": 3, "col": 36, "name": "Q"}}},
  {"kind": "definition", "line": 4, "col": 1, "name": {"line": 4, "col": 1, "name": "Q"},
    "body": {"kind": "hide", "line": 4, "col": 5,
      "proc": {"kind": "alpha_parallel", "line": 4, "col": 5,
        "left": {"kind": "paren", "line": 4, "col": 5, "expr": {"kind": "gen_parallel", "line": 4, "col": 6,
          "left": {"kind": "name", "line": 4, "col": 6, "name": "P"},
          "sync": {"kind": "set", "line": 4, "col": 11, "closure": false, "events": [{"line": 4, "col": 12, "name": "a"}]},
          "right": {"kind": "name", "line": 4, "col": 18, "name": "P"}}},
        "alpha_left": {"kind": "name", "line": 4, "col": 22, "name": "A"},
        "alpha_right": {"kind": "set", "line": 4, "col": 27, "closure": false, "events": []},
        "right": {"kind": "paren", "line": 4, "col": 31, "expr": {"kind": "interleave", "line": 4, "col": 32,
          "left": {"kind": "name", "line": 4, "col": 32, "name": "P"},
          "right": {"kind": "name", "line": 4, "col": 38, "name": "P"}}}},
      "set": {"kind": "rename", "line": 4, "col": 43,
        "proc": {"kind": "name", "line": 4, "col": 43, "name": "A"},
        "pairs": [{"from": {"line": 4, "col": 48, "name": "a"}, "to": {"line": 4, "col": 53, "name": "b"}}]}}},
  {"kind": "assert", "line": 5, "col": 1, "model": "T",
    "spec": {"kind": "name", "line": 5, "col": 8, "name": "P"},
    "impl": {"kind": "name", "line": 5, "col": 14, "name": "Q"}}]}`

	// Exercise
	raw, err := MarshalSyntaxTree(script)

	// Verify
	if err != nil {
		t.Fatalf("MarshalSyntaxTree: %v", err)
	}
	var got, wantValue any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("json.Unmarshal(got): %v", err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("json.Unmarshal(want): %v", err)
	}
	if diff := cmp.Diff(wantValue, got); diff != "" {
		t.Errorf("MarshalSyntaxTree mismatch (-want +got):\n%s", diff)
	}
}
