package inprocess

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// parse is m parsed, failing t when it cannot be.
func parse(t *testing.T, m Module) Parsed {
	t.Helper()
	p, err := m.Parse()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// known and knownNames say that no field and no value of a map holds an
// ID, and that every param may be one.
var (
	known      = explore.Holding[int]{Fields: []string{}, Valued: []int{}}
	knownNames = explore.Holding[string]{Fields: []string{}, Valued: []string{}}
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

func TestAtomTellsApartReadsTheAtomAsGo(t *testing.T) {
	tests := map[string]struct {
		atom   clause.AtomWire
		params []int
		maps   []int
		want   string
	}{
		"comparing IDs":                      {atom: guard("Eq(", ", ", ")"), params: []int{0, 1}, want: ""},
		"ordering an ID":                     {atom: guard("Lt(", ", ", ")"), params: []int{0, 1}, want: "argument 0 is ordered by Lt(argument 0, argument 1); argument 0 may be an ID, as nothing says not, so the IDs are not interchangeable"},
		"ordering a count":                   {atom: guard("Lt(Len(SetOf(", ")), ", ")"), params: []int{0}, want: ""},
		"naming an ID":                       {atom: guard("Eq(", `, Str("a"))`), params: []int{0}, want: `the constant 'a' names one symmetric ID, so the IDs are not interchangeable`},
		"listing every ID":                   {atom: guard("In(", `, SetOf(Str("a"), Str("b")))`), params: []int{0}, want: ""},
		"taking the least key of a map":      {atom: guard("Eq(Min(Keys(", ")), ", ")"), params: []int{1}, maps: []int{0}, want: "min orders argument 0 in Min(Keys(argument 0)); argument 0 is a map keyed by IDs, so the IDs are not interchangeable"},
		"ordering what a map holds of an ID": {atom: guard("Lt(Field(Index(", ", ", `), "n"), Int(3))`), params: []int{1}, maps: []int{0}, want: ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			// Execute
			why, err := parse(t, Module{}).AtomTellsApart(tc.atom, tc.params, tc.maps, known, [][]string{{"a", "b"}})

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

func TestModuleTellsApartReadsItsFilesAsGo(t *testing.T) {
	const listing = `package module

var ids = checks.Listed(Str("a"), Str("b"))
`
	tests := map[string]struct {
		source string
		want   string
	}{
		"listing every ID": {source: listing, want: ""},
		"ordering a name it reads": {source: listing + `
var low = func(b protocol.Binding) bool { return Lt(b["i"], Str("c")) }
`, want: `m.go:5: i is ordered by Lt(b["i"], Str("c")); i may be an ID, as nothing says not, so the IDs are not interchangeable`},
		"naming an ID": {source: listing + `
var first = Str("a")
`, want: `m.go:5: the constant 'a' names one symmetric ID, so the IDs are not interchangeable`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := Module{Sources: []Source{{Path: "m.go", Text: tc.source}}}

			// Execute
			why, err := parse(t, m).TellsApart([]string{"i"}, nil, knownNames, [][]string{{"a", "b"}})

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

func TestTellsApartReadsTheDefinitionsCalled(t *testing.T) {
	const defs = `package defs

func Spare(i *value.Value) *value.Value { return Int(int64(Len(SetOf(i)))) }

func Code(i *value.Value) *value.Value { return Int(int64(i.Str()[0])) }
`
	const told = "Code tells the IDs apart: %s is read by what tells an ID by its spelling, code or hash, in i.Str(); i is given what may hold an ID, so the IDs are not interchangeable"
	m := Module{Defs: []Source{{Path: "defs.go", Text: defs}}}
	tests := map[string]struct {
		tellsApart func() (string, error)
		want       string
	}{
		"an atom ordering what a definition counts": {
			tellsApart: func() (string, error) {
				return parse(t, m).AtomTellsApart(guard("Lt(Spare(", "), Int(3))"), []int{0}, nil, known, [][]string{{"a", "b"}})
			},
		},
		"an atom calling a definition that reads the code of an ID": {
			tellsApart: func() (string, error) {
				return parse(t, m).AtomTellsApart(guard("Eq(Code(", "), Int(97))"), []int{0}, nil, known, [][]string{{"a", "b"}})
			},
			want: strings.Replace(told, "%s", "i", 1),
		},
		"a module calling a definition that reads the code of an ID": {
			tellsApart: func() (string, error) {
				src := "package module\n\nvar low = func(b protocol.Binding) bool { return Eq(defs.Code(b[\"i\"]), Int(97)) }\n"
				return parse(t, Module{Sources: []Source{{Path: "m.go", Text: src}}, Defs: m.Defs}).TellsApart([]string{"i"}, nil, knownNames, [][]string{{"a", "b"}})
			},
			want: "m.go:3: " + strings.Replace(told, "%s", "i", 1),
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			why, err := tc.tellsApart()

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

func TestModuleTellsApartRefusesAModuleOfNoFile(t *testing.T) {
	// Setup
	m := Module{}

	// Execute
	_, err := parse(t, m).TellsApart(nil, nil, knownNames, [][]string{{"a", "b"}})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "it was given none") {
		t.Errorf("want an error saying no source was given, got %v", err)
	}
}

func TestEnvironmentTellsApartRefusesAFunctionGivenByTwoBodies(t *testing.T) {
	// Setup
	src := `package module

var a = map[string]checks.Given{"f": checks.Decide(func(args ...*value.Value) bool { return true })}
var b = map[string]checks.Given{"f": checks.Decide(func(args ...*value.Value) bool { return false })}
`
	p := parse(t, Module{Sources: []Source{{Path: "m.go", Text: src}}})

	// Execute
	_, _, err := p.EnvironmentTellsApart("f", nil, []string{}, []string{}, [][]string{{"a", "b"}})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "by 2 bodies") {
		t.Errorf("want an error saying f is given by 2 bodies, got %v", err)
	}
}

func TestSymmetryAsksTheAtomsAsAtomTellsApartDoes(t *testing.T) {
	// Setup
	p := parse(t, Module{})
	atom := guard("Lt(", ", ", ")")
	groups := [][]string{{"a", "b"}}
	want, err := p.AtomTellsApart(atom, []int{0, 1}, nil, known, groups)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := p.Symmetry().TellsApart(atom, []int{0, 1}, nil, known, groups)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
