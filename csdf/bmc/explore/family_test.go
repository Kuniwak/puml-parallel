package explore

import (
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
)

// member is a family of the states none, open and shut: open holds c and
// d, shut holds c; observes, when not nil, is its observation.
func member(observes *core.Observation) *family {
	return &family{init: "none", states: []string{"none", "open", "shut"},
		vars: map[string][]string{"none": nil, "open": {"c", "d"}, "shut": {"c"}}, observes: observes}
}

// modelOfMap is a model of the one family f, the map m.
func modelOfMap(f *family) *Model {
	return &Model{families: map[string]*family{"m": f}}
}

func TestSeenByStateIsWhatAClauseSeesOfAnInstanceAtEachState(t *testing.T) {
	declared := &core.Observation{Observables: []core.Observable{{Name: "live", States: []string{"open", "shut"}}, {Name: "c"}}}
	tests := map[string]struct {
		f    *family
		want map[string]value.Seen
	}{
		"nothing declared: a view of each state but the start, every field": {f: member(nil), want: map[string]value.Seen{
			"none": {Views: []string{"open", "shut"}},
			"open": {At: []string{"open"}, Views: []string{"open", "shut"}},
			"shut": {At: []string{"shut"}, Views: []string{"open", "shut"}},
		}},
		"an observation declared": {f: member(declared), want: map[string]value.Seen{
			"none": {Fields: map[string]bool{}, Views: []string{"live"}},
			"open": {Fields: map[string]bool{"c": true}, At: []string{"live"}, Views: []string{"live"}},
			"shut": {Fields: map[string]bool{"c": true}, At: []string{"live"}, Views: []string{"live"}},
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := seenByState(map[string]*family{"m": tc.f})

			// Assert
			if d := cmp.Diff(tc.want, got, cmp.AllowUnexported()); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestObservedAtSaysWhetherAClauseMayReadAField(t *testing.T) {
	declared := &core.Observation{Observables: []core.Observable{{Name: "c"}}}
	tests := map[string]struct {
		f        *family
		state, v string
		want     bool
	}{
		"a field the state holds, nothing declared": {member(nil), "open", "d", true},
		"a field the state does not hold":           {member(nil), "shut", "d", false},
		"a field declared":                          {member(declared), "open", "c", true},
		"a field not declared":                      {member(declared), "open", "d", false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tc.f.observedAt(tc.state, tc.v)

			// Assert
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestObservationOfAFamilyThatDeclaresNoneViewsEachStateButTheStart(t *testing.T) {
	// Execute
	got := member(nil).observation()

	// Assert
	var names []string
	for _, o := range got {
		names = append(names, o.Name)
	}
	if want := []string{"open", "shut", "c", "d"}; !slices.Equal(names, want) {
		t.Errorf("got %v, want %v", names, want)
	}
}

func TestOwnFieldsOfAStateThatHoldsNoVariableAreNone(t *testing.T) {
	// Setup: wait is a state of the family that holds no variable, which a
	// decoded diagram leaves out of the variables of its states
	m := modelOfMap(&family{init: "none", states: []string{"none", "open", "wait"}, vars: map[string][]string{"open": {"c"}}})

	// Execute
	got, err := ownFields(m, "m", value.String("k"), "wait", "post")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("ownFields = %v, want none", got)
	}
}

func TestOwnFieldsRefusesTheStartAndAStateOfNoInstance(t *testing.T) {
	// Setup
	m := modelOfMap(member(nil))
	tests := map[string]string{
		"the start is absence":   "none",
		"no state of the family": "gone",
	}
	for name, state := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ownFields(m, "m", value.String("k"), state, "post")

			// Assert
			if err == nil {
				t.Errorf("ownFields at %s: no error, want one", state)
			}
		})
	}
}
