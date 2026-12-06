package gomarkers_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/google/go-cmp/cmp"
)

// sharedForms is the file of the forms both the Python and the Go glue
// round-trip (csdfbmc/tests/test_marker_forms.py).
const sharedForms = "../../../csdfbmc/tests/marker_forms.json"

type sharedForm struct {
	Name     string         `json:"name"`
	Primed   []bool         `json:"primed"`
	Skeleton []any          `json:"skeleton"`
	Form     gomarkers.Form `json:"form"`
}

func readSharedForms(t *testing.T) []sharedForm {
	t.Helper()
	data, err := os.ReadFile(sharedForms)
	if err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var cases []sharedForm
	if err := d.Decode(&cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

func TestEverySharedFormLiftsFromItsRendering(t *testing.T) {
	for _, c := range readSharedForms(t) {
		t.Run(c.Name, func(t *testing.T) {
			// Execute
			source, err := gomarkers.Render(c.Form)
			if err != nil {
				t.Fatal(err)
			}
			got, ok, err := gomarkers.Lift(source, c.Primed)

			// Assert
			if err != nil || !ok || !gomarkers.Equal(c.Form, got) {
				t.Errorf("%s lifts to %v, %t; want %v", source, got, ok, c.Form)
			}
		})
	}
}

// skeleton is what source calls and reads in order: the name of each
// construct its markers spell, and the index of each hole.
func skeleton(source string) []any {
	out := []any{}
	for _, m := range regexp.MustCompile(`csdfbuiltin\.([A-Za-z]+)\(|\b_([0-9]+)\b`).FindAllStringSubmatch(source, -1) {
		if m[1] != "" {
			if c, ok := gomarkers.ConstructBySpelling(m[1]); ok {
				out = append(out, c.Name)
			}
			continue
		}
		out = append(out, json.Number(m[2]))
	}
	return out
}

func TestEverySharedFormRendersToTheSkeletonThePythonGlueRendersTo(t *testing.T) {
	for _, c := range readSharedForms(t) {
		t.Run(c.Name, func(t *testing.T) {
			// Execute
			source, err := gomarkers.Render(c.Form)
			if err != nil {
				t.Fatal(err)
			}

			// Assert
			if d := cmp.Diff(c.Skeleton, skeleton(source)); d != "" {
				t.Errorf("%s (-shared +Go):\n%s", source, d)
			}
		})
	}
}

func TestTheSharedFormsHoldEveryConstruct(t *testing.T) {
	// Execute
	seen := map[string]bool{}
	for _, c := range readSharedForms(t) {
		source, err := gomarkers.Render(c.Form)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`csdfbuiltin\.([A-Za-z]+)\(`).FindAllStringSubmatch(source, -1) {
			seen[m[1]] = true
		}
	}

	// Assert
	for _, c := range gomarkers.Constructs {
		if !seen[c.Spelling] {
			t.Errorf("no shared form renders the construct %s", c.Name)
		}
	}
}

// spelled is text with each $N written _N, as the Go glue reads a hole.
func spelled(text string) string {
	return regexp.MustCompile(`\$(\d+)`).ReplaceAllString(text, "_$1")
}

func arg(i int) map[string]any { return map[string]any{"arg": i} }

func TestAMarkerLiftsToTheConstructItSpells(t *testing.T) {
	tests := map[string]struct {
		text   string
		primed []bool
		want   gomarkers.Form
	}{
		"eq of two holes":   {"csdfbuiltin.Eq($0, $1)", []bool{true, false}, gomarkers.Form{"eq": []any{arg(0), arg(1)}}},
		"spaced otherwise":  {"csdfbuiltin.Eq( $0 ,$1 )", []bool{true, false}, gomarkers.Form{"eq": []any{arg(0), arg(1)}}},
		"in parentheses":    {"(csdfbuiltin.Eq($0, $1))", []bool{true, false}, gomarkers.Form{"eq": []any{arg(0), arg(1)}}},
		"a raw string":      {"csdfbuiltin.At($0, `Busy`)", []bool{false}, gomarkers.Form{"at": []any{arg(0), "Busy"}}},
		"an integer":        {"csdfbuiltin.Eq($0, csdfbuiltin.Int(-2))", []bool{true}, gomarkers.Form{"eq": []any{arg(0), map[string]any{"value": json.Number("-2")}}}},
		"a float":           {"csdfbuiltin.Eq($0, csdfbuiltin.Float(2))", []bool{true}, gomarkers.Form{"eq": []any{arg(0), map[string]any{"value": json.Number("2.0")}}}},
		"a tuple and a map": {`csdfbuiltin.Eq($0, csdfbuiltin.Tup(csdfbuiltin.Str("a"), csdfbuiltin.Dict(csdfbuiltin.Str("k"), csdfbuiltin.Bool(false))))`, []bool{true}, gomarkers.Form{"eq": []any{arg(0), map[string]any{"value": []any{"a", map[string]any{"k": false}}}}}},
		"a literal not through the package, a term": {"csdfbuiltin.Eq($0, Int(1))", []bool{true}, gomarkers.Form{"eq": []any{arg(0), map[string]any{"term": map[string]any{"text": []string{"Int(1)"}, "holes": []int{}, "primed": []bool{true}}}}}},
		"a conjunction of three": {"csdfbuiltin.Empty($0) && Gt($1, 0) && csdfbuiltin.Empty($1)", []bool{true, true}, gomarkers.Form{"and": []any{
			gomarkers.Form{"empty": []any{arg(0)}},
			gomarkers.Form{"atom": map[string]any{"text": []string{"Gt(", ", 0)"}, "holes": []int{1}, "primed": []bool{true, true}}},
			gomarkers.Form{"empty": []any{arg(1)}},
		}}},
		"a conjunction holding a disjunction": {"csdfbuiltin.Empty($0) && (Gt($0, 0) || Lt($0, 2))", []bool{true}, gomarkers.Form{"and": []any{
			gomarkers.Form{"empty": []any{arg(0)}},
			gomarkers.Form{"atom": map[string]any{"text": []string{"(Gt(", ", 0) || Lt(", ", 2))"}, "holes": []int{0, 0}, "primed": []bool{true}}},
		}}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok, err := gomarkers.Lift(spelled(tt.text), tt.primed)

			// Assert
			if err != nil || !ok || !gomarkers.Equal(tt.want, got) {
				t.Errorf("got %v, %t; want %v", got, ok, tt.want)
			}
		})
	}
}

