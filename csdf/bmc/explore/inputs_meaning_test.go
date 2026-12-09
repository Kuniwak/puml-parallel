package explore

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

func TestAnInputFunctionReceivesAnInstanceOnlyAsItsObservation(t *testing.T) {
	// Setup: a global input function reads the map of boxes; the box at
	// full holds n and secret, of which full observes n alone (#195).
	var got []*value.Value
	side := &fakeSide{inputs: func(_ string, vs []*value.Value) [][]*value.Value { got = vs; return nil }}
	seen := map[string]value.Seen{"full": {Fields: map[string]bool{"n": true}, At: []string{"full"}, Views: []string{"empty", "full"}}}
	m := newAsked(side, nil, nil, bits, seen)
	box := value.Rec("full", value.Map(value.Entry{Key: value.String("n"), Val: value.Int(1)}, value.Entry{Key: value.String("secret"), Val: value.Int(7)}))
	boxes := value.Map(value.Entry{Key: value.String("b0"), Val: box})

	// Execute
	if _, err := m.inputs("Pairs", []*value.Value{boxes}); err != nil {
		t.Fatal(err)
	}

	// Assert
	want := value.Map(value.Entry{Key: value.String("b0"), Val: value.Instance(value.Map(value.Entry{Key: value.String("n"), Val: value.Int(1)}), []string{"full"}, []string{"empty", "full"})})
	if d := cmp.Diff([]*value.Value{want}, got, cmp.Comparer(value.Equal)); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}
