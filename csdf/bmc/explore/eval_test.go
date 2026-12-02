package explore

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
)

func free(name string) clause.Term   { return clause.Free{Name: name} }
func primed(name string) clause.Term { return clause.Free{Name: name, Primed: true} }
func lit(text string) clause.Term    { return clause.Lit{Text: text} }
func eq(a, b clause.Term) formula    { return builtin{op: clause.OpEq, args: []clause.Term{a, b}} }

func entry(k string, v *value.Value) value.Entry { return value.Entry{Key: value.String(k), Val: v} }

// noAtoms is the meaning of a clause without atoms.
type noAtoms struct{}

func (noAtoms) ofEnvironment(*atom) bool { return false }
func (noAtoms) guard(*atom, []*value.Value) (bool, error) {
	panic("no atom")
}
func (noAtoms) post(*atom, []*value.Value, []string) ([][]*value.Value, error) {
	panic("no atom")
}
func (noAtoms) postHolds(*atom, []*value.Value) (bool, error) {
	panic("no atom")
}
func (noAtoms) apply(string, []*value.Value) (*value.Value, error) {
	panic("no function")
}
func (noAtoms) inputs(string, []*value.Value) ([][]*value.Value, error) {
	panic("no input function")
}

func evaluatorOf(lits ...string) *evaluator {
	ls := map[string]*value.Value{}
	for _, l := range lits {
		v, err := value.FromLiteral(clause.Lit{Text: l})
		if err != nil {
			panic(err)
		}
		ls[l] = v
	}
	carriers := map[string][]*value.Value{"Bit": {value.Int(0), value.Int(1)}}
	return &evaluator{lits: ls, atoms: noAtoms{}, obs: noObserver{}, carrier: func(t string) ([]*value.Value, error) { return carriers[t], nil }}
}

func TestHoldsEvaluatesTheBuiltins(t *testing.T) {
	m := value.Map(entry("a", value.Int(1)))
	before := map[string]*value.Value{"m": m, "n": value.Int(1), "e": value.Map(), "k": value.String("a")}
	testCases := map[string]struct {
		F    formula
		Want bool
	}{
		"@eq of equal values":            {F: eq(free("n"), lit("1")), Want: true},
		"@eq of values of two kinds":     {F: eq(free("n"), lit("1.0")), Want: false},
		"@ne":                            {F: builtin{op: clause.OpNe, args: []clause.Term{free("n"), lit("2")}}, Want: true},
		"@in of a key the map has":       {F: builtin{op: clause.OpIn, args: []clause.Term{free("k"), free("m")}}, Want: true},
		"@notin of a key the map has":    {F: builtin{op: clause.OpNotIn, args: []clause.Term{free("k"), free("m")}}, Want: false},
		"@empty of the empty map":        {F: builtin{op: clause.OpEmpty, args: []clause.Term{free("e")}}, Want: true},
		"an entry the map has":           {F: eq(clause.Index{Map: free("m"), Key: free("k")}, lit("1")), Want: true},
		"an entry the map has not":       {F: eq(clause.Index{Map: free("m"), Key: lit(`"b"`)}, lit("1")), Want: false},
		"a field of a record":            {F: eq(clause.Field{Of: free("m"), Name: "a"}, free("n")), Want: true},
		"@update":                        {F: builtin{op: clause.OpUpdate, args: []clause.Term{free("m"), free("e"), free("k"), free("n")}}, Want: true},
		"@frame apart from the key":      {F: builtin{op: clause.OpFrame, args: []clause.Term{free("m"), free("e"), free("k")}}, Want: true},
		"@frame of maps apart elsewhere": {F: builtin{op: clause.OpFrame, args: []clause.Term{free("m"), free("e")}}, Want: false},
		"∃ over a type":                  {F: exists{typ: "Bit", body: []formula{eq(clause.Bound{Index: 0}, free("n"))}}, Want: true},
		"∃ none of whose values holds":   {F: exists{typ: "Bit", body: []formula{eq(clause.Bound{Index: 0}, lit("2"))}}, Want: false},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			ev := evaluatorOf("1", "1.0", "2", `"b"`)

			// Execute
			got, err := ev.holds([]formula{tc.F}, scope{before: before})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.Want {
				t.Errorf("want %v, got %v", tc.Want, got)
			}
		})
	}
}
