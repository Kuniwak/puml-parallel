package model_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestTheGoExpressionsOfTheLabelsAreTheirLiterals(t *testing.T) {
	tests := map[string]struct {
		got  func() string
		want string
	}{
		"no names":        {func() string { return model.GoNames(nil) }, "nil"},
		"an independence": {func() string { return model.GoIndependence(core.Independence{"s": {"m": {0: "k"}}}) }, `core.Independence{"s": {"m": {0: "k"}}}`},
		"what a clause sees": {func() string {
			return model.GoSeen(map[string]value.Seen{"on": {Fields: map[string]bool{"c": true}, At: []string{"on"}, Views: []string{"on"}}})
		}, `map[string]value.Seen{"on": {Fields: map[string]bool{"c": true}, At: []string{"on"}, Views: []string{"on"}}}`},
		"names":      {func() string { return model.GoNames([]string{"a"}) }, `[]string{"a"}`},
		"no typed":   {func() string { return model.GoTyped(nil) }, "nil"},
		"typed":      {func() string { return model.GoTyped([]model.Typed{{Name: "n", Type: "N"}}) }, `[]model.Typed{{Name: "n", Type: "N"}}`},
		"fields":     {func() string { return model.GoFields([]model.Field{{Name: "v", Send: true}}) }, `[]model.Field{{Name: "v", Send: true}}`},
		"no removed": {func() string { return model.GoRemoved(nil) }, "nil"},
		"removed":    {func() string { return model.GoRemoved(map[string][]string{"p": {"x"}}) }, `map[string][]string{"p": []string{"x"}}`},
		"an edge":    {func() string { return model.GoEdge(model.Edge{Channel: "c", SelfLoop: true}) }, `model.Edge{Channel: "c", Fields: nil, SelfLoop: true, ReadOrWritten: nil, Written: nil, Ghosts: nil}`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tc.got()

			// Verify
			if got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}
