package animation

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// displayedDiagram keeps a variable on one edge and ends in another state.
const displayedDiagram = `@startuml
state "A" as a
a : x ; Nat
a : y ; Nat
state "B" as b
b : x ; Nat
[*] --> a : @eq(x', 0) ∧ @eq(y', 0)
a --> a : t ; @ne(x, 1) ; @eq(x', 1) ∧ @eq(y', y)
a --> b : u ; ; @eq(x', x)
b --> [*]
' CSDF-POST-MODE predicate
@enduml
`

// upper writes each conjunct of a clause back upper-cased.
func upper(f clause.And, _ core.Role, _ *core.Language) (clause.And, error) {
	var out clause.And
	for _, c := range clause.Flat(f) {
		text := strings.ToUpper(ClauseText(clause.And{Conjuncts: []clause.Formula{c}}))
		out.Conjuncts = append(out.Conjuncts, clause.Atom{Parts: []clause.Part{clause.Text(text)}})
	}
	return out, nil
}

func TestDisplayOfShouldWriteEachClauseBackAConjunctToALineItsFrameReadFromTheLiftedPost(t *testing.T) {
	// Setup
	d := newSession(t, displayedDiagram).Diagram()

	// Execute
	got, err := DisplayOf(d, core.Spelling(upper))

	// Assert
	if err != nil {
		t.Fatalf("DisplayOf() error = %v", err)
	}
	want := &Display{
		InitPost: Frame{RestLines: []string{"@EQ(X', 0)", "@EQ(Y', 0)"}},
		Edges: map[string][]EdgeLines{
			"a": {
				{GuardLines: []string{"@NE(X, 1)"}, PostFrame: Frame{RestLines: []string{"@EQ(X', 1)"}, Unchanged: []string{"y"}}},
				{PostFrame: Frame{Unchanged: []string{"x"}}},
			},
		},
	}
	if diff := cmp.Diff(want, got, cmpopts.IgnoreFields(Frame{}, "Rest"), cmpopts.IgnoreFields(EdgeLines{}, "Guard")); diff != "" {
		t.Errorf("DisplayOf() mismatch (-want +got):\n%s", diff)
	}
}

func TestDisplayOfShouldNameWhereAClauseItCannotWriteBackWasDrawn(t *testing.T) {
	tests := map[string]struct {
		refused string
		line    string
	}{
		"a post":                {refused: "@eq(x', 1)", line: "test.puml:L8"},
		"a guard":               {refused: "@ne(x, 1)", line: "test.puml:L8"},
		"the start edge's post": {refused: "@eq(x', 0)", line: "test.puml:L7"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := newSession(t, displayedDiagram).Diagram()
			refuse := func(f clause.And, role core.Role, l *core.Language) (clause.And, error) {
				if strings.Contains(ClauseText(f), tt.refused) {
					return clause.And{}, errors.New("cannot write back")
				}
				return upper(f, role, l)
			}

			// Execute
			_, err := DisplayOf(d, core.Spelling(refuse))

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.line) || !strings.Contains(err.Error(), "cannot write back") {
				t.Errorf("DisplayOf() error = %v, want one naming %s and the cause", err, tt.line)
			}
		})
	}
}
