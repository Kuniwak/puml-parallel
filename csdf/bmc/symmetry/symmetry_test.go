package symmetry

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestNewIDsGivesEveryIDAndEveryRenaming(t *testing.T) {
	// Setup
	groups := [][]string{{"a", "b"}, {"x", "y", "z"}}

	// Execute
	ids := NewIDs(groups)

	// Assert
	for _, id := range []string{"a", "b", "x", "y", "z"} {
		if !ids.Is(value.String(id)) {
			t.Errorf("%s is not an ID", id)
		}
	}
	if ids.Is(value.String("c")) || ids.Is(value.Int(1)) {
		t.Error("an ID of no group, or no string, is an ID")
	}
	if got := len(ids.Perms()); got != 2*6 {
		t.Errorf("%d renamings, want 12", got)
	}
}

func TestHoldsSaysWhetherAValueHoldsAnIDAtAnyDepth(t *testing.T) {
	ids := NewIDs([][]string{{"a", "b"}})
	tests := map[string]struct {
		v    *value.Value
		want bool
	}{
		"an ID":             {value.String("a"), true},
		"another string":    {value.String("c"), false},
		"a number":          {value.Int(1), false},
		"a key of a map":    {value.Map(value.Entry{Key: value.String("a"), Val: value.Int(0)}), true},
		"a value of a map":  {value.Map(value.Entry{Key: value.Int(0), Val: value.String("b")}), true},
		"a field of a rec":  {value.Rec("s", value.Map(value.Entry{Key: value.String("f"), Val: value.String("a")})), true},
		"an element of tup": {value.Tuple(value.Int(0), value.String("b")), true},
		"a set of none":     {value.Set(value.Int(0)), false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := ids.Holds(tc.v)

			// Assert
			if got != tc.want {
				t.Errorf("Holds(%v) = %v, want %v", tc.v, got, tc.want)
			}
		})
	}
}

// lamps is the renaming of the lamps a, b held by the map lamps of the
// control state running.
func lamps() *Renaming {
	return New(NewIDs([][]string{{"a", "b"}}), []string{"lamps"}, nil, []string{"lamps"}, map[string][]string{"running": {"lamps"}})
}

func on(id string) []*value.Value {
	return []*value.Value{value.Map(value.Entry{Key: value.String(id), Val: value.Rec("on", value.Map())})}
}

func TestCanonicalIsOneStateForEveryRenaming(t *testing.T) {
	// Setup
	r := lamps()

	// Execute
	a, errA := r.Canonical("running", on("a"), nil)
	b, errB := r.Canonical("running", on("b"), nil)

	// Assert
	if err := errors.Join(errA, errB); err != nil {
		t.Fatal(err)
	}
	if !value.State(a).Equal(b) {
		t.Errorf("want one representative, got %v and %v", a, b)
	}
}

func TestCanonicalRefusesAnIDWhereNothingForesawOne(t *testing.T) {
	tests := map[string]struct {
		vars, ghosts []*value.Value
		want         string
	}{
		"a ghost": {vars: on("a"), ghosts: []*value.Value{value.String("a")}, want: "a ghost holds"},
		"a field of an instance": {vars: []*value.Value{value.Map(value.Entry{Key: value.String("a"),
			Val: value.Rec("on", value.Map(value.Entry{Key: value.String("by"), Val: value.String("b")}))})}, want: "the field by of an instance in lamps holds"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			r := lamps()

			// Execute
			_, err := r.Canonical("running", tc.vars, tc.ghosts)

			// Assert
			var se *Error
			if !errors.As(err, &se) || !strings.Contains(se.Why, tc.want) {
				t.Errorf("want an Error saying %q, got %v", tc.want, err)
			}
		})
	}
}

func TestRepresentativeKeepsTick(t *testing.T) {
	// Setup
	tick := model.State{Control: model.Tick}

	// Execute
	got, err := lamps().Representative()(tick)

	// Assert
	if err != nil || got.Control != model.Tick {
		t.Errorf("Representative(✓) = %v, %v", got, err)
	}
}
