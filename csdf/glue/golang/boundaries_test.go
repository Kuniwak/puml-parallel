package golang

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestBoundariesAnswersTheTruthStructureOfAGuardWithItsLeavesPoints(t *testing.T) {
	tests := map[string]struct {
		request string
		want    string
	}{
		"a comparison with an integer": {
			`{"op": "boundaries", "role": "guard", "atom": {"text": ["Lt(", ", Int(3))"], "holes": [0], "primed": [false]}}`,
			`{"tree":{"leaf":{"atom":{"text":["Lt(",", Int(3))"],"holes":[0],"primed":[false]},"points":[{"off":[2],"on":[3]}]}}}`,
		},
		"the literal on the left": {
			`{"op": "boundaries", "role": "guard", "atom": {"text": ["Le(Int(3), ", ")"], "holes": [0], "primed": [false]}}`,
			`{"tree":{"leaf":{"atom":{"text":["Le(Int(3), ",")"],"holes":[0],"primed":[false]},"points":[{"off":[2],"on":[3]}]}}}`,
		},
		"or, and and not, the other hole null": {
			`{"op": "boundaries", "role": "guard", "atom": {"text": ["Eq(", ", Int(1)) || !(Gt(", ", Int(0)) && Ok(", "))"], "holes": [0, 1, 1], "primed": [false, false]}}`,
			`{"tree":{"or":[` +
				`{"leaf":{"atom":{"text":["Eq(",", Int(1))"],"holes":[0],"primed":[false,false]},"points":[{"off":[2,null],"on":[1,null]}]}},` +
				`{"not":{"and":[` +
				`{"leaf":{"atom":{"text":["Gt(",", Int(0))"],"holes":[1],"primed":[false,false]},"points":[{"off":[null,1],"on":[null,0]}]}},` +
				`{"leaf":{"atom":{"text":["Ok(",")"],"holes":[1],"primed":[false,false]},"points":null}}]}}]}}`,
		},
		"a truth": {
			`{"op": "boundaries", "role": "guard", "atom": {"text": ["Ne(", ", Bool(true))"], "holes": [0], "primed": [false]}}`,
			`{"tree":{"leaf":{"atom":{"text":["Ne(",", Bool(true))"],"holes":[0],"primed":[false]},"points":[{"off":[false],"on":[true]}]}}}`,
		},
		"the strings the atom writes": {
			`{"op": "boundaries", "role": "guard", "atom": {"text": ["Eq(", ", Str(\"a\")) || Eq(", ", Str(\"b\"))"], "holes": [0, 0], "primed": [false]}}`,
			`{"tree":{"or":[` +
				`{"leaf":{"atom":{"text":["Eq(",", Str(\"a\"))"],"holes":[0],"primed":[false]},"points":[{"off":["b"],"on":["a"]}]}},` +
				`{"leaf":{"atom":{"text":["Eq(",", Str(\"b\"))"],"holes":[0],"primed":[false]},"points":[{"off":["a"],"on":["b"]}]}}]}}`,
		},
		"a membership of literals": {
			`{"op": "boundaries", "role": "guard", "atom": {"text": ["In(", ", Tup(Int(1), Int(5)))"], "holes": [0], "primed": [false]}}`,
			`{"tree":{"or":[` +
				`{"leaf":{"atom":{"text":["Eq(",", Int(1))"],"holes":[0],"primed":[false]},"points":[{"off":[2],"on":[1]}]}},` +
				`{"leaf":{"atom":{"text":["Eq(",", Int(5))"],"holes":[0],"primed":[false]},"points":[{"off":[6],"on":[5]}]}}]}}`,
		},
		"a membership of no literals, a leaf, as no tree is of no operands": {
			`{"op": "boundaries", "role": "guard", "atom": {"text": ["In(", ", Tup())"], "holes": [0], "primed": [false]}}`,
			`{"tree":{"leaf":{"atom":{"text":["In(",", Tup())"],"holes":[0],"primed":[false]},"points":null}}}`,
		},
		"a post": {
			`{"op": "boundaries", "role": "post", "atom": {"text": ["Eq(", ", Int(1))"], "holes": [0], "primed": [true]}}`,
			`{"tree":null}`,
		},
		"no Go": {
			`{"op": "boundaries", "role": "guard", "atom": {"text": ["", " が 予約済み"], "holes": [0], "primed": [false]}}`,
			`{"tree":null}`,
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
