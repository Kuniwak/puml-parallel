package explore

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/google/go-cmp/cmp"
)

// shown is each valuation as the values of names, in order.
func shown(afters []map[string]*value.Value, names []string) []string {
	var out []string
	for _, a := range afters {
		parts := make([]string, len(names))
		for i, n := range names {
			parts[i] = a[n].String()
		}
		out = append(out, strings.Join(parts, " "))
	}
	return out
}

func TestSolveGivesTheValuationsAPostAllows(t *testing.T) {
	m := value.Map(entry("a", value.Int(1)), entry("b", value.Int(0)))
	before := map[string]*value.Value{"n": value.Int(1), "m": m, "k": value.String("a")}
	key := clause.Index{Map: primed("m"), Key: free("k")}
	testCases := map[string]struct {
		Post  []formula
		Names []string
		Want  []string
	}{
		"an equality determines a value": {Post: []formula{eq(primed("x"), free("n"))}, Names: []string{"x"}, Want: []string{"1"}},
		"what nothing determines ranges": {Post: nil, Names: []string{"x"}, Want: []string{"0", "1"}},
		"a range the post prunes":        {Post: []formula{builtin{op: clause.OpNe, args: []clause.Term{primed("x"), free("n")}}}, Names: []string{"x"}, Want: []string{"0"}},
		"two equalities that disagree":   {Post: []formula{eq(primed("x"), free("n")), eq(primed("x"), lit("0"))}, Names: []string{"x"}, Want: nil},
		"@update": {Post: []formula{builtin{op: clause.OpUpdate, args: []clause.Term{primed("m"), free("m"), free("k"), lit("2")}}},
			Names: []string{"m"}, Want: []string{`{"a": 2, "b": 0}`}},
		"@empty": {Post: []formula{builtin{op: clause.OpEmpty, args: []clause.Term{primed("m")}}}, Names: []string{"m"}, Want: []string{"{}"}},
		"@frame with the entry it opens": {Post: []formula{builtin{op: clause.OpFrame, args: []clause.Term{primed("m"), free("m"), free("k")}}, eq(key, lit("5"))},
			Names: []string{"m"}, Want: []string{`{"a": 5, "b": 0}`}},
		"@frame with the entry @notin removes": {Post: []formula{builtin{op: clause.OpFrame, args: []clause.Term{primed("m"), free("m"), free("k")}},
			builtin{op: clause.OpNotIn, args: []clause.Term{free("k"), primed("m")}}},
			Names: []string{"m"}, Want: []string{`{"b": 0}`}},
		"∃ chooses the value": {Post: []formula{exists{typ: "Bit", body: []formula{eq(primed("x"), clause.Bound{Index: 0})}}},
			Names: []string{"x"}, Want: []string{"0", "1"}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			ev := evaluatorOf("0", "2", "5")

			// Execute
			got, err := solve(ev, tc.Post, tc.Names, before, &Model{types: map[string]string{"x": "Bit", "m": "Map"}}, nil, "here")

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tc.Want, shown(got, tc.Names)); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestSolveTellsTheObserverTheValuationsCheckedAndWhatRanged(t *testing.T) {
	// Setup
	ev := evaluatorOf("0", "2", "5")
	c := newCounter()
	ev.obs = c
	before := map[string]*value.Value{"n": value.Int(1)}
	// x' ranges over 0 and 1; the post prunes 1 before 0 is checked.
	post := []formula{builtin{op: clause.OpNe, args: []clause.Term{primed("x"), free("n")}}}
	c.enter(0)

	// Execute
	_, err := solve(ev, post, []string{"x"}, before, &Model{types: map[string]string{"x": "Bit"}}, nil, "here")
	c.leave()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.Stats(func(int) string { return "e" })
	if err != nil {
		t.Fatal(err)
	}
	want := []report.EdgeStats{{Edge: "e", Index: 0, PrunedBy: map[string]int{}, Checked: 1, Ranged: []string{"x'"}}}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestSolveRefusesAPostThatLeavesAValueItCannotEnumerate(t *testing.T) {
	m := value.Map(entry("a", value.Int(1)))
	before := map[string]*value.Value{"m": m, "k": value.String("a")}
	testCases := map[string]struct {
		Post    []formula
		Names   []string
		WantErr string
	}{
		"a type with no values listed": {Post: nil, Names: []string{"y"}, WantErr: "nothing in the post determines y'"},
		"a map given in part": {Post: []formula{eq(clause.Index{Map: primed("m"), Key: free("k")}, lit("2"))}, Names: []string{"m"},
			WantErr: "only in part"},
		"an entry @frame leaves open": {Post: []formula{builtin{op: clause.OpFrame, args: []clause.Term{primed("m"), free("m"), free("k")}}},
			Names: []string{"m"}, WantErr: "unconstrained"},
		"a variable of no state after":          {Post: []formula{eq(primed("z"), lit("2"))}, Names: []string{"m"}, WantErr: "no variable of the state after"},
		"a map of a family holding no instance": {Post: []formula{eq(primed("m"), free("m"))}, Names: []string{"m"}, WantErr: "which no instance of m is"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			ev := evaluatorOf("2")
			ev.carrier = func(typ string) ([]*value.Value, error) {
				if typ == "Bit" {
					return []*value.Value{value.Int(0), value.Int(1)}, nil
				}
				return nil, errNoType(typ)
			}

			// Execute
			fam := &family{init: "none", states: []string{"none", "open"}, vars: map[string][]string{"none": nil, "open": {"c"}}, types: map[string]string{"c": "Bit"}}
			_, err := solve(ev, tc.Post, tc.Names, before, &Model{types: map[string]string{"y": "Big", "m": "Map"}, families: map[string]*family{"m": fam}}, nil, "here")

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.WantErr) {
				t.Errorf("want an error holding %q, got %v", tc.WantErr, err)
			}
		})
	}
}
