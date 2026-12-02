package explore

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v12/csdf/clause"
)

var errSide = errors.New("the side failed")

// failingApply is the meaning of a clause whose functions fail.
type failingApply struct{ noAtoms }

func (failingApply) apply(string, []*value.Value) (*value.Value, error) { return nil, errSide }

func TestMapAtGivesNoMapForATermThatIsNoneOrFailsToReadAndPassesOnAnyOtherError(t *testing.T) {
	m := value.Map(entry("a", value.Int(1)))
	tests := map[string]struct {
		term    clause.Term
		want    *value.Value
		wantErr error
	}{
		"a map":                        {term: free("m"), want: m},
		"no map":                       {term: free("n")},
		"an entry its map has not":     {term: idx(free("m"), free("k"))},
		"a name with no value":         {term: free("z")},
		"a function the side fails on": {term: app("f", free("n")), wantErr: errSide},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			mdl := &Model{vars: map[string][]string{"s": {"m", "n", "k"}}}
			ev := &evaluator{atoms: failingApply{}, obs: noObserver{}}
			pl := newPlanner(mdl, typeSet{}, ev)

			// Execute
			got, err := pl.mapAt("s", []*value.Value{m, value.Int(0), value.String("b")}, tc.term)

			// Assert
			if !errors.Is(err, tc.wantErr) || (tc.wantErr == nil && err != nil) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}
			if (got == nil) != (tc.want == nil) || (got != nil && !value.Equal(got, tc.want)) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