func TestAConstructRendersAsItsMarker(t *testing.T) {
	tests := map[string]struct {
		form gomarkers.Form
		want string
	}{
		"eq":     {gomarkers.Form{"eq": []any{arg(0), map[string]any{"value": json.Number("1")}}}, "csdfbuiltin.Eq($0, csdfbuiltin.Int(1))"},
		"at":     {gomarkers.Form{"at": []any{arg(0), "Busy", "Done"}}, `csdfbuiltin.At($0, "Busy", "Done")`},
		"exists": {gomarkers.Form{"exists": map[string]any{"type": "Job", "bound": 1, "body": gomarkers.Form{"in": []any{arg(1), arg(0)}}}}, `csdfbuiltin.Exists("Job", $1, csdfbuiltin.In($1, $0))`},
		"apply": {gomarkers.Form{"apply": map[string]any{"function": "f", "in": []int{0}, "out": []int{1}, "unchanged": []int{}, "copies": [][]int{{2, 3}}}},
			`csdfbuiltin.Apply("f", csdfbuiltin.Names($0), csdfbuiltin.Names($1), csdfbuiltin.Names(), csdfbuiltin.Pairs(csdfbuiltin.Names($2, $3)))`},
		"a conjunction holding a disjunction": {gomarkers.Form{"and": []any{
			gomarkers.Form{"empty": []any{arg(0)}},
			gomarkers.Form{"atom": map[string]any{"text": []string{"A(", ") || B(", ")"}, "holes": []int{0, 0}, "primed": []bool{true}}},
		}}, "csdfbuiltin.Empty($0) && (A($0) || B($0))"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := gomarkers.Render(tt.form)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got != spelled(tt.want) {
				t.Errorf("got %s, want %s", got, spelled(tt.want))
			}
		})
	}
}

