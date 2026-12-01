package explore

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/glue"
)

// memberChecks are the checks of MEMBERS, its member IDs m1 and m2,
// symmetric when symmetric says so.
func memberChecks(symmetric bool) glue.Checks {
	ids := []*value.Value{value.String("m1"), value.String("m2")}
	reasons := []*value.Value{value.String("延滞"), value.String("規約違反")}
	c := glue.Checks{Types: map[string]glue.Type{
		"MemberId":      {Domain: glue.Domain{Values: &ids}},
		"SuspendReason": {Domain: glue.Domain{Values: &reasons}},
	}}
	if symmetric {
		c.Symmetric = []string{"MemberId"}
	}
	return c
}

// symmetricSide is a side that says nothing tells the IDs apart.
func symmetricSide() *fakeSide {
	return &fakeSide{
		symmetric: func(clause.AtomWire, []int, []int) string { return "" },
		module:    func([]string, []string) string { return "" },
	}
}

func TestNewSymmetryRefusesWhatTellsTheIDsApart(t *testing.T) {
	tests := map[string]struct {
		symmetric bool
		side      func(*fakeSide)
		want      string
	}{
		"no type declared symmetric": {want: "SYMMETRIC"},
		"an atom the side says orders an ID": {symmetric: true,
			side: func(f *fakeSide) {
				f.symmetric = func(clause.AtomWire, []int, []int) string { return "argument 0 is ordered" }
			},
			want: "argument 0 is ordered"},
		"a checks module the side says orders an ID": {symmetric: true,
			side: func(f *fakeSide) {
				f.module = func([]string, []string) string { return "m.py:3: i is ordered" }
			},
			want: "m.py:3: i is ordered"},
		"a side that does not answer symmetric": {symmetric: true,
			side: func(f *fakeSide) { f.symmetric = nil },
			want: "does not answer symmetric"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := loadTestdata(t, "MEMBERS")
			checks := memberChecks(tc.symmetric)
			side := symmetricSide()
			if tc.side != nil {
				tc.side(side)
			}

			// Execute
			_, err := newSymmetry(m, checks, side, typeSet{types: checks.Types}, nil)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want an error holding %q, got %v", tc.want, err)
			}
		})
	}
}

func TestNewSymmetryAsksTheSideOfTheMembersMap(t *testing.T) {
	// Setup
	m := loadTestdata(t, "MEMBERS")
	checks := memberChecks(true)
	side := symmetricSide()
	var maps []string
	side.module = func(_ []string, ms []string) string { maps = ms; return "" }

	// Execute
	_, err := newSymmetry(m, checks, side, typeSet{types: checks.Types}, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(maps) != 1 || maps[0] != "members" {
		t.Errorf("want the module asked of the map members, got %v", maps)
	}
}

func TestCanonicalIsOneStateForEveryRenaming(t *testing.T) {
	// Setup
	m := loadTestdata(t, "MEMBERS")
	checks := memberChecks(true)
	sy, err := newSymmetry(m, checks, symmetricSide(), typeSet{types: checks.Types}, nil)
	if err != nil {
		t.Fatal(err)
	}
	active := value.Rec("memActive", value.Map(value.Entry{Key: value.String("checkouts"), Val: value.Int(0)}))
	of := func(id string) []*value.Value {
		return []*value.Value{value.Map(value.Entry{Key: value.String(id), Val: active})}
	}

	// Execute
	a, errA := sy.canonical("running", of("m1"), nil)
	b, errB := sy.canonical("running", of("m2"), nil)

	// Assert
	if err := errors.Join(errA, errB); err != nil {
		t.Fatal(err)
	}
	if !value.State(a).Equal(b) {
		t.Errorf("want one representative, got %v and %v", a, b)
	}
}

func TestCanonicalRefusesAStateHoldingAnIDWhereNothingForesawOne(t *testing.T) {
	// Setup
	m := loadTestdata(t, "MEMBERS")
	checks := memberChecks(true)
	sy, err := newSymmetry(m, checks, symmetricSide(), typeSet{types: checks.Types}, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = sy.canonical("running", []*value.Value{value.Map()}, []*value.Value{value.String("m1")})

	// Assert
	var se *SymmetryError
	if !errors.As(err, &se) || !strings.Contains(se.Why, "a ghost holds") {
		t.Errorf("want a SymmetryError saying a ghost holds an ID, got %v", err)
	}
}
