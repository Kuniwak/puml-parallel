package inprocess

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
)

// guard is the guard atom of the text pieces around the holes of the
// arguments 0, 1, …, in order.
func guard(pieces ...string) clause.AtomWire {
	holes := make([]int, len(pieces)-1)
	primed := make([]bool, len(pieces)-1)
	for i := range holes {
		holes[i] = i
	}
	return clause.AtomWire{Text: pieces, Holes: holes, Primed: primed}
}

func TestSymmetricReadsTheAtomAsGo(t *testing.T) {
	tests := map[string]struct {
		atom   clause.AtomWire
		params []int
		maps   []int
		want   string
	}{
		"comparing IDs":                      {atom: guard("Eq(", ", ", ")"), params: []int{0, 1}, want: ""},
		"ordering an ID":                     {atom: guard("Lt(", ", ", ")"), params: []int{0, 1}, want: "argument 0 is ordered, so the IDs are not interchangeable"},
		"ordering a count":                   {atom: guard("Lt(Len(", "), ", ")"), params: []int{0}, want: ""},
		"naming an ID":                       {atom: guard("Eq(", `, Str("a"))`), params: []int{0}, want: `the constant 'a' names one symmetric ID, so the IDs are not interchangeable`},
		"listing every ID":                   {atom: guard("In(", `, SetOf(Str("a"), Str("b")))`), params: []int{0}, want: ""},
		"taking the least key of a map":      {atom: guard("Eq(Min(Keys(", ")), ", ")"), params: []int{1}, maps: []int{0}, want: "min orders argument 0, so the IDs are not interchangeable"},
		"ordering what a map holds of an ID": {atom: guard("Lt(Field(Index(", ", ", `), "n"), Int(3))`), params: []int{1}, maps: []int{0}, want: ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := New(Atoms{}, checks.Module{}, nil)

			// Execute
			why, err := s.Symmetric(tc.atom, tc.params, tc.maps, [][]string{{"a", "b"}})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if why != tc.want {
				t.Errorf("got %q, want %q", why, tc.want)
			}
		})
	}
}

func TestModuleSymmetricReadsTheFilesOfTheChecksModuleAsGo(t *testing.T) {
	const listing = `package module

var ids = checks.Listed(Str("a"), Str("b"))
`
	tests := map[string]struct {
		source string
		want   string
	}{
		"listing every ID": {source: listing, want: ""},
		"ordering a name it reads": {source: listing + `
var low = func(b glue.Binding) bool { return Lt(b["i"], Str("c")) }
`, want: "m.go:5: i is ordered, so the IDs are not interchangeable"},
		"naming an ID": {source: listing + `
var first = Str("a")
`, want: `m.go:5: the constant 'a' names one symmetric ID, so the IDs are not interchangeable`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := New(Atoms{}, checks.Module{}, []Source{{Path: "m.go", Text: tc.source}})

			// Execute
			why, err := s.ModuleSymmetric([]string{"i"}, nil, [][]string{{"a", "b"}})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if why != tc.want {
				t.Errorf("got %q, want %q", why, tc.want)
			}
		})
	}
}

func TestModuleSymmetricRefusesAModuleGivenNoFile(t *testing.T) {
	// Setup
	s := New(Atoms{}, checks.Module{}, nil)

	// Execute
	_, err := s.ModuleSymmetric(nil, nil, [][]string{{"a", "b"}})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "none was given as source") {
		t.Errorf("want an error saying no source was given, got %v", err)
	}
}