func TestAnIndexAndAFieldAreSpelledWhereATermStands(t *testing.T) {
	tests := map[string]struct {
		form gomarkers.Form
		text string
	}{
		"an index (representative value)": {gomarkers.Form{"at": []any{map[string]any{"index": map[string]any{"map": arg(0), "key": arg(1)}}, "Busy"}},
			`csdfbuiltin.At(csdfbuiltin.Index($0, $1), "Busy")`},
		"a field of an index": {gomarkers.Form{"eq": []any{arg(0), map[string]any{"field": map[string]any{"of": map[string]any{"index": map[string]any{"map": arg(1), "key": arg(2)}}, "name": "f"}}}},
			`csdfbuiltin.Eq($0, csdfbuiltin.Field(csdfbuiltin.Index($1, $2), "f"))`},
		"an index by a field": {gomarkers.Form{"eq": []any{arg(0), map[string]any{"index": map[string]any{"map": arg(1), "key": map[string]any{"field": map[string]any{"of": arg(2), "name": "k"}}}}}},
			`csdfbuiltin.Eq($0, csdfbuiltin.Index($1, csdfbuiltin.Field($2, "k")))`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := gomarkers.Render(tt.form)
			lifted, ok, lerr := gomarkers.Lift(spelled(tt.text), []bool{false, false, false})

			// Assert
			if err != nil || got != spelled(tt.text) {
				t.Errorf("rendered %s, %v; want %s", got, err, spelled(tt.text))
			}
			if lerr != nil || !ok || !gomarkers.Equal(tt.form, lifted) {
				t.Errorf("lifted %v, %t, %v; want %v", lifted, ok, lerr, tt.form)
			}
		})
	}
}

func TestATermConstructRenderedAsAConjunctIsAnErrorSayingSo(t *testing.T) {
	// Execute
	_, err := gomarkers.Render(gomarkers.Form{"index": map[string]any{"map": arg(0), "key": arg(1)}})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the construct index is a TERM, which does not stand as a conjunct") {
		t.Errorf("got %v", err)
	}
}

func TestAConjunctionOfNoMarkerLiftsToItsConjuncts(t *testing.T) {
	atom := func(text []string, holes []int) gomarkers.Form {
		return gomarkers.Form{"atom": map[string]any{"text": text, "holes": holes, "primed": []bool{false}}}
	}
	tests := map[string]struct {
		text string
		want gomarkers.Form
	}{
		"two atoms (representative value)": {"Gt($0, 0) && Lt($0, 3)", gomarkers.Form{"and": []any{
			atom([]string{"Gt(", ", 0)"}, []int{0}),
			atom([]string{"Lt(", ", 3)"}, []int{0}),
		}}},
		"a disjunction in its parentheses": {"Gt($0, 0) && ($0 < 1 || $0 > 2)", gomarkers.Form{"and": []any{
			atom([]string{"Gt(", ", 0)"}, []int{0}),
			atom([]string{"(", " < 1 || ", " > 2)"}, []int{0, 0}),
		}}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok, err := gomarkers.Lift(spelled(tt.text), []bool{false})

			// Assert
			if err != nil || !ok {
				t.Fatalf("lifted to %v, %t, %v", got, ok, err)
			}
			if !gomarkers.Equal(tt.want, got) {
				t.Errorf("want %v, got %v", tt.want, got)
			}
		})
	}
}

