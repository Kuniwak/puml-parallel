package animation

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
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
b --> [*] : @eq(x, 1) ∧ @ne(x, 2)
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

	shown, err := core.SpellDiagram(d, upper)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := DisplayOf(d, shown, upper)

	// Assert
	if err != nil {
		t.Fatalf("DisplayOf() error = %v", err)
	}
	want := &Display{
		InitPost: Frame{Rest: "@eq(x', 0) ∧ @eq(y', 0)", RestLines: []string{"@EQ(X', 0)", "@EQ(Y', 0)"}},
		Edges: map[string][]EdgeLines{
			"a": {
				{GuardLines: []string{"@NE(X, 1)"}, PostFrame: Frame{Rest: "@eq(x', 1)", RestLines: []string{"@EQ(X', 1)"}, Unchanged: []string{"y"}}},
				{PostFrame: Frame{Rest: "(none)", Unchanged: []string{"x"}}},
			},
		},
		Ends: map[string][][]string{"b": {{"@EQ(X, 1)", "@NE(X, 2)"}}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("DisplayOf() mismatch (-want +got):\n%s", diff)
	}
}

func TestDisplayOfShouldNameTheLineOfAClauseItCannotWriteBack(t *testing.T) {
	// Setup
	d := newSession(t, displayedDiagram).Diagram()
	refusePost := func(f clause.And, role core.Role, l *core.Language) (clause.And, error) {
		if strings.Contains(ClauseText(f), "@eq(x', 1)") {
			return clause.And{}, errors.New("cannot write back")
		}
		return upper(f, role, l)
	}

	shown, err := core.SpellDiagram(d, upper)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = DisplayOf(d, shown, refusePost)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "line 8") || !strings.Contains(err.Error(), "cannot write back") {
		t.Errorf("DisplayOf() error = %v, want one naming line 8 and the cause", err)
	}
}