func TestAnAtomThatIsNoMarkerIsNotLifted(t *testing.T) {
	tests := map[string]string{
		"an atom of no marker":            "Gt($0, 0)",
		"a bare name of a construct":      `At($0, "Busy")`,
		"a negated marker":                "!csdfbuiltin.Eq($0, csdfbuiltin.Int(1))",
		"a disjunction of markers":        "csdfbuiltin.Eq($0, csdfbuiltin.Int(1)) || csdfbuiltin.Eq($0, csdfbuiltin.Int(2))",
		"a literal of the marker package": "Gt($0, csdfbuiltin.Int(1))",
		"text that is not Go":             "csdfbuiltin.Eq($0, ",
	}
	for name, text := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok, err := gomarkers.Lift(spelled(text), []bool{false})

			// Assert
			if err != nil || ok {
				t.Errorf("lifted to %v, %t, %v", got, ok, err)
			}
		})
	}
}

func TestACallOfTheMarkerPackageOfNoMarkersShapeIsAnError(t *testing.T) {
	tests := map[string]struct{ text, want string }{
		"a marker of another arity":                  {"csdfbuiltin.Eq($0)", "want csdfbuiltin.Eq(TERM, TERM)"},
		"a marker of too few states":                 {"csdfbuiltin.At($0)", "want csdfbuiltin.At(TERM, STRING... (at least 1))"},
		"a marker of a state that is no string":      {"csdfbuiltin.At($0, Busy)", "want csdfbuiltin.At("},
		"a marker spread":                            {"csdfbuiltin.Eq($0, xs...)", "want csdfbuiltin.Eq("},
		"a marker of no construct":                   {"csdfbuiltin.Nothing($0)", "want a construct of the marker package"},
		"names standing alone":                       {"csdfbuiltin.Names($0)", "the argument of a construct"},
		"a marker of a bound name that is no hole":   {`csdfbuiltin.Exists("Nat", x, Gt(x, 0))`, "want csdfbuiltin.Exists(STRING, HOLE, FORM)"},
		"names that are no call of Names":            {`csdfbuiltin.Inputs("f", Names($0), csdfbuiltin.Names())`, "want csdfbuiltin.Inputs("},
		"names of no hole":                           {`csdfbuiltin.Inputs("f", csdfbuiltin.Names(x), csdfbuiltin.Names())`, "csdfbuiltin.Names(HOLE, ...)"},
		"a literal of no literal":                    {"csdfbuiltin.Eq($0, csdfbuiltin.Int($0))", "csdfbuiltin.Int of a literal"},
		"an index standing as a conjunct":            {"csdfbuiltin.Index($0, $1)", "a TERM"},
		"a field of a name that is no string":        {"csdfbuiltin.Eq($0, csdfbuiltin.Field($1, f))", "want csdfbuiltin.Field(TERM, STRING)"},
		"a conjunction holding a marker of no shape": {"csdfbuiltin.Eq($0) && Gt($0, 0)", "want csdfbuiltin.Eq(TERM, TERM)"},
		"a malformed marker inside an opaque atom":   {"!csdfbuiltin.Eq($0)", "want csdfbuiltin.Eq(TERM, TERM)"},
		"a let binding one hole twice":               {"csdfbuiltin.Let($0 > 0, $0, $1, $0, $2)", "each hole bound once"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, _, err := gomarkers.Lift(spelled(tt.text), []bool{false})

			// Assert
			var me *gomarkers.MarkerError
			if !errors.As(err, &me) || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want a MarkerError saying %q", err, tt.want)
			}
		})
	}
}

func TestSplitIsTheInverseOfSource(t *testing.T) {
	tests := map[string]struct {
		text  []string
		holes []int
	}{
		"no hole":                       {[]string{"F(x)"}, []int{}},
		"holes":                         {[]string{"F(", ", ", ")"}, []int{0, 1}},
		"a hole of two digits":          {[]string{"G(", ")"}, []int{12}},
		"a name ending in _N":           {[]string{"F(", ", x_1, ", ")"}, []int{0, 1}},
		"a hole read twice, at the end": {[]string{"", " + ", ""}, []int{0, 0}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			text, holes := gomarkers.Split(gomarkers.Source(tt.text, tt.holes))

			// Assert
			if d := cmp.Diff(tt, struct {
				text  []string
				holes []int
			}{text, holes}, cmp.AllowUnexported(tt)); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
